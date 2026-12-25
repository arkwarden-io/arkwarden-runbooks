// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/input"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// init writes a first facts file: what was found, with the answers left empty.
// The file belongs to the team from then on, so it is never overwritten.
func (c *cli) init(args []string) error {
	var o genOptions
	fl := c.flagSet("init")
	fl.StringVar(&o.repo, "repo", ".", "the Terraform repository to read")
	fl.StringVar(&o.inventory, "inventory", "", "an inventory/v1 file from ArkWarden Import")
	fl.StringVar(&o.graph, "graph", "", "a graph/v1 file from ArkWarden Import")
	fl.Var(&o.exclude, "exclude", "a path or glob, relative to --repo, whose Terraform is not read; repeat for more")
	if err := parse(fl, args); err != nil {
		return err
	}
	est, err := input.Load(input.Options{Repo: o.repo, Inventory: o.inventory, Graph: o.graph, Exclude: o.exclude})
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(o.repo)
	if err != nil {
		return err
	}
	defer root.Close()
	// O_EXCL: an existing file, or a link of that name, is left as it is.
	f, err := root.OpenFile(facts.Name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists; it is yours, so init leaves it as it is", facts.Name)
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString(firstFacts(est))
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "wrote %s; fill in what you know, commit it and run generate\n", facts.Name)
	return nil
}

var plainKeyRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]*$`)

// yamlKey writes a name found in the code as a YAML key.
func yamlKey(s string) string {
	if plainKeyRE.MatchString(s) {
		return s
	}
	return strconv.Quote(s)
}

const factsHeader = `# Facts about this estate that no scan of the code can find.
# The team owns this file: arkwarden-runbooks reads it and never changes it.
# Leave an answer empty and the documents say "Not recorded".
# The values are copied into the documents, so never write a password, key or
# token here: say where it is kept.
#
# Dates are written 2026-12-01. review.every and maintenance intervals are
# written 90d, 2w, 6mo or 1y; rto, rpo and durations 15m, 4h or 1h30m.
# A test result is passed, failed or partial.
#
# escalation:
#   - { name: On-call engineer, contact: "https://example.com/oncall" }
# vendors:
#   - { name: Example Payments, support: "https://example.com/support", renews: 2027-06-30 }
# maintenance:
#   cert-expiry-check: 14d
# teams (other teams, as the inventory names them):
#   - { name: security, contact: "#security" }
`

func firstFacts(est *estate.Estate) string {
	var b strings.Builder
	b.WriteString(factsHeader + "\nenvironments:\n")
	for _, env := range est.Environments {
		if !validEnvName.MatchString(env.Name) {
			continue // generate refuses it
		}
		fmt.Fprintf(&b, "  # %d resource(s) in the code.\n  %s:\n", len(env.Resources), yamlKey(env.Name))
		b.WriteString("    purpose:\n    owner:\n    support_hours:\n    escalation: []\n    review: { last: , every: }\n")
		b.WriteString("    access:\n      request:\n      emergency: []\n    decisions:\n    vendors: []\n")
		b.WriteString("    # Addresses of the resources the service cannot do without.\n    critical: []\n")
		rbs := runbook.Plan(env)
		if stateful := statefulAddresses(env, rbs); len(stateful) > 0 {
			b.WriteString("    recovery:\n")
			for _, a := range stateful {
				fmt.Fprintf(&b, "      %s: { rto: , rpo: , last_test: , result: }\n", yamlKey(a))
			}
		}
		if len(rbs) > 0 {
			b.WriteString("    procedures:\n")
			for _, rb := range rbs {
				fmt.Fprintf(&b, "      %s: { last_test: , result: , expected_duration: }\n", rb.ID)
			}
		}
		b.WriteString("    maintenance: {}\n")
	}
	return b.String()
}
