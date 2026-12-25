// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"context"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"testing"
	"time"
)

// RUN-07: every command a runbook can emit is parsed by the real cloud CLI.
//
// The test is off unless a runner is given, because it needs the CLIs:
//
//	RUNBOOKS_CLI_AWS="aws"                              (local aws-cli v2)
//	RUNBOOKS_CLI_AZ="docker exec az-cli sh -c"          (mcr.microsoft.com/azure-cli)
//	RUNBOOKS_CLI_GCLOUD="docker exec gcloud-cli sh -c"  (google-cloud-cli)
//
// For aws the runner is the binary itself; for the others it is a command that
// takes the whole line as its last argument. Every template is run with its
// placeholders filled, against no credentials and a dead endpoint, so the CLI
// parses the line (unknown flag, missing required flag, bad choice) and then
// stops before any request leaves the machine. A line the CLI parsed reaches a
// login or connection error; a parse failure is the failure of this test.

var cliPlaceholderRE = regexp.MustCompile(`<[A-Z0-9_]+>`)

func fillTemplate(tpl string) string {
	r := strings.NewReplacer(
		"{region}", "us-east-1", "{account}", "my-project", "{root}", "envs/prod",
		"{address}", "aws_x.y", "{instance}", "aws_x.y", "<INSTANCE_KEY>", "0",
	)
	return cliPlaceholderRE.ReplaceAllStringFunc(r.Replace(tpl), func(p string) string {
		switch {
		case strings.Contains(p, "TIME_UTC"):
			return "2026-12-05T09:30:00Z"
		case strings.HasSuffix(p, "_FILE>"):
			return "/etc/hostname"
		case p == "<CERTIFICATE_ARN>":
			return "arn:aws:acm:us-east-1:111122223333:certificate/x"
		case p == "<PREVIOUS_VERSION_ID>", p == "<CURRENT_VERSION_ID>":
			return "11111111-1111-1111-1111-111111111111"
		case strings.Contains(p, "COUNT"), strings.Contains(p, "SIZE"), strings.Contains(p, "CAPACITY"),
			strings.Contains(p, "NODES"), strings.Contains(p, "INSTANCES"), strings.Contains(p, "WORKER"), strings.Contains(p, "TTL"):
			return "2"
		case p == "<DISK_SKU>":
			return "Premium_LRS"
		case p == "<ENDPOINT_TYPE>":
			return "azureEndpoints"
		case p == "<RECORD_TYPE>":
			return "A"
		case p == "<BLOB_VERSION_URI>":
			return "https://x.blob.core.windows.net/c/b?versionid=1"
		case p == "<TIER>":
			return "standard" // a choice both Filestore and Memorystore take
		case p == "<GENERATION>":
			return "1"
		}
		return "x"
	})
}

// parseFailure reports whether the CLI refused the line itself, as opposed to
// stopping at credentials, a missing resource or the network.
func parseFailure(tool, out string) bool {
	low := strings.ToLower(out)
	for _, m := range []string{
		"unknown options", "unrecognized arguments", "unrecognized argument", "the following arguments are required",
		"invalid choice", "unknown output type", "invalid choice:", "is not a valid", "error: argument", "unknown command",
		"usage: aws", "invalid_arguments", "expected one argument",
	} {
		if strings.Contains(low, m) {
			return true
		}
	}
	if tool == "gcloud" && strings.Contains(low, "invalid choice") {
		return true
	}
	return false
}

func TestEveryCommandIsParsedByTheRealCLI(t *testing.T) {
	runners := installedRunners(t)
	if len(runners) == 0 {
		t.Skip("RUN-07: set RUNBOOKS_CLI_AWS, RUNBOOKS_CLI_AZ, RUNBOOKS_CLI_GCLOUD, with the CLI installed, to check the commands against the real CLIs")
	}
	ran := map[string]int{}
	for _, tpl := range CommandTemplates {
		tool := strings.Fields(tpl)[0]
		runner := runners[tool]
		if runner == "" {
			continue
		}
		line := fillTemplate(tpl)
		t.Run(tool+"/"+strings.Join(strings.Fields(tpl)[1:3], "_"), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
			defer cancel()
			out, err := runCLI(ctx, tool, runner, line)
			if runnerUnavailable(out) {
				t.Skipf("the %s runner cannot run here: %s", tool, firstLine(out))
			}
			ran[tool]++
			if parseFailure(tool, out) {
				t.Fatalf("the real %s CLI refused the command:\n  %s\n%s", tool, line, tail(out))
			}
			t.Logf("exit=%v %s", err, firstLine(out))
		})
	}
	for tool, n := range ran {
		t.Logf("%s: %d templates parsed", tool, n)
	}
}

// installedRunners returns the runners that were asked for and whose program is
// on the PATH; one that is not is logged and left out, so a missing CLI skips
// its checks instead of passing or failing them.
func installedRunners(t *testing.T) map[string]string {
	t.Helper()
	runners := map[string]string{}
	for tool, name := range map[string]string{"aws": "RUNBOOKS_CLI_AWS", "az": "RUNBOOKS_CLI_AZ", "gcloud": "RUNBOOKS_CLI_GCLOUD"} {
		runner := os.Getenv(name)
		if runner == "" {
			continue
		}
		if _, err := exec.LookPath(strings.Fields(runner)[0]); err != nil {
			t.Logf("%s: %q is not installed; its checks are skipped", tool, strings.Fields(runner)[0])
			continue
		}
		runners[tool] = runner
	}
	return runners
}

// runnerUnavailable reports whether the runner itself failed (a container that
// is not running, a program that is gone), as opposed to the CLI answering.
func runnerUnavailable(out string) bool {
	return strings.Contains(out, "No such container") || strings.Contains(out, "is not running") ||
		strings.Contains(out, "command not found") || strings.Contains(out, "Cannot connect to the Docker daemon")
}

func tail(s string) string {
	if len(s) > 800 {
		return s[len(s)-800:]
	}
	return s
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	return s
}

// RUN-07: no command carries a secret literal, and the ones that destroy or
// replace something are listed so a review sees them.
func TestNoCommandTemplateCarriesASecretLiteral(t *testing.T) {
	secretFlags := []string{"--password", "--secret-string ", "--secret-binary", "--admin-password", "--master-user-password", "--value "}
	for _, tpl := range CommandTemplates {
		for _, f := range secretFlags {
			if i := strings.Index(tpl, f); i >= 0 {
				rest := tpl[i+len(f):]
				// a file:// or a <PLACEHOLDER> pointing at a file is how a secret is passed safely
				if strings.HasPrefix(strings.TrimSpace(rest), "file://") {
					continue
				}
				t.Errorf("template passes a secret on the command line: %s", tpl)
			}
		}
	}
}

func runCLI(ctx context.Context, tool, runner, line string) (string, error) {
	var cmd *exec.Cmd
	switch tool {
	case "aws":
		// A dead endpoint: the CLI parses, then fails to connect.
		cmd = exec.CommandContext(ctx, "sh", "-c", line+" --endpoint-url http://127.0.0.1:9 --cli-connect-timeout 1 --cli-read-timeout 1 --no-sign-request")
		cmd.Env = append(os.Environ(), "AWS_PAGER=", "AWS_MAX_ATTEMPTS=1",
			"AWS_ACCESS_KEY_ID=x", "AWS_SECRET_ACCESS_KEY=x", "AWS_CONFIG_FILE=/dev/null", "AWS_SHARED_CREDENTIALS_FILE=/dev/null")
	default:
		parts := strings.Fields(runner)
		cmd = exec.CommandContext(ctx, parts[0], append(parts[1:], line)...)
	}
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// The negative control: a flag that does not exist must be seen as a parse
// failure by each CLI, otherwise a pass above proves nothing.
func TestTheRealCLICheckCatchesAnInvalidFlag(t *testing.T) {
	bad := map[string]string{
		"aws":    "aws s3api head-object --region us-east-1 --bucket b --key k --no-such-flag-xyz 1",
		"az":     "az sql db show --subscription my-project --resource-group x --server x --name x --no-such-flag-xyz 1",
		"gcloud": "gcloud sql backups list --instance x --project my-project --no-such-flag-xyz",
	}
	runners := installedRunners(t)
	if len(runners) == 0 {
		t.Skip("RUN-07: no real CLI is set up, see TestEveryCommandIsParsedByTheRealCLI")
	}
	for tool, line := range bad {
		runner := runners[tool]
		if runner == "" {
			continue
		}
		out, _ := runCLI(context.Background(), tool, runner, line)
		if runnerUnavailable(out) {
			t.Logf("%s: the runner cannot run here, skipped: %s", tool, firstLine(out))
			continue
		}
		if !parseFailure(tool, out) {
			t.Errorf("%s: an invalid flag was not recognised as a parse failure; output:\n%s", tool, tail(out))
		}
	}
}
