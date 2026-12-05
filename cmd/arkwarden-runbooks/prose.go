// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package main

import (
	"context"
	"fmt"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/llm"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// envProxyURL names the managed proxy's base URL. The proxy token is
// ARKWARDEN_PROXY_TOKEN and the customer's model key is ANTHROPIC_API_KEY, both
// read by package llm.
const envProxyURL = "ARKWARDEN_PROXY_URL"

// proseBackend builds the model backend for --prose managed or key.
func (c *cli) proseBackend(kind string) (llm.Prose, error) {
	switch kind {
	case "managed":
		return llm.NewManaged(llm.Config{BaseURL: c.getenv(envProxyURL)})
	case "key":
		return llm.NewAnthropic(llm.Config{})
	}
	return nil, fmt.Errorf("unknown prose source %q", kind)
}

// proseAdapter lets an llm backend serve runbook.Render: package llm has its
// own Runbook type so that it does not import package runbook.
type proseAdapter struct{ backend llm.Prose }

func (a proseAdapter) Expand(ctx context.Context, rb runbook.Runbook) (map[int]string, error) {
	return a.backend.Expand(ctx, toLLM(rb))
}

var _ runbook.Prose = proseAdapter{}

func toLLM(rb runbook.Runbook) llm.Runbook {
	out := llm.Runbook{ID: rb.ID, Title: rb.Title, Resources: rb.Resources}
	for _, s := range rb.Steps {
		out.Steps = append(out.Steps, llm.Step{Text: s.Text, Address: s.Address, Command: s.Command})
	}
	return out
}
