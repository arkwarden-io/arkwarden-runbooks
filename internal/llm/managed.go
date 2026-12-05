// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"context"
	"errors"
	"net/http"
)

// Managed is the Arkwarden managed proxy backend.
//
// Wire format (to be aligned with arkwarden-proxy; this package is the only
// place that knows it):
//
//	POST {BaseURL}/v1/prose
//	Authorization: Bearer $ARKWARDEN_PROXY_TOKEN
//	Content-Type: application/json
//
//	{"system": "<instructions>", "prompt": "<runbook as text>", "max_tokens": 2048}
//
//	200 {"text": "<the model's reply: a JSON object of step index to note>",
//	     "usage": {"input_tokens": 0, "output_tokens": 0}}
//
// Any other status is an error. The proxy picks the model, meters the call
// against the plan and never returns the upstream credential or request.
type Managed struct{ c *client }

// NewManaged returns the managed backend. The bearer token is cfg.Token or
// ARKWARDEN_PROXY_TOKEN; cfg.BaseURL is required.
func NewManaged(cfg Config) (*Managed, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("llm: the managed proxy base URL is not set")
	}
	c, err := newClient(cfg, EnvProxyToken, "")
	if err != nil {
		return nil, err
	}
	return &Managed{c: c}, nil
}

type proxyRequest struct {
	System    string `json:"system"`
	Prompt    string `json:"prompt"`
	MaxTokens int    `json:"max_tokens"`
}

type proxyResponse struct {
	Text string `json:"text"`
}

// Expand implements Prose.
func (m *Managed) Expand(ctx context.Context, rb Runbook) (map[int]string, error) {
	if len(rb.Steps) == 0 {
		return map[int]string{}, nil
	}
	system, prompt := buildPrompt(rb)
	var resp proxyResponse
	err := m.c.post(ctx, "/v1/prose", func(h http.Header) {
		h.Set("Authorization", "Bearer "+m.c.token)
	}, proxyRequest{System: system, Prompt: prompt, MaxTokens: maxOutputTokens}, &resp)
	if err != nil {
		return nil, err
	}
	return parseNotes(resp.Text, rb)
}
