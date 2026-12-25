// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

func planned(env estate.Environment, id string) (Runbook, bool) {
	for _, rb := range Plan(env) {
		if rb.ID == id {
			return rb, true
		}
	}
	return Runbook{}, false
}

func commands(rb Runbook) string {
	var b strings.Builder
	for _, s := range rb.Steps {
		b.WriteString(s.Command + "\n")
	}
	return b.String()
}

func TestStateRecoveryFollowsTheBackendOfEachRoot(t *testing.T) {
	for backend, want := range map[string]string{
		"s3":      "aws s3api list-object-versions",
		"azurerm": "az storage blob list",
		"gcs":     "gcloud storage ls --all-versions",
		"cloud":   "state pull",
		"remote":  "state pull",
		"pg":      "state pull",
		"":        "terraform.tfstate.backup",
	} {
		r := res("aws_vpc.main", "aws_vpc", "eu-west-1", "1")
		env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{r}}
		if backend != "" {
			env.Backends = map[string]string{"envs/prod": backend}
		}
		rb, ok := planned(env, StateRecover)
		if !ok {
			t.Fatalf("%q: no state recovery", backend)
		}
		got := commands(rb)
		if !strings.Contains(got, want) {
			t.Errorf("%q: want %q in\n%s", backend, want, got)
		}
		if !strings.Contains(got, "terraform -chdir=envs/prod plan -detailed-exitcode") {
			t.Errorf("%q: does not end with a plan that shows no change", backend)
		}
		for other, mark := range map[string]string{"s3": "aws s3api", "azurerm": "az storage", "gcs": "gcloud storage"} {
			if other != backend && strings.Contains(got, mark) {
				t.Errorf("%q: has commands of the %s backend", backend, other)
			}
		}
	}
}

// No resource is removed before its backup step.
func TestBackupComesBeforeTheChange(t *testing.T) {
	changes := []string{" apply "}
	for cloudName, env := range fixtures() {
		for _, id := range []string{Decommission} {
			rb, ok := planned(env, id)
			if !ok {
				t.Fatalf("%s: no %s", cloudName, id)
			}
			backedUp := map[string]bool{}
			for _, s := range rb.Steps {
				if strings.HasPrefix(s.Text, "Back up") {
					backedUp[s.Address] = true
				}
				for _, c := range changes {
					if strings.Contains(s.Command, c) && !backedUp[s.Address] {
						t.Errorf("%s/%s: %q runs before a backup", cloudName, id, s.Command)
					}
				}
			}
		}
	}
}

func TestDecommissionNamesWhatRefersToTheResource(t *testing.T) {
	env := estate.Environment{
		Name: "prod", Roots: []string{"envs/prod"},
		Resources: []estate.Resource{
			res("aws_dynamodb_table.orders", "aws_dynamodb_table", "eu-west-1", "1"),
			res("aws_lambda_function.api", "aws_lambda_function", "eu-west-1", "1"),
		},
		Edges: []estate.Edge{{From: "aws_lambda_function.api", To: "aws_dynamodb_table.orders"}},
	}
	rb, ok := planned(env, Decommission)
	if !ok {
		t.Fatal("no decommission")
	}
	var refs, removed, destroy bool
	for _, s := range rb.Steps {
		if s.Address == "aws_dynamodb_table.orders" {
			refs = refs || strings.Contains(s.Text, "`aws_lambda_function.api`")
			removed = removed || strings.Contains(s.Text, "`removed`")
			destroy = destroy || strings.Contains(s.Text, "delete the resource block")
		}
	}
	if !refs || !removed || !destroy {
		t.Errorf("references %v, removed block %v, destroy %v", refs, removed, destroy)
	}
}

func TestDiagnoseOnlyReads(t *testing.T) {
	changing := []string{
		" create", " update ", " delete", " restart", " reboot", " reset", " apply", " set ", " start", " stop",
		"rollout undo", " put-", " remove", " import",
	}
	for cloudName, env := range fixtures() {
		rb, ok := planned(env, ServiceDiagnose)
		if !ok {
			t.Fatalf("%s: no diagnose", cloudName)
		}
		for _, s := range rb.Steps {
			if strings.HasPrefix(s.Command, "aws eks update-kubeconfig") || strings.Contains(s.Command, "get-credentials") {
				continue // writes the reader's kubeconfig only
			}
			for _, c := range changing {
				if strings.Contains(s.Command+" ", c) {
					t.Errorf("%s: a first check changes something: %q", cloudName, s.Command)
				}
			}
		}
	}
}

func TestRestartChecksAfterAndSaysTheWayBack(t *testing.T) {
	for cloudName, env := range fixtures() {
		rb, ok := planned(env, ServiceRestart)
		if !ok {
			t.Fatalf("%s: no restart", cloudName)
		}
		back := map[string]bool{}
		last := map[string]int{}
		for i, s := range rb.Steps {
			last[s.Address] = i
			back[s.Address] = back[s.Address] || strings.HasPrefix(s.Text, "Rollback")
		}
		for a := range last {
			if !back[a] {
				t.Errorf("%s: %s has no way back", cloudName, a)
			}
		}
	}
}

func TestFailoverIgnoresTheTypesOfTheFurtherProcedures(t *testing.T) {
	env := estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{
		res("aws_instance.a", "aws_instance", "eu-west-1", "1"),
		res("aws_instance.b", "aws_instance", "eu-west-2", "1"),
	}}
	if _, ok := planned(env, RegionFailover); ok {
		t.Error("two instances in two regions are not a failover pair")
	}
}

func TestRetiredServicesStayUncovered(t *testing.T) {
	for _, typ := range []string{"azurerm_mariadb_server", "azurerm_mysql_server", "azurerm_postgresql_server"} {
		if _, ok := dataRecipes[typ]; ok || !uncoveredStateful[typ] {
			t.Errorf("%s is retired: it must be listed as not covered", typ)
		}
	}
}

func TestStateIsCopiedBeforeItIsRestored(t *testing.T) {
	restores := []string{"s3api copy-object", "s3api delete-object", "blob copy start", "blob undelete", "storage cp gs://<STATE_BUCKET>", "storage restore", "state push", "put-item"}
	for cloudName, env := range fixtures() {
		rb, _ := planned(env, StateRecover)
		copied := false
		for _, s := range rb.Steps {
			if strings.HasPrefix(s.Text, "Back up") {
				copied = true
			}
			for _, c := range restores {
				if strings.Contains(s.Command, c) && !copied {
					t.Errorf("%s: %q runs before the state is copied", cloudName, s.Command)
				}
			}
		}
	}
}

// az webapp show returns no settings or connection strings, a detach takes a
// moment, and a changed state digest has its own way back.
func TestStepsThatAReaderCannotDoWithout(t *testing.T) {
	for typ, want := range map[string][]string{
		"azurerm_linux_web_app":        {azWebExport, azWebSettings, azWebConnections},
		"azurerm_windows_function_app": {azFuncExport, azFuncSettings, azFuncConnections},
		"aws_ebs_volume": {
			awsVolumeDetach, awsVolumeDetachWait, awsVolumeAttach,
			awsVolumeDetachNew, awsVolumeWait, awsVolumeReattach,
		},
		"aws_vpc": {awsStateDigestPut, awsStateRollback, awsStateDigestPut},
	} {
		r := res(typ+".main", typ, "eu-west-1", "1")
		env := estate.Environment{
			Name: "prod", Roots: []string{r.Root}, Resources: []estate.Resource{r},
			Backends: map[string]string{r.Root: "s3"},
		}
		var all strings.Builder
		for _, rb := range Plan(env) {
			all.WriteString(commands(rb))
		}
		rest := all.String()
		for _, tpl := range want {
			// The part before the first placeholder of the resource is enough.
			mark := Fill(tpl, r)
			i := strings.Index(rest, mark)
			if i < 0 {
				t.Errorf("%s: %q is missing or out of order", typ, mark)
				break
			}
			rest = rest[i+len(mark):]
		}
	}
}
