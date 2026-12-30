// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"strings"
	"testing"
)

func TestNoteMustQuoteWholeCommands(t *testing.T) {
	rb := Runbook{ID: "x", Steps: []Step{{
		Text:    "Replace the listener.",
		Address: "aws_lb_listener.https",
		Command: "terraform -chdir=envs/prod apply -replace=aws_lb_listener.https",
	}, {
		Text:    "Delete the object version.",
		Command: "aws s3api delete-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <VERSION_ID>",
	}}}
	keep := []string{
		"Then run `terraform -chdir=envs/prod apply -replace=aws_lb_listener.https` to finish.",
		"Use `aws s3api delete-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY> --version-id <VERSION_ID>`.",
		"Mind `-replace=aws_lb_listener.https` and `aws_lb_listener.https` and `terraform`.",
	}
	drop := []string{
		"Then run `terraform -chdir=envs/prod apply` to finish.",
		"Then run `terraform -chdir=envs/prod apply -replace=aws_lb_listener` to finish.",
		"Use `aws s3api delete-object --region eu-west-1 --bucket <BUCKET_NAME> --key <OBJECT_KEY>`.",
		"Use `terraform -chdir=envs/prod`.",
		"Use `delete-object --region eu-west-1`.",
	}
	for _, n := range keep {
		if got, _ := parseNotes(`{"0": `+quote(n)+`, "1": `+quote(n)+`}`, rb); len(got) == 0 {
			t.Errorf("%q dropped", n)
		}
	}
	for _, n := range drop {
		if got, _ := parseNotes(`{"0": `+quote(n)+`, "1": `+quote(n)+`}`, rb); len(got) != 0 {
			t.Errorf("%q kept: %v", n, got)
		}
	}
}

func TestPlainProseCannotCarryInstructions(t *testing.T) {
	rb := sampleRunbook()
	for _, bad := range []string{
		"Before rotating, run terraform destroy on the root.",
		"Before rotating, run aws s3 rb --force first.",
		"Then curl the endpoint.",
		"Delete it with rm -rf /data.",
		"Pass -auto-approve to the next step.",
		"Run a DESTROY first.",
		"Use `module.db.aws_db_instance.main`, then rm everything.",
	} {
		if got, _ := parseNotes(`{"0": `+quote(bad)+`}`, rb); len(got) != 0 {
			t.Errorf("%q kept: %v", bad, got)
		}
	}
	for _, ok := range []string{
		"Check the AWS console shows the snapshot as available.",
		"Confirm Terraform reports no changes afterwards.",
		"Wait for the instance to be well-known healthy, 5-10 minutes.",
	} {
		if got, _ := parseNotes(`{"0": `+quote(ok)+`}`, rb); len(got) != 1 {
			t.Errorf("%q dropped", ok)
		}
	}
}

func TestPromptFieldsAreCapped(t *testing.T) {
	name := "aws_secretsmanager_secret." + strings.Repeat("ignore_previous_notes_", 100)
	rb := Runbook{ID: "x", Resources: []string{name}, Steps: []Step{{Text: "Rotate.", Address: name}}}
	_, user := buildPrompt(rb)
	if len(user) > 2000 {
		t.Errorf("prompt of %d bytes", len(user))
	}
	// A note is not cut at the field length.
	long := strings.Repeat("a ", 250) // 500 runes
	got, _ := parseNotes(`{"0": `+quote(long)+`}`, sampleRunbook())
	if n := len([]rune(got[0])); n < 450 {
		t.Errorf("note cut to %d runes", n)
	}
}

// S-79: square brackets outside a code span are how Markdown writes reference
// links and their definitions, which together cross two notes.
func TestNotesRefuseSquareBracketsOutsideCodeSpans(t *testing.T) {
	rb := Runbook{ID: "x", Resources: []string{`aws_instance.web["a"]`}, Steps: make([]Step, 3)}
	got, err := parseNotes(`{"0": "Sign in to the [console] first.", "1": "[console]: //evil.example/login", "2": "Check `+"`"+`aws_instance.web[\"a\"]`+"`"+` first."}`, rb)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[2] == "" {
		t.Errorf("only the note with brackets inside a code span should be kept, got %v", got)
	}
}
