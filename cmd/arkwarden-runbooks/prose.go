// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"fmt"
	"io"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// envProxyURL names the managed proxy's base URL. The proxy token is
// ARKWARDEN_PROXY_TOKEN and the customer's model key is ANTHROPIC_API_KEY, both
// read by package llm.
const envProxyURL = "ARKWARDEN_PROXY_URL"

// proseBackend builds the model backend for --prose managed or key. limits is
// the ceiling of the run on calls and tokens.
func (c *cli) proseBackend(kind string, limits proseLimits) (llm.Prose, error) {
	cfg := llm.Config{MaxCalls: limits.calls, MaxTokens: limits.tokens}
	switch kind {
	case "managed":
		cfg.BaseURL = c.getenv(envProxyURL)
		return llm.NewManaged(cfg)
	case "key":
		return llm.NewAnthropic(cfg)
	}
	return nil, fmt.Errorf("unknown prose source %q", kind)
}

// proseLimits is what one run may spend on prose.
type proseLimits struct{ calls, tokens int }

// proseAdapter lets an llm backend serve runbook.Render: package llm has its
// own Runbook type so that it does not import package runbook.
//
// The templates alone are a complete runbook, so a call that fails for a
// reason that is not about access (the model is overloaded, its reply was cut
// off or not usable, the run's ceiling or the managed budget is reached) costs
// that runbook its notes and no more: the adapter warns, keeps the notes
// already paid for, and goes on. A refused credential or plan, or a canceled
// run, stops the run.
type proseAdapter struct {
	backend llm.Prose
	warn    io.Writer
	stopped bool // no call can succeed any more
}

func (a *proseAdapter) Expand(ctx context.Context, rb runbook.Runbook) (map[int]string, error) {
	if a.stopped {
		return nil, nil
	}
	notes, err := a.backend.Expand(ctx, toLLM(rb))
	if err == nil {
		return notes, nil
	}
	if llm.IsFatal(err) {
		return nil, err
	}
	fmt.Fprintf(a.warn, "runbook %s: some notes are missing and the template steps stand alone: %v\n", rb.ID, err)
	if llm.IsExhausted(err) {
		a.stopped = true
		fmt.Fprintln(a.warn, "no further model calls are made in this run")
	}
	return notes, nil
}

var _ runbook.Prose = (*proseAdapter)(nil)

func toLLM(rb runbook.Runbook) llm.Runbook {
	out := llm.Runbook{ID: rb.ID, Title: rb.Title, Resources: rb.Resources}
	for _, s := range rb.Steps {
		out.Steps = append(out.Steps, llm.Step{Text: s.Text, Address: s.Address, Command: s.Command})
	}
	return out
}
