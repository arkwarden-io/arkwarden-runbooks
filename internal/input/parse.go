// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	hcljson "github.com/hashicorp/hcl/v2/json"
	"github.com/zclconf/go-cty/cty"
)

// resourceDecl is one resource block. Refs are the things its expressions
// mention ("aws_x.y", "module.m", "local.l"); of their values only the name
// is ever kept.
type resourceDecl struct {
	Type, Name, File string
	Line             int
	Refs             []string
	Indexed          bool // declared with count or for_each
	Naming           namingAttr
}

// moduleDecl is one module call.
type moduleDecl struct {
	Name, Source, Version, File string
	Line                        int
	Refs                        []string
	Indexed                     bool // called with count or for_each
	Args                        map[string]hcl.Expression
}

// dirConfig is the syntax of the *.tf files of one directory.
type dirConfig struct {
	Dir       string // slash-separated, relative to the repository, "." for the root
	Resources []resourceDecl
	Modules   []moduleDecl
	Locals    map[string][]string // local name -> refs of its expression
	// For names (names.go) and moved blocks (moved.go).
	LocalExprs map[string]hcl.Expression
	Variables  map[string]variableDecl
	Moves      []moveDecl
	Backend    string // state backend type, "" when none is configured
}

// skippedFile is a Terraform file scan could not use.
type skippedFile struct {
	Rel    string // slash-separated, relative to the repository
	Reason string
	// Unreadable is set for a file that is Terraform but cannot be read (a
	// syntax error): its directory is only partly known. A file whose path the
	// tool cannot name is not Unreadable; it is left out of the estate.
	Unreadable bool
}

// defaultExcluded are directory names that never hold the estate's own code.
var defaultExcluded = map[string]bool{"node_modules": true}

// isTerraformFile reports whether a file name is Terraform or OpenTofu
// configuration: *.tf, *.tofu or the JSON syntax of either (*.tf.json,
// *.tofu.json).
func isTerraformFile(name string) bool {
	for _, suffix := range []string{".tf", ".tofu", ".tf.json", ".tofu.json"} {
		if strings.HasSuffix(name, suffix) {
			return true
		}
	}
	return false
}

// excluded reports whether rel, or a directory above it, matches one of the
// patterns (path.Match syntax, relative to the repository).
func excluded(rel string, patterns []string) bool {
	segs := strings.Split(rel, "/")
	for i := range segs {
		prefix := strings.Join(segs[:i+1], "/")
		for _, pat := range patterns {
			if ok, _ := path.Match(pat, prefix); ok {
				return true
			}
		}
	}
	return false
}

// cleanExcludes normalises exclude patterns and rejects a malformed one.
func cleanExcludes(in []string) ([]string, error) {
	var out []string
	for _, p := range in {
		p = strings.Trim(strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(p)), "./"), "/")
		if p == "" {
			continue
		}
		if _, err := path.Match(p, ""); err != nil {
			return nil, fmt.Errorf("exclude pattern %q: %w", p, err)
		}
		out = append(out, p)
	}
	return out, nil
}

// scan parses every Terraform file under repo (*.tf, *.tofu and their JSON
// forms), skipping .terraform, hidden and node_modules directories and
// anything matching exclude, and returns one dirConfig per directory that has
// any. A file whose path cannot be named, or whose syntax cannot be read, is
// returned in skipped rather than failing the run; the caller decides whether
// that matters. A value that would reach a command and is not of a known shape
// is still an error.
func scan(repo string, exclude []string) (map[string]*dirConfig, []skippedFile, error) {
	files := map[string][]string{}
	var skipped []skippedFile
	err := filepath.WalkDir(repo, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == repo {
			return nil
		}
		rel, err := filepath.Rel(repo, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") || defaultExcluded[d.Name()] || excluded(rel, exclude) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !isTerraformFile(d.Name()) || excluded(rel, exclude) {
			return nil
		}
		if !validRelPath(rel) {
			skipped = append(skipped, skippedFile{Rel: rel, Reason: "it is not a path the tool can name: use letters, digits and . _ - @ % + = : , ~ in file and directory names"})
			return nil
		}
		dir := path.Dir(rel)
		files[dir] = append(files[dir], rel)
		return nil
	})
	if err != nil {
		return nil, nil, fmt.Errorf("read terraform under %s: %w", repo, err)
	}
	out := map[string]*dirConfig{}
	for dir, list := range files {
		sort.Slice(list, func(i, j int) bool {
			if a, b := isOverride(list[i]), isOverride(list[j]); a != b {
				return b
			}
			return list[i] < list[j]
		})
		cfg := newDirConfig(dir)
		for _, rel := range overridden(list) {
			src, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(rel)))
			if err != nil {
				skipped = append(skipped, skippedFile{Rel: rel, Reason: err.Error(), Unreadable: true})
				continue
			}
			file := newDirConfig(dir)
			if err := file.parse(rel, src); err != nil {
				var syn *syntaxError
				if errors.As(err, &syn) {
					skipped = append(skipped, skippedFile{Rel: rel, Reason: syn.Error(), Unreadable: true})
					continue
				}
				return nil, nil, err
			}
			cfg.Resources = append(cfg.Resources, file.Resources...)
			cfg.Modules = append(cfg.Modules, file.Modules...)
			if file.Backend != "" {
				cfg.Backend = file.Backend
			}
			maps.Copy(cfg.Locals, file.Locals)
			maps.Copy(cfg.LocalExprs, file.LocalExprs)
			for name, d := range file.Variables {
				cfg.Variables[name] = cfg.Variables[name].merge(d)
			}
			cfg.Moves = append(cfg.Moves, file.Moves...)
		}
		if len(cfg.Resources) > 0 || len(cfg.Modules) > 0 {
			out[dir] = cfg
		}
	}
	sort.Slice(skipped, func(i, j int) bool { return skipped[i].Rel < skipped[j].Rel })
	return out, skipped, nil
}

func newDirConfig(dir string) *dirConfig {
	return &dirConfig{Dir: dir, Locals: map[string][]string{}, LocalExprs: map[string]hcl.Expression{}, Variables: map[string]variableDecl{}}
}

// isOverride reports whether Terraform reads a file after all the others and
// merges its blocks into theirs.
func isOverride(rel string) bool {
	base := strings.TrimSuffix(path.Base(rel), ".json")
	base = strings.TrimSuffix(strings.TrimSuffix(base, ".tf"), ".tofu")
	return base == "override" || strings.HasSuffix(base, "_override")
}

// overridden drops a *.tf file that has a *.tofu file of the same name:
// OpenTofu reads only the .tofu one.
func overridden(list []string) []string {
	tofu := map[string]bool{}
	for _, rel := range list {
		if base, ok := strings.CutSuffix(rel, ".tofu"); ok {
			tofu[base] = true
		}
		if base, ok := strings.CutSuffix(rel, ".tofu.json"); ok {
			tofu[base] = true
		}
	}
	var out []string
	for _, rel := range list {
		if base, ok := strings.CutSuffix(rel, ".tf"); ok && tofu[base] {
			continue
		}
		if base, ok := strings.CutSuffix(rel, ".tf.json"); ok && tofu[base] {
			continue
		}
		out = append(out, rel)
	}
	return out
}

// syntaxError is a file that is not valid configuration syntax.
type syntaxError struct{ msg string }

func (e *syntaxError) Error() string { return e.msg }

func (c *dirConfig) parse(rel string, src []byte) error {
	if strings.HasSuffix(rel, ".json") {
		return c.parseJSON(rel, src)
	}
	f, diags := hclsyntax.ParseConfig(src, rel, hcl.InitialPos)
	if diags.HasErrors() {
		return &syntaxError{fmt.Sprintf("parse %s: %s", rel, diags.Error())}
	}
	body, ok := f.Body.(*hclsyntax.Body)
	if !ok {
		return nil
	}
	for _, b := range body.Blocks {
		switch b.Type {
		case "resource", "data":
			if len(b.Labels) != 2 {
				continue
			}
			if err := checkLabels(rel, b.Type, b.Labels, b.TypeRange.Start.Line); err != nil {
				return err
			}
			if b.Type == "data" {
				continue
			}
			c.Resources = append(c.Resources, resourceDecl{
				Type: b.Labels[0], Name: b.Labels[1], File: rel,
				Line: b.TypeRange.Start.Line, Refs: bodyRefs(b.Body),
				Indexed: b.Body.Attributes["count"] != nil || b.Body.Attributes["for_each"] != nil,
				Naming:  naming(b.Labels[0], func(n string) hcl.Expression { return syntaxExpr(b.Body, n) }),
			})
		case "module":
			if len(b.Labels) != 1 {
				continue
			}
			if err := checkLabels(rel, b.Type, b.Labels, b.TypeRange.Start.Line); err != nil {
				return err
			}
			src, ver := b.Body.Attributes["source"], b.Body.Attributes["version"]
			if err := checkModuleCall(rel, b.Labels[0], b.TypeRange.Start.Line, literal(src), literal(ver)); err != nil {
				return err
			}
			c.Modules = append(c.Modules, moduleDecl{
				Name: b.Labels[0], File: rel,
				Line:    b.TypeRange.Start.Line,
				Source:  cleanSource(literal(src)),
				Version: literal(ver),
				Refs:    bodyRefs(b.Body),
				Indexed: b.Body.Attributes["count"] != nil || b.Body.Attributes["for_each"] != nil,
				Args:    syntaxArgs(b.Body),
			})
		case "terraform":
			if t := backendOf(b); t != "" {
				c.Backend = t
			}
		case "locals":
			for name, a := range b.Body.Attributes {
				c.Locals[name] = exprRefs(a.Expr)
				c.LocalExprs[name] = a.Expr
			}
		case "variable":
			if len(b.Labels) == 1 {
				c.Variables[b.Labels[0]] = variableDecl{
					Default:   syntaxExpr(b.Body, "default"),
					Sensitive: b.Body.Attributes["sensitive"] != nil,
				}
			}
		case "moved":
			c.addMove(syntaxExpr(b.Body, "from"), syntaxExpr(b.Body, "to"))
		}
	}
	return nil
}

// jsonSchema picks the blocks of Terraform's JSON syntax this tool reads.
var jsonSchema = &hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{
	{Type: "resource", LabelNames: []string{"type", "name"}},
	{Type: "data", LabelNames: []string{"type", "name"}},
	{Type: "module", LabelNames: []string{"name"}},
	{Type: "locals"},
	{Type: "variable", LabelNames: []string{"name"}},
	{Type: "moved"},
	{Type: "terraform"},
}}

// parseJSON reads the JSON syntax (*.tf.json, as CDK for Terraform writes it).
func (c *dirConfig) parseJSON(rel string, src []byte) error {
	f, diags := hcljson.Parse(src, rel)
	if diags.HasErrors() {
		return &syntaxError{fmt.Sprintf("parse %s: %s", rel, diags.Error())}
	}
	content, _, diags := f.Body.PartialContent(jsonSchema)
	if diags.HasErrors() {
		return &syntaxError{fmt.Sprintf("parse %s: %s", rel, diags.Error())}
	}
	for _, b := range content.Blocks {
		if b.Type == "terraform" {
			if t := jsonBackendOf(b.Body); t != "" {
				c.Backend = t
			}
			continue
		}
		attrs, diags := b.Body.JustAttributes()
		if diags.HasErrors() {
			return &syntaxError{fmt.Sprintf("parse %s: %s", rel, diags.Error())}
		}
		line := b.DefRange.Start.Line
		indexed := attrs["count"] != nil || attrs["for_each"] != nil
		switch b.Type {
		case "resource", "data":
			if err := checkLabels(rel, b.Type, b.Labels, line); err != nil {
				return err
			}
			if b.Type == "data" {
				continue
			}
			var refs []string
			for _, a := range attrs {
				refs = append(refs, exprRefs(a.Expr)...)
			}
			c.Resources = append(c.Resources, resourceDecl{
				Type: b.Labels[0], Name: b.Labels[1], File: rel, Line: line, Refs: refs, Indexed: indexed,
				Naming: naming(b.Labels[0], func(n string) hcl.Expression { return jsonExpr(attrs, n) }),
			})
		case "module":
			if err := checkLabels(rel, b.Type, b.Labels, line); err != nil {
				return err
			}
			srcAttr, verAttr := attrs["source"], attrs["version"]
			if err := checkModuleCall(rel, b.Labels[0], line, literalExpr(srcAttr), literalExpr(verAttr)); err != nil {
				return err
			}
			var refs []string
			for _, a := range attrs {
				refs = append(refs, exprRefs(a.Expr)...)
			}
			c.Modules = append(c.Modules, moduleDecl{
				Name: b.Labels[0], File: rel, Line: line, Refs: refs, Indexed: indexed,
				Source: cleanSource(literalExpr(srcAttr)), Version: literalExpr(verAttr), Args: jsonArgs(attrs),
			})
		case "locals":
			for name, a := range attrs {
				c.Locals[name] = exprRefs(a.Expr)
				c.LocalExprs[name] = a.Expr
			}
		case "variable":
			c.Variables[b.Labels[0]] = variableDecl{Default: jsonExpr(attrs, "default"), Sensitive: attrs["sensitive"] != nil}
		case "moved":
			c.addMove(jsonExpr(attrs, "from"), jsonExpr(attrs, "to"))
		}
	}
	return nil
}

func syntaxExpr(b *hclsyntax.Body, name string) hcl.Expression {
	if a := b.Attributes[name]; a != nil {
		return a.Expr
	}
	return nil
}

func syntaxArgs(b *hclsyntax.Body) map[string]hcl.Expression {
	out := map[string]hcl.Expression{}
	for name, a := range b.Attributes {
		out[name] = a.Expr
	}
	return out
}

func jsonExpr(attrs hcl.Attributes, name string) hcl.Expression {
	if a := attrs[name]; a != nil {
		return a.Expr
	}
	return nil
}

func jsonArgs(attrs hcl.Attributes) map[string]hcl.Expression {
	out := map[string]hcl.Expression{}
	for name, a := range attrs {
		out[name] = a.Expr
	}
	return out
}

// checkLabels fails for a resource type or name, data source or module name
// that is not a Terraform identifier.
func checkLabels(rel, blockType string, labels []string, line int) error {
	kind := []string{"type", "name"}
	if blockType == "module" {
		kind = []string{"name"}
	}
	for i, l := range labels {
		if !validIdent(l) {
			return fmt.Errorf("%s:%d: %s %s %q is not a Terraform identifier", rel, line, blockType, kind[i], l)
		}
	}
	return nil
}

// checkModuleCall fails for a module source or version that holds characters
// no source or version has.
func checkModuleCall(rel, name string, line int, source, version string) error {
	if source != "" && !sourceRE.MatchString(source) {
		return fmt.Errorf("%s:%d: module %q source %q is not a path, registry address or URL", rel, line, name, cleanSource(source))
	}
	if version != "" && !versionRE.MatchString(version) {
		return fmt.Errorf("%s:%d: module %q version %q is not a version constraint", rel, line, name, version)
	}
	return nil
}

// literal returns an attribute's value only when it is a plain string
// literal (module source and version); anything computed gives "".
func literal(a *hclsyntax.Attribute) string {
	if a == nil {
		return ""
	}
	return literalValue(a.Expr)
}

// literalExpr is literal for an attribute of the JSON syntax.
func literalExpr(a *hcl.Attribute) string {
	if a == nil {
		return ""
	}
	return literalValue(a.Expr)
}

func literalValue(e hcl.Expression) string {
	v, diags := e.Value(nil)
	if diags.HasErrors() || v.IsNull() || !v.IsKnown() || v.Type() != cty.String {
		return ""
	}
	return v.AsString()
}

func bodyRefs(b *hclsyntax.Body) []string {
	var refs []string
	for _, a := range b.Attributes {
		refs = append(refs, exprRefs(a.Expr)...)
	}
	for _, nb := range b.Blocks {
		refs = append(refs, bodyRefs(nb.Body)...)
	}
	return refs
}

// exprRefs returns the references an expression makes, as "type.name",
// "module.name" or "local.name".
func exprRefs(e hcl.Expression) []string {
	var refs []string
	for _, tr := range e.Variables() {
		if len(tr) < 2 {
			continue
		}
		attr, ok := tr[1].(hcl.TraverseAttr)
		if !ok {
			continue
		}
		root := tr.RootName()
		switch {
		case root == "module" || root == "local":
			refs = append(refs, root+"."+attr.Name)
		case strings.Contains(root, "_"):
			refs = append(refs, root+"."+attr.Name)
		}
	}
	return refs
}

// isLocalSource reports whether a module source is a path inside the repository.
func isLocalSource(s string) bool {
	return s == "." || s == ".." || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../")
}
