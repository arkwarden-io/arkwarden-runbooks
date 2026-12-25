// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/facts"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/render"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// attachFacts reads the facts file, when the repository has one, and gives each
// environment what the team wrote about it.
func attachFacts(repo string, est *estate.Estate) (*facts.File, error) {
	f, err := facts.Load(repo)
	if err != nil {
		return nil, err
	}
	for i := range est.Environments {
		est.Environments[i].Facts = f.Environment(est.Environments[i].Name)
	}
	return f, nil
}

// statefulAddresses are the resources that should have recovery targets: what
// the restore runbooks are about, and the data stores with no runbook.
func statefulAddresses(env estate.Environment, procedures []runbook.Runbook) []string {
	var out []string
	for _, rb := range procedures {
		if rb.ID == runbook.DBRestore || rb.ID == runbook.StorageRestore || rb.ID == runbook.DataRestore {
			out = append(out, rb.Resources...)
		}
	}
	for _, u := range runbook.UncoveredIn(env) {
		out = append(out, u.Addresses...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// documentOrder is the order index.md links the documents in; one not named
// here follows, by path, and the runbooks come last.
var documentOrder = []string{
	"architecture.md", "catalogue.md", "delivery.md", "network.md", "access.md",
	"monitoring.md", "maintenance.md", "controls.md",
}

// indexDoc renders index.md for env. It links whatever docs holds for the
// environment, so it is rendered after every other document.
func indexDoc(env estate.Environment, docs map[string][]byte, rbs, procedures []runbook.Runbook) ([]byte, error) {
	in := render.IndexInput{Stateful: statefulAddresses(env, procedures)}
	for p, body := range docs {
		rel, ok := strings.CutPrefix(p, env.Name+"/")
		if !ok {
			continue
		}
		in.Documents = append(in.Documents, render.Document{Path: rel, Title: heading(body, env.Name, rel)})
	}
	rank := func(p string) int {
		if i := slices.Index(documentOrder, p); i >= 0 {
			return i
		}
		if strings.HasPrefix(p, "runbooks/") {
			return len(documentOrder) + 1
		}
		return len(documentOrder)
	}
	slices.SortFunc(in.Documents, func(a, b render.Document) int {
		if d := rank(a.Path) - rank(b.Path); d != 0 {
			return d
		}
		return strings.Compare(a.Path, b.Path)
	})
	for _, rb := range rbs {
		in.Procedures = append(in.Procedures, render.IndexProcedure{ID: rb.ID, Resources: rb.Resources})
	}
	var b bytes.Buffer
	if err := render.Index(&b, env, in); err != nil {
		return nil, fmt.Errorf("%s/index.md: %w", env.Name, err)
	}
	return b.Bytes(), nil
}

// heading is a document's first heading without the environment's name, which
// the index has in its own.
func heading(body []byte, env, fallback string) string {
	line, _, _ := strings.Cut(string(body), "\n")
	title, ok := strings.CutPrefix(line, "# ")
	if !ok {
		return md.Text(fallback)
	}
	return strings.TrimSuffix(title, ": "+md.Code(env))
}

// reviewNotes says which environments are due a review. It is the only thing
// that depends on today's date, so it is a message and never part of a
// document.
func reviewNotes(f *facts.File, today time.Time) []string {
	if f == nil {
		return nil
	}
	var out []string
	for _, name := range sortedKeys(f.Environments) {
		if due, overdue := f.Environments[name].Review.Due(today); overdue {
			out = append(out, fmt.Sprintf("note: environment %q: the review was due on %s; review the documents and set review.last in %s", name, due, facts.Name))
		}
	}
	return out
}
