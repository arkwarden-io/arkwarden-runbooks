// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func TestGolden(t *testing.T) {
	for cloudName, env := range fixtures() {
		for _, rb := range Plan(env) {
			t.Run(cloudName+"/"+rb.ID, func(t *testing.T) {
				var buf bytes.Buffer
				if err := Render(&buf, rb, nil); err != nil {
					t.Fatal(err)
				}
				path := filepath.Join("testdata", cloudName, rb.ID+".md")
				if *update {
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
						t.Fatal(err)
					}
					return
				}
				want, err := os.ReadFile(path)
				if err != nil {
					t.Fatalf("%v (run go test -update)", err)
				}
				if !bytes.Equal(buf.Bytes(), want) {
					t.Errorf("%s differs from the golden file; run go test -update and review the diff\n--- got ---\n%s", path, buf.String())
				}
			})
		}
	}
}

func ids(rbs []Runbook) []string {
	var out []string
	for _, rb := range rbs {
		out = append(out, rb.ID)
	}
	return out
}

func TestPlanChoosesProcedures(t *testing.T) {
	all := []string{
		DBRestore, StorageRestore, SecretRotate, KeyRotate, CertRenew, ServiceScale, RegionFailover,
		DataRestore, StateRecover, ServiceDiagnose, ServiceRestart, DNSChange, Decommission,
	}
	want := map[string][]string{
		"aws":    all,
		"azure":  all,
		"google": all,
	}
	for name, env := range fixtures() {
		if got := ids(Plan(env)); !reflect.DeepEqual(got, want[name]) {
			t.Errorf("%s: got %v, want %v", name, got, want[name])
		}
	}
}

func TestPlanOnlyWhenResourcesExist(t *testing.T) {
	if got := Plan(estate.Environment{}); len(got) != 0 {
		t.Errorf("empty environment: got %v", ids(got))
	}
	env := estate.Environment{Resources: []estate.Resource{res("aws_vpc.main", "aws_vpc", "eu-west-1", "1")}}
	if got := Plan(env); !reflect.DeepEqual(ids(got), []string{StateRecover}) {
		t.Errorf("vpc only: got %v", ids(got))
	}
	env = estate.Environment{Resources: []estate.Resource{res("aws_kms_key.a", "aws_kms_key", "eu-west-1", "1")}}
	got := Plan(env)
	if !reflect.DeepEqual(ids(got), []string{KeyRotate, StateRecover}) || !reflect.DeepEqual(got[0].Resources, []string{"aws_kms_key.a"}) {
		t.Errorf("one key: got %+v", got)
	}
}

func TestFailoverNeedsTwoRegions(t *testing.T) {
	a := res("aws_db_instance.a", "aws_db_instance", "eu-west-1", "1")
	b := res("aws_db_instance.b", "aws_db_instance", "eu-west-1", "1")
	for _, rb := range Plan(estate.Environment{Resources: []estate.Resource{a, b}}) {
		if rb.ID == RegionFailover {
			t.Fatal("two instances in one region must not plan a failover")
		}
	}
	b.Region = "eu-west-2"
	var found bool
	for _, rb := range Plan(estate.Environment{Resources: []estate.Resource{a, b}}) {
		if rb.ID == RegionFailover {
			found = true
			if !reflect.DeepEqual(rb.Resources, []string{"aws_db_instance.a", "aws_db_instance.b"}) {
				t.Errorf("resources %v", rb.Resources)
			}
		}
	}
	if !found {
		t.Fatal("two regions must plan a failover")
	}
}

func TestPlanNeverReturnsFindingRespond(t *testing.T) {
	for name, env := range fixtures() {
		for _, rb := range Plan(env) {
			if rb.ID == FindingRespond {
				t.Errorf("%s: finding-respond planned", name)
			}
		}
	}
}

func TestDeterministic(t *testing.T) {
	for name, env := range fixtures() {
		first := Plan(env)
		rev := env
		rev.Resources = append([]estate.Resource(nil), env.Resources...)
		for i, j := 0, len(rev.Resources)-1; i < j; i, j = i+1, j-1 {
			rev.Resources[i], rev.Resources[j] = rev.Resources[j], rev.Resources[i]
		}
		if !reflect.DeepEqual(first, Plan(rev)) {
			t.Errorf("%s: Plan depends on resource order", name)
		}
	}
}

// emitted returns every command the fixtures produce, with the step it is on.
func emitted() []Step {
	var out []Step
	for _, env := range fixtures() {
		for _, rb := range Plan(env) {
			for _, s := range rb.Steps {
				if s.Command != "" {
					out = append(out, s)
				}
			}
		}
	}
	return out
}

func TestEveryCommandMatchesATemplate(t *testing.T) {
	for _, s := range emitted() {
		m, ok := MatchCommand(s.Command)
		if !ok {
			t.Errorf("no template matches %q", s.Command)
			continue
		}
		for _, a := range m.Addresses {
			if a != s.Address {
				t.Errorf("command %q names %q, step says %q", s.Command, a, s.Address)
			}
		}
	}
}

func TestEveryTemplateIsUsed(t *testing.T) {
	MatchCommand("") // compile
	cmds := emitted()
	for i, c := range patterns {
		var used bool
		for _, s := range cmds {
			if c.re.MatchString(s.Command) {
				used = true
				break
			}
		}
		// The handbook pages' templates are covered in package render.
		if !used && !slices.Contains(HandbookTemplates, CommandTemplates[i]) {
			t.Errorf("template is never emitted by the fixtures: %s", CommandTemplates[i])
		}
	}
}

func TestTemplatesAreDistinct(t *testing.T) {
	seen := map[string]bool{}
	for _, tpl := range CommandTemplates {
		if seen[tpl] {
			t.Errorf("duplicate template %s", tpl)
		}
		seen[tpl] = true
		if strings.ContainsAny(tpl, "\n\t") || tpl != strings.TrimSpace(tpl) {
			t.Errorf("template is not one clean line: %q", tpl)
		}
	}
}

func TestPlaceholdersAreDocumented(t *testing.T) {
	used := map[string]bool{}
	for _, tpl := range CommandTemplates {
		for _, p := range PlaceholdersIn(tpl) {
			used[p] = true
			if _, ok := Placeholders[p]; !ok {
				t.Errorf("%s in %q is not in Placeholders", p, tpl)
			}
		}
	}
	for _, rbs := range fixtures() {
		for _, rb := range Plan(rbs) {
			for _, s := range rb.Steps {
				for _, p := range PlaceholdersIn(s.Text + " " + s.Command) {
					used[p] = true
					if _, ok := Placeholders[p]; !ok {
						t.Errorf("%s in step %q is not in Placeholders", p, s.Text)
					}
				}
			}
		}
	}
	fallbacks := map[string]bool{"<REGION>": true, "<SUBSCRIPTION_ID>": true, "<PROJECT_ID>": true}
	var orphans []string
	for p := range Placeholders {
		if !used[p] && !fallbacks[p] {
			orphans = append(orphans, p)
		}
	}
	sort.Strings(orphans)
	if len(orphans) > 0 {
		t.Errorf("placeholders no command uses: %v", orphans)
	}
}

func TestStepsAreWellFormed(t *testing.T) {
	for name, env := range fixtures() {
		for _, rb := range Plan(env) {
			if rb.Title == "" || len(rb.Steps) == 0 {
				t.Errorf("%s/%s: empty", name, rb.ID)
			}
			hasRollback := false
			for _, s := range rb.Steps {
				if strings.TrimSpace(s.Text) == "" {
					t.Errorf("%s/%s: step without text", name, rb.ID)
				}
				if strings.HasPrefix(s.Text, "Rollback") {
					hasRollback = true
				}
				if tokenRE.MatchString(s.Command) {
					t.Errorf("%s/%s: unfilled hole in %q", name, rb.ID, s.Command)
				}
			}
			if !hasRollback && rb.ID != StorageRestore && rb.ID != DBRestore {
				for _, s := range rb.Steps {
					if strings.Contains(s.Text, "Rollback") {
						hasRollback = true
					}
				}
			}
			if !hasRollback && rb.ID != ServiceDiagnose {
				t.Errorf("%s/%s: no rollback step", name, rb.ID)
			}
		}
	}
}

func TestFillQuotesAndFallbacks(t *testing.T) {
	r := res(`aws_s3_bucket.logs["audit"]`, "aws_s3_bucket", "", "")
	r.Root = ""
	got := fill(tfPlanTarget, r)
	want := `terraform -chdir=. plan -target='aws_s3_bucket.logs["audit"]'`
	if got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	m, ok := MatchCommand(got)
	if !ok || !reflect.DeepEqual(m.Addresses, []string{`aws_s3_bucket.logs["audit"]`}) || !reflect.DeepEqual(m.Roots, []string{"."}) {
		t.Errorf("MatchCommand(%s) = %+v, %v", got, m, ok)
	}
	if got := fill(awsS3Versioning, r); !strings.Contains(got, "--region <REGION>") {
		t.Errorf("aws fallback: %s", got)
	}
	g := res("google_kms_crypto_key.k", "google_kms_crypto_key", "", "")
	if got := fill(gcKeyRotate, g); !strings.Contains(got, "--location <REGION> --project <PROJECT_ID>") {
		t.Errorf("a key ring has no default location: %s", got)
	}
	b := res("google_storage_bucket.b", "google_storage_bucket", "", "")
	if got := fill(gcsDescribe, b); !strings.Contains(got, "--project <PROJECT_ID>") {
		t.Errorf("google project fallback: %s", got)
	}
	c := res("google_certificate_manager_certificate.c", "google_certificate_manager_certificate", "", "")
	if got := fill(gcCertDescribe, c); !strings.Contains(got, "--location global ") {
		t.Errorf("a certificate defaults to the global location: %s", got)
	}
	run := res("google_cloud_run_v2_service.api", "google_cloud_run_v2_service", "", "")
	if got := fill(gcRunDescribe, run); !strings.Contains(got, "--region <REGION> --project <PROJECT_ID>") {
		t.Errorf("a Cloud Run service has no global location: %s", got)
	}
}

func TestMatchCommandRejects(t *testing.T) {
	for _, line := range []string{
		"",
		"rm -rf /",
		"terraform apply -auto-approve",
		"terraform -chdir=. plan -target=a.b; rm -rf /",
		"aws rds delete-db-instance --db-instance-identifier <DB_INSTANCE_ID>",
		"aws rds describe-db-instances --region eu-west-1 --db-instance-identifier prod-db",
		// holes hold a bare word or one single-quoted string, nothing else
		"terraform -chdir=envs/prod plan -target=a.b$(id)",
		"terraform -chdir=envs/prod plan -target=a.b`id`",
		"terraform -chdir=envs/prod plan -target='a.b'x'",
		"terraform -chdir=envs/prod plan -target='a.b' -target='c.d'",
		"terraform -chdir=envs/prod plan -target=<ADDRESS>",
		"terraform -chdir=<ROOT> plan -detailed-exitcode",
		"terraform -chdir='' plan -detailed-exitcode",
		"aws s3api get-bucket-versioning --region '' --bucket <BUCKET_NAME>",
		"gcloud secrets versions list <SECRET_ID> --project ''",
		"terraform -chdir='a\nb' plan -detailed-exitcode",
		"terraform -chdir=envs/prod|tee plan -detailed-exitcode",
		"aws s3api get-bucket-versioning --region <BUCKET_NAME> --bucket <BUCKET_NAME>",
		"aws s3api get-bucket-versioning --region --profile=x --bucket <BUCKET_NAME>",
		"aws s3api get-bucket-versioning --region eu-west-1;id --bucket <BUCKET_NAME>",
		"aws s3api get-bucket-versioning --region 'eu-west-1 --bucket <BUCKET_NAME>",
	} {
		if _, ok := MatchCommand(line); ok {
			t.Errorf("accepted %q", line)
		}
	}
}

type fakeProse struct {
	text map[int]string
	err  error
	seen context.Context
}

func (f *fakeProse) Expand(ctx context.Context, _ Runbook) (map[int]string, error) {
	f.seen = ctx
	return f.text, f.err
}

func TestRenderProse(t *testing.T) {
	rb := Plan(awsEnv())[2] // secret-rotate
	var plain, withProse bytes.Buffer
	if err := Render(&plain, rb, nil); err != nil {
		t.Fatal(err)
	}
	p := &fakeProse{text: map[int]string{0: "The API reads this secret at start-up.\nRestart it after the change."}}
	if err := RenderContext(context.Background(), &withProse, rb, p); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(withProse.String(), "   The API reads this secret at start-up.\n   Restart it after the change.\n") {
		t.Errorf("prose not indented under step 1:\n%s", withProse.String())
	}
	if !strings.Contains(withProse.String(), "\n   "+ModelNoteMarker+"\n\n   The API reads this secret at start-up.\n") {
		t.Errorf("model note not labelled as model-written:\n%s", withProse.String())
	}
	if strings.Contains(plain.String(), ModelNoteMarker) {
		t.Errorf("a runbook with no model note carries the marker:\n%s", plain.String())
	}
	if plain.String() == withProse.String() {
		t.Error("prose changed nothing")
	}

	boom := errors.New("boom")
	if err := Render(&bytes.Buffer{}, rb, &fakeProse{err: boom}); !errors.Is(err, boom) {
		t.Errorf("error not wrapped: %v", err)
	}
}

func TestRestoreSettingsAreReadFromTheGroupsBesideTheDatabase(t *testing.T) {
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{
		res("aws_db_instance.main", "aws_db_instance", "eu-west-1", "1"),
		res("aws_db_subnet_group.a", "aws_db_subnet_group", "eu-west-1", "1"),
		res("aws_db_subnet_group.b", "aws_db_subnet_group", "eu-west-1", "1"),
		res("module.net.aws_db_parameter_group.other", "aws_db_parameter_group", "eu-west-1", "1"),
	}}
	var steps []Step
	for _, rb := range Plan(env) {
		if rb.ID == DBRestore {
			steps = rb.Steps
		}
	}
	var got []string
	for _, s := range steps {
		if strings.Contains(s.Text, "<DB_SUBNET_GROUP>") && s.Address != "aws_db_instance.main" && strings.HasPrefix(s.Text, "Read") {
			got = append(got, s.Address)
			if !strings.Contains(s.Text, "declares 2 of these") {
				t.Errorf("an unreferenced group among two is not flagged: %s", s.Text)
			}
			if want := "terraform -chdir=envs/prod state show " + s.Address; s.Command != want {
				t.Errorf("command = %q, want %q", s.Command, want)
			}
		}
		if strings.Contains(s.Text, "<DB_PARAMETER_GROUP>") && strings.HasPrefix(s.Text, "Read") {
			t.Errorf("a parameter group in another module was offered: %s", s.Address)
		}
	}
	if !reflect.DeepEqual(got, []string{"aws_db_subnet_group.a", "aws_db_subnet_group.b"}) {
		t.Errorf("subnet group steps = %v", got)
	}
	if len(steps) == 0 || steps[0].Command == "" || steps[0].Address != "aws_db_instance.main" {
		t.Error("the Terraform tracking check no longer comes first")
	}
}

func TestMatchCommandReturnsTheValuesItNames(t *testing.T) {
	cmd := "aws s3api get-bucket-versioning --region eu-west-1 --bucket <BUCKET_NAME>"
	m, ok := MatchCommand(cmd)
	if !ok || !reflect.DeepEqual(m.Regions, []string{"eu-west-1"}) || m.Addresses != nil {
		t.Errorf("MatchCommand(%s) = %+v, %v", cmd, m, ok)
	}
	m, ok = MatchCommand("aws s3api get-bucket-versioning --region <REGION> --bucket <BUCKET_NAME>")
	if !ok || m.Regions != nil {
		t.Errorf("a placeholder is not a value: %+v, %v", m, ok)
	}
	m, ok = MatchCommand("gcloud secrets versions list <SECRET_ID> --project 'my project'")
	if !ok || !reflect.DeepEqual(m.Accounts, []string{"my project"}) {
		t.Errorf("quoted account: %+v, %v", m, ok)
	}
	m, ok = MatchCommand("terraform -chdir='it'\\''s' plan -detailed-exitcode")
	if !ok || !reflect.DeepEqual(m.Roots, []string{"it's"}) {
		t.Errorf("quoted root: %+v, %v", m, ok)
	}
}

func TestFillNeverLeavesAValueThatReadsAsAFlag(t *testing.T) {
	r := res("aws_s3_bucket.a", "aws_s3_bucket", "--profile=x", "-y")
	r.Root = "-r"
	got := fill(awsS3Versioning, r)
	if !strings.Contains(got, "--region <REGION> ") {
		t.Errorf("region: %s", got)
	}
	if tf := fill(tfPlanExitcode, r); tf != "terraform -chdir='-r' plan -detailed-exitcode" {
		t.Errorf("root: %s", tf)
	}
	if _, ok := MatchCommand(fill(tfPlanExitcode, r)); !ok {
		t.Error("the command fill wrote does not match its template")
	}
}

func TestQuotedHolesAreNeverEmpty(t *testing.T) {
	if !regexp.MustCompile("^" + quotedRE + "$").MatchString(`'a'\''b'`) {
		t.Error("a quoted value with an escaped quote is rejected")
	}
	for _, v := range []string{`''`, ``} {
		if regexp.MustCompile("^" + quotedRE + "$").MatchString(v) {
			t.Errorf("%q matches the quoted form", v)
		}
	}
	if m, ok := MatchCommand(`terraform -chdir=''\'''  plan -detailed-exitcode`); ok {
		t.Errorf("odd spacing matched: %+v", m)
	}
}

// A placeholder that commands of two clouds share must not explain itself in
// the words of one of them.
func TestSharedPlaceholderMeaningsNameNoCloud(t *testing.T) {
	clouds := map[string]string{"aws ": "AWS", "az ": "Azure", "gcloud ": "Google"}
	used := map[string]map[string]bool{}
	for _, tpl := range CommandTemplates {
		for prefix, name := range clouds {
			if !strings.HasPrefix(tpl, prefix) {
				continue
			}
			for _, p := range PlaceholdersIn(tpl) {
				if used[p] == nil {
					used[p] = map[string]bool{}
				}
				used[p][name] = true
			}
		}
	}
	words := regexp.MustCompile(`AWS|Azure|GKE|Route 53|ARN|Google`)
	for p, by := range used {
		if len(by) > 1 && words.MatchString(Placeholders[p]) && !strings.Contains(Placeholders[p], "on AWS") {
			t.Errorf("%s is used by %d clouds but its meaning names one: %q", p, len(by), Placeholders[p])
		}
	}
}

func TestECSAutoscalingTargetIsOfferedBesideTheService(t *testing.T) {
	var found bool
	for _, rb := range Plan(awsEnv()) {
		if rb.ID != ServiceScale {
			continue
		}
		for _, s := range rb.Steps {
			if s.Address == "aws_appautoscaling_target.api" && strings.Contains(s.Command, "register-scalable-target") {
				found = true
			}
		}
	}
	if !found {
		t.Error("no step changes the bounds of the autoscaling target the code declares beside the ECS service")
	}
}

func TestFailoverLeavesOutSettingsOfAResource(t *testing.T) {
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{
		res("aws_s3_bucket.assets", "aws_s3_bucket", "eu-west-2", "111122223333"),
		res("aws_s3_bucket.assets_dr", "aws_s3_bucket", "eu-west-1", "111122223333"),
		res("aws_s3_bucket_versioning.assets", "aws_s3_bucket_versioning", "eu-west-2", "111122223333"),
		res("aws_s3_bucket_versioning.assets_dr", "aws_s3_bucket_versioning", "eu-west-1", "111122223333"),
	}}
	for _, rb := range Plan(env) {
		if rb.ID != RegionFailover {
			continue
		}
		want := []string{"aws_s3_bucket.assets", "aws_s3_bucket.assets_dr"}
		if !reflect.DeepEqual(rb.Resources, want) {
			t.Errorf("failover resources = %v, want %v", rb.Resources, want)
		}
		return
	}
	t.Error("no failover runbook")
}

func TestSameAddressInTwoRootsGetsStepsInEach(t *testing.T) {
	us := res("module.db.aws_db_instance.main", "aws_db_instance", "us-east-1", "111122223333")
	us.Root = "envs/prod/us"
	eu := us
	eu.Root, eu.Region = "envs/prod/eu", "eu-west-1"
	other := res("aws_db_instance.solo", "aws_db_instance", "eu-west-1", "111122223333")
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod/eu", "envs/prod/us"}, Resources: []estate.Resource{eu, us, other}}

	rb := planDBRestore(t, env)
	if want := []string{"aws_db_instance.solo", "module.db.aws_db_instance.main"}; !reflect.DeepEqual(rb.Resources, want) {
		t.Errorf("resources = %v, want %v (an address is listed once)", rb.Resources, want)
	}
	count := map[string]int{}
	var notes []string
	for _, s := range rb.Steps {
		for _, root := range []string{"envs/prod/us", "envs/prod/eu"} {
			if strings.Contains(s.Command, "-chdir="+root+" ") {
				count[root]++
			}
		}
		if strings.Contains(s.Text, "more than one root module") {
			notes = append(notes, s.Text)
		}
	}
	if count["envs/prod/us"] == 0 || count["envs/prod/us"] != count["envs/prod/eu"] {
		t.Errorf("commands per root = %v, want the same non-zero number in each", count)
	}
	if len(notes) != 2 || !strings.Contains(notes[0], "envs/prod/eu") || !strings.Contains(notes[1], "envs/prod/us") {
		t.Errorf("each copy should say its root, got %q", notes)
	}
	if !reflect.DeepEqual(rb, planDBRestore(t, env)) {
		t.Error("plan is not deterministic")
	}
}

func planDBRestore(t *testing.T, env estate.Environment) Runbook {
	const id = DBRestore
	t.Helper()
	for _, rb := range Plan(env) {
		if rb.ID == id {
			return rb
		}
	}
	t.Fatalf("no %s runbook in %v", id, ids(Plan(env)))
	return Runbook{}
}

func TestStateCommandsNameOneInstanceOfACountOrForEachDatabase(t *testing.T) {
	many := res("aws_db_instance.main", "aws_db_instance", "eu-west-1", "111122223333")
	many.Instance = "aws_db_instance.main" + estate.InstanceKey
	one := res("aws_db_instance.solo", "aws_db_instance", "eu-west-1", "111122223333")
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{many, one}}

	var stateCmds = map[string][]string{}
	for _, s := range planDBRestore(t, env).Steps {
		for _, verb := range []string{"state rm", "import", "state show"} {
			if strings.Contains(s.Command, " "+verb+" ") {
				stateCmds[s.Address] = append(stateCmds[s.Address], s.Command)
			}
		}
	}
	for _, c := range stateCmds["aws_db_instance.main"] {
		if !strings.Contains(c, `'aws_db_instance.main[<INSTANCE_KEY>]'`) {
			t.Errorf("an indexed resource's state command must name an instance: %s", c)
		}
		m, ok := MatchCommand(c)
		if !ok || !reflect.DeepEqual(m.Addresses, []string{"aws_db_instance.main"}) {
			t.Errorf("MatchCommand(%q) = %+v, %v: verify must read the indexed form as the plain address", c, m, ok)
		}
	}
	for _, c := range stateCmds["aws_db_instance.solo"] {
		if strings.Contains(c, "INSTANCE_KEY") {
			t.Errorf("a plain resource has no instance key: %s", c)
		}
	}
	var notes int
	for _, s := range planDBRestore(t, env).Steps {
		if s.Command == "" && strings.Contains(s.Text, "count or for_each") {
			notes++
			if s.Address != "aws_db_instance.main" {
				t.Errorf("the warning is for the indexed resource, not %s", s.Address)
			}
		}
	}
	if notes != 1 {
		t.Errorf("want one count/for_each warning, got %d", notes)
	}
}

func TestUncoveredTypesAreDisjointFromCoveredOnes(t *testing.T) {
	for id, types := range CoveredTypes() {
		for _, typ := range types {
			if uncoveredStateful[typ] {
				t.Errorf("%s has recipes for %s, which is also listed as uncovered", id, typ)
			}
		}
	}
}

func TestUncoveredInGroupsByTypeAndIgnoresCoveredAndStatelessTypes(t *testing.T) {
	env := estate.Environment{Resources: []estate.Resource{
		res("azurerm_mariadb_server.b", "azurerm_mariadb_server", "", ""),
		res("azurerm_mariadb_server.a", "azurerm_mariadb_server", "", ""),
		res("aws_db_instance.main", "aws_db_instance", "", ""),
		res("aws_vpc.main", "aws_vpc", "", ""),
		res("azurerm_mysql_server.c", "azurerm_mysql_server", "", ""),
		res("aws_dynamodb_table.covered", "aws_dynamodb_table", "", ""),
	}}
	want := []Uncovered{
		{Type: "azurerm_mariadb_server", Addresses: []string{"azurerm_mariadb_server.a", "azurerm_mariadb_server.b"}},
		{Type: "azurerm_mysql_server", Addresses: []string{"azurerm_mysql_server.c"}},
	}
	if got := UncoveredIn(env); !reflect.DeepEqual(got, want) {
		t.Errorf("UncoveredIn = %+v, want %+v", got, want)
	}
}
