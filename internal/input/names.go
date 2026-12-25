// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

// Names are the one attribute value this package keeps. It reads the naming
// argument of a resource, resolves it only where the code leaves one possible
// value, and drops anything that looks like a secret.

import (
	"regexp"
	"slices"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
)

// namingArgs is the argument that names a resource in the cloud, for the types
// where it is not "name". "" means the type has no name of its own. Every
// other AWS, Azure and Google type is named by "name", when it has one.
var namingArgs = map[string]string{
	// AWS
	"aws_acm_certificate": "domain_name", "aws_autoscaling_group": "name",
	"aws_batch_compute_environment": "name", "aws_cloudwatch_dashboard": "dashboard_name",
	"aws_cloudwatch_metric_alarm": "alarm_name", "aws_dax_cluster": "cluster_name",
	"aws_db_instance": "identifier", "aws_docdb_cluster": "cluster_identifier",
	"aws_docdb_cluster_instance": "identifier", "aws_ecs_task_definition": "family",
	"aws_eks_addon": "addon_name", "aws_eks_fargate_profile": "fargate_profile_name",
	"aws_eks_node_group": "node_group_name", "aws_elasticache_cluster": "cluster_id",
	"aws_elasticache_replication_group": "replication_group_id",
	"aws_elasticsearch_domain":          "domain_name", "aws_lambda_function": "function_name",
	"aws_lambda_layer_version": "layer_name", "aws_mq_broker": "broker_name",
	"aws_msk_cluster": "cluster_name", "aws_neptune_cluster": "cluster_identifier",
	"aws_neptune_cluster_instance": "identifier", "aws_opensearch_domain": "domain_name",
	"aws_rds_cluster": "cluster_identifier", "aws_rds_cluster_instance": "identifier",
	"aws_redshift_cluster": "cluster_identifier", "aws_s3_bucket": "bucket",
	"aws_s3_directory_bucket": "bucket",
	// Google Cloud
	"google_bigquery_dataset": "dataset_id", "google_bigquery_table": "table_id",
	"google_project": "project_id", "google_secret_manager_secret": "secret_id",
	"google_service_account": "account_id",
}

// namingAttr is what a resource block says about its name: the expression of
// the naming argument, or that the provider generates one.
type namingAttr struct {
	Expr      hcl.Expression
	Generated bool
}

func naming(typ string, attr func(string) hcl.Expression) namingAttr {
	arg, listed := namingArgs[typ]
	if !listed {
		arg = "name"
	}
	if e := attr(arg); e != nil {
		return namingAttr{Expr: e}
	}
	prefix := attr(arg+"_prefix") != nil
	if arg == "bucket" {
		prefix = attr("bucket_prefix") != nil
	}
	return namingAttr{Generated: prefix || listed}
}

// variableDecl is a variable block of a module.
type variableDecl struct {
	Default   hcl.Expression
	Sensitive bool
}

// merge puts an override file's declaration over this one. A variable that any
// declaration marks sensitive stays so.
func (d variableDecl) merge(over variableDecl) variableDecl {
	if over.Default != nil {
		d.Default = over.Default
	}
	d.Sensitive = d.Sensitive || over.Sensitive
	return d
}

// scope is what the expressions of one module instance can be resolved from. A
// root module's variables are never resolved: a tfvars file, -var or TF_VAR_
// can set them.
type scope struct {
	cfg    *dirConfig
	parent *scope
	args   map[string]hcl.Expression // the arguments of the module call
	known  map[string]string         // what "local.x" and "var.x" resolved to
}

// A chain of references is followed this far, and a value is dropped as soon
// as it is longer than any name: a local that doubles another one must not
// grow through every step.
const maxResolveDepth, maxNameLen = 16, 255

// eval resolves an expression to a string when the code leaves one value: only
// literals, locals and a called module's variables, and no functions.
func (s *scope) eval(e hcl.Expression, depth int) (string, bool) {
	if e == nil || depth > maxResolveDepth || !simple(e) {
		return "", false
	}
	vals := map[string]map[string]cty.Value{"var": {}, "local": {}}
	for _, tr := range e.Variables() {
		if len(tr) < 2 {
			return "", false
		}
		attr, ok := tr[1].(hcl.TraverseAttr)
		if !ok {
			return "", false
		}
		key := tr.RootName() + "." + attr.Name
		v, ok := s.known[key]
		if !ok {
			switch tr.RootName() {
			case "local":
				v, ok = s.eval(s.cfg.LocalExprs[attr.Name], depth+1)
			case "var":
				v, ok = s.variable(attr.Name, depth+1)
			}
			if !ok {
				return "", false
			}
			if s.known == nil {
				s.known = map[string]string{}
			}
			s.known[key] = v
		}
		vals[tr.RootName()][attr.Name] = cty.StringVal(v)
	}
	v, diags := e.Value(&hcl.EvalContext{Variables: map[string]cty.Value{
		"var": cty.ObjectVal(vals["var"]), "local": cty.ObjectVal(vals["local"]),
	}})
	if diags.HasErrors() || v.IsNull() || !v.IsKnown() || v.IsMarked() || v.Type() != cty.String || len(v.AsString()) > maxNameLen {
		return "", false
	}
	return v.AsString(), true
}

// simple reports whether an expression is built only from what a name needs:
// text, references, conditions and operators. For and splat expressions over
// literal lists multiply when they are nested, so they are never evaluated.
func simple(e hcl.Expression) bool {
	node, ok := e.(hclsyntax.Node)
	if !ok {
		// JSON syntax: without a context, a string is its template's source.
		v, diags := e.Value(nil)
		if diags.HasErrors() || v.IsNull() || !v.IsKnown() || v.Type() != cty.String {
			return false
		}
		if node, diags = hclsyntax.ParseTemplate([]byte(v.AsString()), "", hcl.InitialPos); diags.HasErrors() {
			return false
		}
	}
	ok = true
	_ = hclsyntax.VisitAll(node, func(n hclsyntax.Node) hcl.Diagnostics {
		switch n.(type) {
		case *hclsyntax.TemplateExpr, *hclsyntax.TemplateWrapExpr, *hclsyntax.LiteralValueExpr, *hclsyntax.ScopeTraversalExpr,
			*hclsyntax.ParenthesesExpr, *hclsyntax.ConditionalExpr, *hclsyntax.BinaryOpExpr, *hclsyntax.UnaryOpExpr:
		default:
			ok = false
		}
		return nil
	})
	return ok
}

func (s *scope) variable(name string, depth int) (string, bool) {
	d, declared := s.cfg.Variables[name]
	if s.parent == nil || !declared || d.Sensitive {
		return "", false
	}
	if arg, ok := s.args[name]; ok {
		return s.parent.eval(arg, depth)
	}
	return s.eval(d.Default, depth)
}

// names resolves a resource's naming argument. prefix is the address of the
// module instance, so that a reference to a resource or module is a full
// address.
func (s *scope) names(n namingAttr, prefix string) estate.Names {
	if n.Expr == nil {
		return estate.Names{Generated: n.Generated}
	}
	if v, ok := s.eval(n.Expr, 0); ok {
		if !safeName(v) {
			return estate.Names{}
		}
		return estate.Names{Code: v}
	}
	return estate.Names{SetBy: setBy(n.Expr, prefix)}
}

// setBy lists what an expression refers to; "" stands for an expression that
// refers to nothing, such as a function call.
func setBy(e hcl.Expression, prefix string) []string {
	var out []string
	for _, tr := range e.Variables() {
		var parts []string
		for _, step := range tr {
			switch t := step.(type) {
			case hcl.TraverseRoot:
				parts = append(parts, t.Name)
			case hcl.TraverseAttr:
				parts = append(parts, t.Name)
			}
		}
		if len(parts) < 2 {
			continue
		}
		root := parts[0]
		switch {
		case root == "data" && len(parts) > 2:
			out = append(out, strings.Join(parts[:3], "."))
		case root == "module" || strings.Contains(root, "_"):
			out = append(out, prefix+root+"."+parts[1])
		default:
			out = append(out, root+"."+parts[1])
		}
	}
	if len(out) == 0 {
		return []string{""}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

var secretRE = regexp.MustCompile(`(?:AKIA|ASIA)[A-Z0-9]{16}|(?:^|[^A-Za-z0-9])(?:ghp|gho|ghs|ghu|github_pat|glpat|xox[abprs]|sk|rk)[-_][A-Za-z0-9_-]{16,}|eyJ[A-Za-z0-9_-]{10,}\.|-----BEGIN|(?i:password|passwd|pwd|secret|token|api_?key|accountkey|sharedaccesskey)\s*=|://[^/]*:[^/]*@`)

// looksSecret reports whether a value has the shape of a credential: a known
// key prefix, a password assignment, or a long run of mixed case and digits.
func looksSecret(v string) bool {
	if secretRE.MatchString(v) || facts.LooksLikeCredential(v) {
		return true
	}
	for _, run := range strings.FieldsFunc(v, func(r rune) bool { return strings.ContainsRune("-_./: ", r) }) {
		if len(run) >= 32 && strings.ContainsAny(run, "abcdefghijklmnopqrstuvwxyz") &&
			strings.ContainsAny(run, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && strings.ContainsAny(run, "0123456789") {
			return true
		}
	}
	return false
}

// commandWords start a command; a name that reads as one would be taken for a
// command in a document, so it is not printed.
var commandWords = []string{"terraform", "tofu", "aws", "az", "gcloud", "gsutil", "kubectl", "helm", "docker", "curl", "wget", "bash", "sh", "sudo", "rm", "psql", "ssh", "git"}

// safeName reports whether a name can be printed.
func safeName(v string) bool {
	if !validText(v) || v != strings.TrimSpace(v) || len(v) > maxNameLen || looksSecret(v) || addressRE.MatchString(v) {
		return false
	}
	f := strings.Fields(v)
	return len(f) == 1 || !slices.Contains(commandWords, f[0])
}
