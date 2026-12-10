// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

var (
	// ErrTruncated is a reply the model stopped writing because it reached the
	// output limit or the context window, so its JSON is not whole.
	ErrTruncated = errors.New("llm: the model's reply was cut off at its output limit")
	// ErrLimit is a run that reached its ceiling on calls or tokens
	// (Config.MaxCalls, Config.MaxTokens).
	ErrLimit = errors.New("llm: this run reached its ceiling on model calls or tokens; " +
		"raise --max-calls or --max-tokens, or use --prose none")
)

// IsFatal reports whether err says the run cannot get prose at all: the run
// was canceled, or the credential or the plan was refused. The caller should
// stop. Any other error leaves the template steps complete, so the caller may
// carry on without the notes.
func IsFatal(err error) bool {
	var se *StatusError
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, ErrManagedToken) || errors.Is(err, ErrManagedPlan) ||
		(errors.As(err, &se) && (se.Status == http.StatusUnauthorized || se.Status == http.StatusForbidden))
}

// IsExhausted reports whether err says no further call can succeed this run:
// the managed budget or balance is spent, or the run reached its ceiling.
func IsExhausted(err error) bool {
	return errors.Is(err, ErrManagedBudget) || errors.Is(err, ErrLimit)
}

// retryable reports whether a failed call may succeed when repeated: no answer
// at all, or HTTP 429, 5xx or 529 (overloaded). Repeating a call is safe, since
// it only asks for text.
func retryable(err error) bool {
	var te *transportErr
	if errors.As(err, &te) {
		return true
	}
	var se *StatusError
	if !errors.As(err, &se) {
		return false
	}
	switch se.Status {
	case http.StatusRequestTimeout, http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout, 529:
		return true
	}
	return false
}

// reserve counts one call against the ceiling, or says the ceiling is reached.
func (c *client) reserve() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.calls >= c.maxCalls || c.tokens >= c.maxToks {
		return ErrLimit
	}
	c.calls++
	return nil
}

func (c *client) spend(tokens int) {
	c.mu.Lock()
	c.tokens += tokens
	c.mu.Unlock()
}

// postRetry is post with the retry policy and the ceiling: every attempt counts
// as a call.
func (c *client) postRetry(ctx context.Context, path string, setAuth func(http.Header), in, out any) error {
	for attempt := 0; ; attempt++ {
		if err := c.reserve(); err != nil {
			return err
		}
		err := c.post(ctx, path, setAuth, in, out)
		if err == nil || attempt >= c.retries || !retryable(err) {
			return err
		}
		t := time.NewTimer(c.backoff << attempt)
		select {
		case <-ctx.Done():
			t.Stop()
			return fmt.Errorf("llm: canceled while waiting to retry: %w", ctx.Err())
		case <-t.C:
		}
	}
}

// Limits for one request. A runbook with more steps, or more text, goes in
// several, so that the reply fits the output limit of maxOutputTokens: a step
// gets about outputPerStep tokens of note.
const (
	maxStepsPerCall = 40
	maxCallRunes    = 48000 // of step text, addresses and commands
)

// chunks splits rb into the runbooks one call each should annotate. A runbook
// that fits is returned whole. A step keeps its place: chunk k starts at the
// sum of the steps before it, which Expand adds back to the note indexes. A
// chunk lists the resources its steps name, so the prompt stays small.
func chunks(rb Runbook) []Runbook {
	if len(rb.Steps) == 0 {
		return nil
	}
	var out []Runbook
	start, size := 0, 0
	cut := func(end int) {
		part := rb
		part.Steps = rb.Steps[start:end]
		if start != 0 || end != len(rb.Steps) {
			part.Resources = resourcesOf(rb.Resources, part.Steps)
		}
		out = append(out, part)
		start, size = end, 0
	}
	for i, s := range rb.Steps {
		n := len([]rune(s.Text)) + len([]rune(s.Address)) + len([]rune(s.Command))
		if i > start && (i-start >= maxStepsPerCall || size+n > maxCallRunes) {
			cut(i)
		}
		size += n
	}
	cut(len(rb.Steps))
	return out
}

// resourcesOf are the resources, in their order, that the steps act on.
func resourcesOf(resources []string, steps []Step) []string {
	used := map[string]bool{}
	for _, s := range steps {
		if s.Address != "" {
			used[s.Address] = true
		}
	}
	var out []string
	for _, r := range resources {
		if used[r] {
			out = append(out, r)
		}
	}
	return out
}

// expand asks for the notes of rb one chunk at a time and returns them by step
// index of rb. When a chunk fails it returns the notes of the chunks before it
// with the error, so that a caller can keep what was paid for.
func (c *client) expand(ctx context.Context, rb Runbook, build func(part Runbook) messagesRequest, setAuth func(http.Header)) (map[int]string, error) {
	out := map[int]string{}
	offset := 0
	for _, part := range chunks(rb) {
		notes, err := c.expandMessages(ctx, part, build(part), setAuth)
		if err != nil {
			return out, err
		}
		for i, n := range notes {
			out[offset+i] = n
		}
		offset += len(part.Steps)
	}
	return out, nil
}
