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
	ErrManagedToken = errors.New("llm: the ArkWarden proxy token was refused (missing, invalid or expired); " +
		"set a fresh ARKWARDEN_PROXY_TOKEN, or use --prose none or --prose key to run without ArkWarden")
	// ErrManagedPlan is the proxy's 403: the token's plan does not cover
	// managed prose.
	ErrManagedPlan = errors.New("llm: managed prose needs an ArkWarden Cloud plan of Team or above; " +
		"use --prose none or --prose key to run without ArkWarden")
	// ErrManagedBudget is the proxy's 402: the plan covers managed prose, but
	// its budget or prepaid balance is used up.
	ErrManagedBudget = errors.New("llm: the managed-AI budget or balance is used up; " +
		"top it up in ArkWarden Cloud, or use --prose none or --prose key to run without it")
)

// Managed is the ArkWarden managed proxy backend.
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
// ErrManagedToken, 402 to ErrManagedBudget and 403 to ErrManagedPlan; any other
// status is a *StatusError.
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

// Expand implements Prose. A long runbook goes in several calls; on an error
// the notes of the calls that succeeded are returned with it.
func (m *Managed) Expand(ctx context.Context, rb Runbook) (map[int]string, error) {
	notes, err := m.c.expand(ctx, rb, func(part Runbook) messagesRequest {
		system, prompt := buildPrompt(part)
		return messagesRequest{
			MaxTokens: maxOutputTokens,
			System:    system,
			Messages:  []message{{Role: "user", Content: prompt}},
		}
	}, func(h http.Header) {
		h.Set("Authorization", "Bearer "+m.c.token)
	})
	var se *StatusError
	if errors.As(err, &se) {
		switch se.Status {
		case http.StatusUnauthorized:
			return notes, ErrManagedToken
		case http.StatusPaymentRequired:
			return notes, ErrManagedBudget
		case http.StatusForbidden:
			return notes, ErrManagedPlan
		}
	}
	return notes, err
}
