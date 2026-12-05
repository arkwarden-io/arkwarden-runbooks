// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"context"
	"errors"
	"net/http"
)

// Errors the managed proxy's refusals map to. They carry no token and nothing
// from the response body.
var (
	// ErrManagedToken is the proxy's 401: the token is missing, invalid or
	// expired (a token the Cloud mints lives at most an hour).
	ErrManagedToken = errors.New("llm: the Arkwarden proxy token was refused (missing, invalid or expired); " +
		"set a fresh ARKWARDEN_PROXY_TOKEN, or use --prose none or --prose key to run without Arkwarden")
	// ErrManagedPlan is the proxy's 402 or 403: the plan, the budget or the
	// token's allowance does not cover the call.
	ErrManagedPlan = errors.New("llm: managed prose needs an Arkwarden Cloud plan of Team or above; " +
		"use --prose none or --prose key to run without Arkwarden")
)

// Managed is the Arkwarden managed proxy backend.
//
// The proxy speaks the Anthropic Messages API (arkwarden-proxy,
// src/routes.ts):
//
//	POST {BaseURL}/v1/messages
//	Authorization: Bearer $ARKWARDEN_PROXY_TOKEN   (a tmpx_ token the Cloud mints)
//
// The request is the one the key backend sends (see expandMessages), without a
// model: the proxy's handler resolves an absent model to the model it serves
// by default, meters the call against the token's plan and budget, and never
// returns the upstream credential. output_config is left out too, because the
// proxy does not translate it. Its refusals map as follows: 401 to
// ErrManagedToken, 402 and 403 to ErrManagedPlan; any other status is a
// *StatusError.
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

// Expand implements Prose.
func (m *Managed) Expand(ctx context.Context, rb Runbook) (map[int]string, error) {
	if len(rb.Steps) == 0 {
		return map[int]string{}, nil
	}
	system, prompt := buildPrompt(rb)
	req := messagesRequest{
		MaxTokens: maxOutputTokens,
		System:    system,
		Messages:  []message{{Role: "user", Content: prompt}},
	}
	notes, err := m.c.expandMessages(ctx, rb, req, func(h http.Header) {
		h.Set("Authorization", "Bearer "+m.c.token)
	})
	var se *StatusError
	if errors.As(err, &se) {
		switch se.Status {
		case http.StatusUnauthorized:
			return nil, ErrManagedToken
		case http.StatusPaymentRequired, http.StatusForbidden:
			return nil, ErrManagedPlan
		}
	}
	return notes, err
}
