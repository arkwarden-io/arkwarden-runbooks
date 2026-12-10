// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// DefaultModel is the Anthropic model used when Config.Model is empty.
const DefaultModel = "claude-sonnet-5-5"

const (
	anthropicBase    = "https://api.anthropic.com"
	anthropicVersion = "2026-10-21"
	maxOutputTokens  = 8000 // notes are short; this leaves room for adaptive thinking
)

// Anthropic is the customer-key backend: the Messages API with the customer's
// own ANTHROPIC_API_KEY. It sends no sampling parameters, no prefill and no
// forced tool choice, which current models reject.
type Anthropic struct {
	c *client
}

// NewAnthropic returns the customer-key backend. The key is cfg.Token or
// ANTHROPIC_API_KEY.
func NewAnthropic(cfg Config) (*Anthropic, error) {
	if cfg.Model == "" {
		cfg.Model = DefaultModel
	}
	c, err := newClient(cfg, EnvAnthropicKey, anthropicBase)
	if err != nil {
		return nil, err
	}
	return &Anthropic{c: c}, nil
}

type messagesRequest struct {
	Model        string        `json:"model,omitempty"`
	MaxTokens    int           `json:"max_tokens"`
	System       string        `json:"system"`
	Messages     []message     `json:"messages"`
	OutputConfig *outputConfig `json:"output_config,omitempty"`
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type outputConfig struct {
	Effort string `json:"effort"`
}

type messagesResponse struct {
	Content []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	StopReason string `json:"stop_reason"`
	Usage      struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

// Expand implements Prose. A long runbook goes in several calls, so each reply
// fits maxOutputTokens; on an error the notes of the calls that succeeded are
// returned with it.
func (a *Anthropic) Expand(ctx context.Context, rb Runbook) (map[int]string, error) {
	return a.c.expand(ctx, rb, func(part Runbook) messagesRequest {
		system, prompt := buildPrompt(part)
		req := messagesRequest{
			Model:     a.c.model,
			MaxTokens: maxOutputTokens,
			System:    system,
			Messages:  []message{{Role: "user", Content: prompt}},
		}
		// Short notes need little reasoning. effort is accepted by the 5.x
		// models only, so it is sent for those and left out for any other
		// model id.
		for _, p := range []string{"claude-sonnet-5", "claude-opus-5", "claude-haiku-5", "claude-fable-5"} {
			if strings.HasPrefix(a.c.model, p) {
				req.OutputConfig = &outputConfig{Effort: "low"}
			}
		}
		return req
	}, func(h http.Header) {
		h.Set("x-api-key", a.c.token)
		h.Set("anthropic-version", anthropicVersion)
	})
}

// expandMessages posts one Anthropic Messages request to c and reads the notes
// out of the reply. Both backends speak this wire format; they differ in the
// credential header and in what the request carries.
func (c *client) expandMessages(ctx context.Context, rb Runbook, req messagesRequest, setAuth func(http.Header)) (map[int]string, error) {
	var resp messagesResponse
	if err := c.postRetry(ctx, "/v1/messages", setAuth, req, &resp); err != nil {
		return nil, err
	}
	c.spend(resp.Usage.InputTokens + resp.Usage.OutputTokens)
	switch resp.StopReason {
	case "refusal":
		return nil, errors.New("llm: the model declined the request")
	case "max_tokens", "model_context_window_exceeded":
		// The JSON is cut off, and a note that happens to end in a brace must
		// not be taken for a whole reply.
		return nil, ErrTruncated
	}
	var text strings.Builder
	for _, b := range resp.Content {
		if b.Type == "text" {
			text.WriteString(b.Text)
		}
	}
	return parseNotes(text.String(), rb)
}
