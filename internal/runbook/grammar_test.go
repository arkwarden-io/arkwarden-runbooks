// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"context"
	"encoding/json"
	"flag"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// testdata/cli-grammar.json holds, for every aws, az, gcloud and bq command of
// the templates, the flags the real program accepts for it, so a test with no
// CLI installed still refuses an invented subcommand or flag.
// scripts/cli-grammar.sh rewrites it from the real programs.

const grammarFile = "testdata/cli-grammar.json"

var updateGrammar = flag.Bool("update-grammar", false, "rewrite "+grammarFile+" from the real CLIs")

var grammarTools = []string{"aws", "az", "gcloud", "bq"}

var (
	quotedValue = regexp.MustCompile(`'[^']*'|"[^"]*"`)
	// Where each program's help lists a flag: az in its argument table, gcloud
	// at the head of a definition and in its list of wide flags, bq with an
	// optional short form before it. aws is asked for completions instead.
	helpFlags = map[string]*regexp.Regexp{
		"az":     regexp.MustCompile(`(?m)^ {4}(--[a-z][a-z0-9-]*(?: (?:--?[a-zA-Z0-9-]+))*)[^:\n]*:`),
		"gcloud": regexp.MustCompile(`(?m)^ {5,}(--(?:\[no-\])?[a-z][a-z0-9-]*)(?:[=\[,;]|$)`),
		"bq":     regexp.MustCompile(`(?m)^\s*(?:-\w,)?(--(?:\[no\])?[a-z][a-z0-9_]*)`),
	}
	longFlag = regexp.MustCompile(`--(?:\[no-?\])?[a-z][a-z0-9_-]*`)
)

// invocation is the subcommand and the flags a template uses.
func invocation(tpl string) (command string, flags []string) {
	for _, w := range strings.Fields(quotedValue.ReplaceAllString(tpl, "x")) {
		if strings.HasPrefix(w, "-") {
			name, _, _ := strings.Cut(w, "=")
			flags = append(flags, name)
		}
	}
	return strings.Join(commandPath(tpl), " "), flags
}

func unknownTo(grammar map[string][]string, tpl string) []string {
	command, flags := invocation(tpl)
	known, ok := grammar[command]
	if !ok {
		return []string{"subcommand " + command}
	}
	var out []string
	for _, f := range flags {
		if !slices.Contains(known, f) {
			out = append(out, command+" "+f)
		}
	}
	return out
}

func TestEveryCommandFitsTheGrammarOfItsCLI(t *testing.T) {
	if *updateGrammar {
		writeGrammar(t)
	}
	data, err := os.ReadFile(grammarFile)
	if err != nil {
		t.Fatal(err)
	}
	var grammar map[string][]string
	if err := json.Unmarshal(data, &grammar); err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, tpl := range CommandTemplates {
		if !slices.Contains(grammarTools, strings.Fields(tpl)[0]) {
			continue
		}
		command, _ := invocation(tpl)
		used[command] = true
		for _, u := range unknownTo(grammar, tpl) {
			t.Errorf("not in %s (run scripts/cli-grammar.sh): %s", grammarFile, u)
		}
	}
	for command := range grammar {
		if !used[command] {
			t.Errorf("%s lists %q, which no command uses (run scripts/cli-grammar.sh)", grammarFile, command)
		}
	}
	// The check has to be able to fail.
	for _, bad := range []string{"aws rds describe-db-instances --no-such-flag", "az sql db frobnicate --name x", "gcloud sql backups list --instanse x"} {
		if len(unknownTo(grammar, bad)) == 0 {
			t.Errorf("accepted %q", bad)
		}
	}
}

func writeGrammar(t *testing.T) {
	t.Helper()
	runners := installedRunners(t)
	for _, tool := range []string{"aws", "az", "gcloud"} {
		if runners[tool] == "" {
			t.Fatalf("-update-grammar needs all three CLIs; no runner for %s", tool)
		}
	}
	runners["bq"] = runners["gcloud"]
	grammar := map[string][]string{}
	for _, tpl := range CommandTemplates {
		command, _ := invocation(tpl)
		tool := strings.Fields(command)[0]
		if !slices.Contains(grammarTools, tool) || grammar[command] != nil {
			continue
		}
		flags := helpOf(t, tool, runners[tool], command)
		if len(flags) == 0 {
			t.Fatalf("%q: the CLI lists no flags, so it does not know the command", command)
		}
		grammar[command] = flags
	}
	data, err := json.MarshalIndent(grammar, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(grammarFile, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// helpOf returns the flags the program accepts for command, sorted.
func helpOf(t *testing.T, tool, runner, command string) []string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var line string
	switch tool {
	case "aws":
		line = `COMP_LINE="` + command + ` --" COMP_POINT=` + strconv.Itoa(len(command)+3) + ` aws_completer`
	case "az":
		line = command + " -h"
	case "gcloud":
		line = command + " --help"
	case "bq":
		line = "bq help " + strings.TrimPrefix(command, "bq ") + "; bq --help"
	}
	var out string
	var err error
	if tool == "aws" {
		var b []byte
		b, err = exec.CommandContext(ctx, "sh", "-c", line).CombinedOutput()
		out = string(b)
	} else {
		out, err = runCLI(ctx, tool, runner, line)
	}
	set := map[string]bool{}
	switch tool {
	case "aws":
		for _, f := range strings.Fields(out) {
			if strings.HasPrefix(f, "--") {
				set[f] = true
			}
		}
	default:
		if tool == "az" && !strings.Contains(out, "\nCommand\n") {
			t.Fatalf("%q is not a command of az: %v %s", command, err, tail(out))
		}
		for _, m := range helpFlags[tool].FindAllStringSubmatch(out, -1) {
			for _, f := range strings.Fields(m[1]) {
				set[f] = true
			}
		}
		if _, wide, ok := strings.Cut(out, "GCLOUD WIDE FLAGS"); ok && tool == "gcloud" {
			wide, _, _ = strings.Cut(wide, "Run $")
			for _, f := range longFlag.FindAllString(wide, -1) {
				set[f] = true
			}
		}
	}
	// --[no-]name and --[no]name are two flags.
	for f := range maps.Clone(set) {
		if _, name, ok := strings.Cut(f, "]"); ok {
			no := "--no-"
			if tool == "bq" {
				no = "--no"
			}
			delete(set, f)
			set["--"+name], set[no+name] = true, true
		}
	}
	return slices.Sorted(maps.Keys(set))
}
