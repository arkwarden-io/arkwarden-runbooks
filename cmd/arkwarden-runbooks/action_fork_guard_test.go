// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const forkGuardStep = "Refuse events that can carry a fork's code"

// RUN-20: the first step of action.yml refuses every event that can carry a
// fork's code before any other step (the OIDC exchange, the install, generate,
// the pull request) runs, and lets the events that cannot, and a pull request
// from the same repository, through.
func TestRUN20ForkGuard(t *testing.T) {
	const repo = "acme/infra"
	type env struct{ event, prHead, runHead, issuePR string }
	for _, c := range []struct {
		name    string
		env     env
		refused bool
	}{
		{"push", env{event: "push"}, false},
		{"workflow_dispatch", env{event: "workflow_dispatch"}, false},
		{"schedule", env{event: "schedule"}, false},
		{"release", env{event: "release"}, false},
		{"merge_group", env{event: "merge_group"}, false},
		{"repository_dispatch", env{event: "repository_dispatch"}, false},

		{"pull_request from a fork", env{event: "pull_request", prHead: "mallory/infra"}, true},
		{"pull_request_target from a fork", env{event: "pull_request_target", prHead: "mallory/infra"}, true},
		{"pull_request_review from a fork", env{event: "pull_request_review", prHead: "mallory/infra"}, true},
		{"pull_request_review_comment from a fork", env{event: "pull_request_review_comment", prHead: "mallory/infra"}, true},
		{"pull_request, deleted fork (empty head repository)", env{event: "pull_request"}, true},
		{"pull_request, name that only starts like the repository", env{event: "pull_request", prHead: "acme/infra-evil"}, true},
		{"pull_request from the same repository", env{event: "pull_request", prHead: "acme/infra"}, false},
		{"pull_request, same repository in another case", env{event: "pull_request", prHead: "Acme/Infra"}, false},
		{"pull_request_target from the same repository", env{event: "pull_request_target", prHead: "acme/infra"}, false},

		{"workflow_run of a fork", env{event: "workflow_run", runHead: "mallory/infra"}, true},
		{"workflow_run, empty head repository", env{event: "workflow_run"}, true},
		{"workflow_run of the same repository", env{event: "workflow_run", runHead: "acme/infra"}, false},

		{"issue_comment on a pull request", env{event: "issue_comment", issuePR: "https://api.github.com/repos/acme/infra/pulls/7"}, true},
		{"issue_comment on an issue", env{event: "issue_comment"}, false},

		{"an unknown event", env{event: "discussion"}, true},
		{"no event at all", env{}, true},
		{"event name that only starts like a pull request event", env{event: "pull_request_x", prHead: "acme/infra"}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			script := filepath.Join(dir, "step.sh")
			if err := os.WriteFile(script, []byte(stepShell(t, forkGuardStep)), 0o600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "bash", script)
			cmd.Env = []string{
				"PATH=" + os.Getenv("PATH"), "REPOSITORY=" + repo, "EVENT_NAME=" + c.env.event,
				"PR_HEAD_REPO=" + c.env.prHead, "RUN_HEAD_REPO=" + c.env.runHead, "ISSUE_PR_URL=" + c.env.issuePR,
			}
			out, err := cmd.CombinedOutput()
			if c.refused != (err != nil) {
				t.Fatalf("refused=%v, want %v:\n%s", err != nil, c.refused, out)
			}
			if c.refused {
				if !strings.Contains(string(out), "::error::") || !strings.Contains(string(out), "push, workflow_dispatch") {
					t.Errorf("the message does not say which events are supported:\n%s", out)
				}
				if c.env.event != "" && c.env.event != "pull_request" && c.env.event != "workflow_run" && c.env.event != "issue_comment" && !strings.Contains(string(out), c.env.event) {
					t.Errorf("the message does not name the event %q:\n%s", c.env.event, out)
				}
			}
		})
	}
}

// The guard has to come first, or an earlier step could already have run, and
// no value may reach its script through an inline expression.
func TestRUN20ForkGuardIsTheFirstStepAndTakesValuesFromEnv(t *testing.T) {
	b, err := os.ReadFile("../../action.yml")
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	i := strings.Index(s, "  steps:\n")
	if i < 0 || !strings.HasPrefix(s[i+len("  steps:\n"):], "    - name: "+forkGuardStep+"\n") {
		t.Fatal("the fork guard is not the first step of action.yml")
	}
	if strings.Contains(stepShell(t, forkGuardStep), "${{") {
		t.Error("the fork guard's script has an inline ${{ }} expression; pass it through env")
	}
}
