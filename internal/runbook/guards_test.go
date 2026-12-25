// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// The guards below read every runbook that can be generated: one environment
// for each resource type of each procedure's recipes, one for each state
// backend and one for each type that can fail over. A new recipe is covered
// because it is in the registry, not because anyone lists it here.

// backendTypes are all the backends Terraform and OpenTofu have, "" being none.
var backendTypes = []string{
	"", "local", "remote", "cloud", "azurerm", "consul", "cos", "gcs", "http", "kubernetes", "oss", "pg", "s3", "oci",
}

var sampleRegions = map[string][2]string{
	"aws": {"eu-west-1", "eu-west-2"}, "azure": {"westeurope", "northeurope"}, "google": {"europe-west2", "europe-west1"},
}

func sample(address, typ string, region int) estate.Resource {
	return res(address, typ, sampleRegions[cloud(typ)][region], "111122223333")
}

func recipeTypes() []string {
	seen := map[string]bool{}
	for _, p := range procedures {
		for t := range p.recipes {
			seen[t] = true
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

// environments are the generated cases, by name.
func environments() map[string]estate.Environment {
	out := map[string]estate.Environment{}
	for _, typ := range recipeTypes() {
		one := sample(typ+".x", typ, 0)
		out[typ] = estate.Environment{Name: "prod", Resources: []estate.Resource{one}}

		// With an instance, and with everything a recipe reads from the rest of
		// the environment declared beside it.
		many := one
		many.Instance = one.Address + estate.InstanceKey
		env := estate.Environment{Name: "prod", Resources: []estate.Resource{many}}
		beside := []string{}
		for _, s := range restoreSettings[typ] {
			beside = append(beside, s.typ)
		}
		if typ == "aws_ecs_service" {
			beside = append(beside, "aws_appautoscaling_target")
		}
		for _, b := range beside {
			env.Resources = append(env.Resources, sample(b+".x", b, 0))
		}
		out[typ+" with instances"] = env

		if hasRecipe(typ) {
			out[typ+" in two regions"] = estate.Environment{Name: "prod", Resources: []estate.Resource{one, sample(typ+".dr", typ, 1)}}
		}
	}
	for _, backend := range backendTypes {
		for _, typ := range []string{"aws_vpc", "azurerm_resource_group", "google_compute_network"} {
			env := estate.Environment{Name: "prod", Resources: []estate.Resource{sample(typ+".x", typ, 0)}}
			if backend != "" {
				env.Backends = map[string]string{"envs/prod": backend}
			}
			out["backend "+backend+" "+typ] = env
		}
	}
	return out
}

// eachRunbook calls f with every runbook of every generated case.
func eachRunbook(t *testing.T, f func(where string, rb Runbook)) {
	t.Helper()
	envs := environments()
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(envs)) {
		for _, rb := range Plan(envs[name]) {
			seen[rb.ID] = true
			f(name+"/"+rb.ID, rb)
		}
	}
	for _, p := range procedures {
		if p.id != FindingRespond && !seen[p.id] {
			t.Fatalf("no generated case has the procedure %s", p.id)
		}
	}
}

// lists are the two numbered lists of a runbook as rendered: the steps and the
// ones that roll back.
func lists(rb Runbook) (steps, back []Step) {
	for _, s := range rb.Steps {
		if text, undo := rollbackText(s.Text); undo {
			s.Text = text
			back = append(back, s)
			continue
		}
		steps = append(steps, s)
	}
	return steps, back
}

var (
	// A value noted before the change is only good for putting it back.
	beforeChange = regexp.MustCompile(`<PREVIOUS_|(put-object .*--body|blob upload .*--file|\bcp) <STATE_COPY_FILE>`)
	undoes       = regexp.MustCompile(`(?i)way back:|^(undo|revert|roll ?back|re-?enable|fail back)\b|attach the old \w+ again|the copy you took before|traffic (back )?to (the )?(revision|latest revision).*(before|again)|when it is fixed`)
	saysSo       = regexp.MustCompile(`(?i)\b(cannot be undone|no way back|for good|overwrit\w*|lost|delet\w*|replac\w*|one way|exactly that plan|never|first|only (when|if|after))\b`)
	noWayBack    = regexp.MustCompile(`(?i)cannot be undone|no way back|cannot be restored|one way`)
)

func TestGuardNothingThatUndoesIsUnderSteps(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		steps, _ := lists(rb)
		for _, s := range steps {
			if undoes.MatchString(s.Text) || beforeChange.MatchString(s.Command) {
				t.Errorf("%s: undoes the work under Steps: %s %s", where, s.Text, s.Command)
			}
		}
	})
}

// Every command that changes something has a read or a backup before it, and
// one that destroys says what it costs.
func TestGuardChangesAreCheckedFirstAndDestructionIsSaid(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		steps, back := lists(rb)
		checked := false
		for i, s := range append(steps, back...) {
			if strings.HasPrefix(s.Text, "Back up") {
				checked = true
			}
			c, ok := ClassOf(s.Command)
			if s.Command == "" || !ok {
				continue
			}
			if c == Read {
				checked = true
				continue
			}
			if !checked {
				t.Errorf("%s: step %d changes something before any check or backup: %s", where, i+1, s.Command)
			}
			if c == Destroy && !saysSo.MatchString(s.Text) {
				t.Errorf("%s: destroys without saying so: %q %s", where, s.Text, s.Command)
			}
		}
	})
}

func TestGuardStepsEndWithACheck(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		steps, _ := lists(rb)
		var last Step
		for _, s := range steps {
			if s.Command != "" {
				last = s
			}
		}
		if c, _ := ClassOf(last.Command); c != Read {
			t.Errorf("%s: the last command of the steps is not a check: %q", where, last.Command)
		}
	})
}

func TestGuardThereIsAWayBackOrTheSentenceThatThereIsNone(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		changes, said := false, false
		for _, s := range rb.Steps {
			if c, ok := ClassOf(s.Command); ok && c != Read {
				changes = true
			}
			said = said || noWayBack.MatchString(s.Text)
		}
		if _, back := lists(rb); changes && len(back) == 0 && !said {
			t.Errorf("%s: no way back and no sentence that there is none", where)
		}
	})
}

// limits are the "below" that is about a number and not about a step.
var limits = strings.NewReplacer("go below", "", "is below", "", "or below", "")

// "above" and "below" point at a step of the same list: the other list has its
// own heading and numbers.
func TestGuardAboveAndBelowStayInTheirList(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		steps, back := lists(rb)
		for _, list := range [][]Step{steps, back} {
			for i, s := range list {
				low := limits.Replace(strings.ToLower(s.Text))
				if i == 0 && strings.Contains(low, "above") {
					t.Errorf("%s: nothing is above the first step of its list: %s", where, s.Text)
				}
				if i == len(list)-1 && (strings.Contains(low, "below") || strings.Contains(low, "next step")) {
					t.Errorf("%s: nothing is below the last step of its list: %s", where, s.Text)
				}
			}
		}
		for _, s := range back {
			if strings.Contains(strings.ToLower(s.Text), "backup above") || strings.Contains(strings.ToLower(s.Text), "change above") {
				t.Errorf("%s: a rollback step points into the steps as if they were its own list: %s", where, s.Text)
			}
		}
	})
}

// With blob versioning on, undelete does not bring a blob back.
func TestGuardBlobUndeleteSaysWhatVersioningDoes(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		for _, s := range rb.Steps {
			if strings.Contains(s.Command, "storage blob undelete") && !strings.Contains(s.Text, "versioning") {
				t.Errorf("%s: undelete without the versioning note: %s", where, s.Text)
			}
		}
	})
}

// A command that can return a secret writes it to a file, or prints only what
// is not the secret.
func TestGuardNoCommandPrintsASecret(t *testing.T) {
	reads := regexp.MustCompile(`get-secret-value|keyvault secret (show|download)|secrets versions access|keys list-keys|account keys list|list-keys|get-auth-string|get-login-password|connection-string show|with-decryption|--format=export|webapp config appsettings|functionapp config appsettings`)
	toFile := regexp.MustCompile(`--out-file |--file |> <\w+_FILE>`)
	for _, tpl := range CommandTemplates {
		if reads.MatchString(tpl) && !toFile.MatchString(tpl) {
			t.Errorf("prints a secret: %s", tpl)
		}
		if strings.Contains(tpl, "keyvault secret set") && !strings.Contains(tpl, "--query id ") {
			t.Errorf("az prints the value it sets unless a query leaves it out: %s", tpl)
		}
	}
}

func TestGuardNoCommandForAnotherTeamsResource(t *testing.T) {
	envs := environments()
	for _, name := range slices.Sorted(maps.Keys(envs)) {
		env := envs[name]
		theirs := env.Resources[0]
		theirs.Address, theirs.Held = theirs.Type+".theirs", estate.HeldTeam
		theirs.Instance = ""
		mine := len(env.Resources)
		env.Resources = append(slices.Clone(env.Resources), theirs)
		for i := range env.Resources[:mine] {
			env.Edges = append(env.Edges, estate.Edge{From: env.Resources[i].Address, To: theirs.Address})
		}
		for _, rb := range Plan(env) {
			for _, s := range rb.Steps {
				if s.Address == theirs.Address || strings.Contains(s.Command, theirs.Address) {
					t.Errorf("%s/%s: a step for another team's resource: %s %s", name, rb.ID, s.Text, s.Command)
				}
			}
		}
		for i := range env.Resources {
			env.Resources[i].Held = estate.HeldTeam
		}
		if got := Plan(env); len(got) != 0 {
			t.Errorf("%s: runbooks for resources that are all another team's: %v", name, ids(got))
		}
	}
}

func TestGuardEveryPlaceholderIsExplainedAndEveryExplanationUsed(t *testing.T) {
	used := map[string]bool{"<REGION>": true, "<SUBSCRIPTION_ID>": true, "<PROJECT_ID>": true} // stand-ins of fill
	use := func(where, s string) {
		for _, p := range PlaceholdersIn(s) {
			used[p] = true
			if Placeholders[p] == "" {
				t.Errorf("%s: %s is not explained", where, p)
			}
		}
	}
	for _, tpl := range CommandTemplates {
		use(tpl, tpl)
	}
	eachRunbook(t, func(where string, rb Runbook) {
		for _, s := range rb.Steps {
			use(where, s.Text+" "+s.Command)
		}
		doc := renderOne(t, rb)
		_, table, _ := strings.Cut(doc, "## Values to fill in")
		table, _, _ = strings.Cut(table, "\n## ")
		for _, p := range PlaceholdersIn(strings.Join(stepTexts(rb), " ")) {
			if !strings.Contains(table, "| `"+p+"` |") {
				t.Errorf("%s: %s has no row in the table of values", where, p)
			}
		}
	})
	for p := range Placeholders {
		if !used[p] {
			t.Errorf("%s is explained and used nowhere", p)
		}
	}
}

func stepTexts(rb Runbook) []string {
	var out []string
	for _, s := range rb.Steps {
		out = append(out, s.Text+" "+s.Command)
	}
	return out
}

func TestEveryStepCommandIsLabelledWithItsClass(t *testing.T) {
	eachRunbook(t, func(where string, rb Runbook) {
		doc := renderOne(t, rb)
		n := 0
		for _, s := range rb.Steps {
			if s.Command != "" {
				n++
			}
		}
		got := 0
		for _, c := range []Class{Read, Change, Destroy} {
			got += strings.Count(doc, fmt.Sprintf(" *%s.* ", c))
		}
		if got < n {
			t.Errorf("%s: %d commands, %d labels", where, n, got)
		}
	})
}

func TestClassOf(t *testing.T) {
	for tpl, want := range map[string]Class{
		tfPlanTarget: Read, tfApplyPlan: Destroy, tfStateRm: Change, tfImport: Change, tfForceUnlock: Destroy,
		awsRDSDescribe: Read, awsRDSWaitInstance: Read, awsRDSSnapshot: Change, awsRDSPromote: Destroy,
		awsS3Undelete: Destroy, awsS3CopyBack: Destroy, awsStateCopy: Read, awsStateRestore: Destroy,
		azStateCopy: Read, azStateRestore: Destroy, azTMDisable: Destroy, azTMEnable: Change,
		gcsCopyBack: Destroy, gcStateCopy: Read, gcStateRestore: Destroy, localStateCopy: Read,
		localStateRestore: Destroy, gcSQLRestore: Destroy, awsEC2Stop: Destroy, gcSecretAccess: Read,
		"aws rds delete-db-instance": Destroy, "az vm deallocate": Destroy, "gcloud projects frobnicate": Destroy,
	} {
		if got := classOf(tpl); got != want {
			t.Errorf("%s: %s, want %s", tpl, got, want)
		}
	}
}

// An AWS permission is named after the API operation the command calls, so one
// written from memory does not pass. The exceptions are the operations whose
// IAM action is called something else (the service authorization reference).
func TestGuardAWSPermissionsAreTheOperationsCalled(t *testing.T) {
	prefix := map[string]string{"s3api": "s3", "docdb": "rds", "neptune": "rds", "elbv2": "elasticloadbalancing", "opensearch": "es"}
	named := map[string]string{
		"s3api head-object":                            "s3:GetObject",
		"s3api list-object-versions":                   "s3:ListBucketVersions",
		"s3api get-object":                             "s3:GetObject s3:GetObjectVersion",
		"s3api delete-object":                          "s3:DeleteObjectVersion",
		"s3api copy-object":                            "s3:PutObject",
		"s3 sync":                                      "s3:ListBucket",
		"logs tail":                                    "logs:FilterLogEvents",
		"eks update-kubeconfig":                        "eks:DescribeCluster",
		"ec2 wait image-available":                     "ec2:DescribeImages",
		"ec2 wait instance-status-ok":                  "ec2:DescribeInstanceStatus",
		"ec2 wait instance-stopped":                    "ec2:DescribeInstances",
		"ec2 wait snapshot-completed":                  "ec2:DescribeSnapshots",
		"ec2 wait volume-available":                    "ec2:DescribeVolumes",
		"dynamodb wait table-exists":                   "dynamodb:DescribeTable",
		"ecs wait services-stable":                     "ecs:DescribeServices",
		"redshift wait cluster-restored":               "redshift:DescribeClusters",
		"redshift wait snapshot-available":             "redshift:DescribeClusterSnapshots",
		"route53 wait resource-record-sets-changed":    "route53:GetChange",
		"rds wait db-instance-available":               "rds:DescribeDBInstances",
		"rds wait db-cluster-available":                "rds:DescribeDBClusters",
		"rds wait db-snapshot-available":               "rds:DescribeDBSnapshots",
		"docdb wait db-instance-available":             "rds:DescribeDBInstances",
		"neptune wait db-instance-available":           "rds:DescribeDBInstances",
		"rds wait db-cluster-snapshot-available":       "rds:DescribeDBClusterSnapshots",
		"elasticache wait cache-cluster-available":     "elasticache:DescribeCacheClusters",
		"elasticache wait replication-group-available": "elasticache:DescribeReplicationGroups",
	}
	for _, tpl := range CommandTemplates {
		path := commandPath(tpl)
		if path[0] != "aws" || len(permissions[tpl]) == 0 {
			continue
		}
		key := strings.Join(path[1:], " ")
		want := strings.Fields(named[key])
		if len(want) == 0 {
			action := prefix[path[1]]
			if action == "" {
				action = path[1]
			}
			action += ":"
			for _, w := range strings.Split(path[2], "-") {
				action += strings.ToUpper(w[:1]) + w[1:]
			}
			want = []string{action}
		}
		// IAM action names are not case sensitive: DbCluster is DBCluster.
		if !slices.ContainsFunc(permissions[tpl], func(p string) bool {
			return slices.ContainsFunc(want, func(w string) bool { return strings.EqualFold(p, w) })
		}) {
			t.Errorf("aws %s: needs %v, the permissions are %v", key, want, permissions[tpl])
		}
	}
}
