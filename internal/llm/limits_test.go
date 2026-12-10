// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func bigRunbook(steps int) Runbook {
	rb := Runbook{ID: "storage-restore", Title: "Restore storage"}
	for i := range steps {
		addr := fmt.Sprintf("aws_s3_bucket.b%d", i)
		rb.Resources = append(rb.Resources, addr)
		rb.Steps = append(rb.Steps, Step{Text: fmt.Sprintf("Step %d.", i), Address: addr})
	}
	return rb
}

// replyEach is a server that answers every call with note "0" for the first step
// of the chunk it was given, so the notes show which chunk they came from.
func replyEach(t *testing.T, calls *atomic.Int32, mutate func(n int32, w http.ResponseWriter) bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := calls.Add(1)
		if mutate != nil && mutate(n, w) {
			return
		}
		var body struct {
			Messages []message `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		first := strings.Split(strings.SplitN(body.Messages[0].Content, "steps:\n[0] ", 2)[1], "\n")[0]
		_ = json.NewEncoder(w).Encode(map[string]any{
			"content":     []map[string]string{{"type": "text", "text": `{"0": "Note for ` + first + `"}`}},
			"stop_reason": "end_turn",
			"usage":       map[string]int{"input_tokens": 10, "output_tokens": 5},
		})
	}))
}

func TestLongRunbookGoesInSeveralCalls(t *testing.T) {
	var calls atomic.Int32
	srv := replyEach(t, &calls, nil)
	defer srv.Close()
	a, _ := NewAnthropic(Config{BaseURL: srv.URL, Token: secret})
	rb := bigRunbook(100)
	got, err := a.Expand(context.Background(), rb)
	if err != nil {
		t.Fatal(err)
	}
	if want := 3; int(calls.Load()) != want { // 40 + 40 + 20 steps
		t.Fatalf("%d calls, want %d", calls.Load(), want)
	}
	// Each chunk's first step is annotated, at its index in the whole runbook.
	if len(got) != 3 || got[0] != "Note for Step 0." || got[40] != "Note for Step 40." || got[80] != "Note for Step 80." {
		t.Errorf("notes %v", got)
	}
	if est := Estimate([]Runbook{rb}, ""); est.Calls != 3 {
		t.Errorf("estimate says %d calls", est.Calls)
	}
}

func TestChunksKeepStepsInOrderAndNameTheirOwnResources(t *testing.T) {
	rb := bigRunbook(95)
	parts := chunks(rb)
	n := 0
	for _, p := range parts {
		if len(p.Steps) > maxStepsPerCall || len(p.Steps) == 0 {
			t.Errorf("chunk of %d steps", len(p.Steps))
		}
		if len(p.Resources) != len(p.Steps) || p.Resources[0] != p.Steps[0].Address {
			t.Errorf("chunk resources %v for steps from %s", p.Resources, p.Steps[0].Address)
		}
		n += len(p.Steps)
	}
	if n != 95 {
		t.Errorf("%d steps in the chunks, want 95", n)
	}
	if whole := chunks(sampleRunbook()); len(whole) != 1 || len(whole[0].Steps) != 3 || len(whole[0].Resources) != 1 {
		t.Errorf("a short runbook must go whole: %+v", whole)
	}
	// Long steps split by size, not only by count.
	long := Runbook{ID: "x", Steps: []Step{{Text: strings.Repeat("a", 30000)}, {Text: strings.Repeat("b", 30000)}}}
	if got := chunks(long); len(got) != 2 {
		t.Errorf("%d chunks of long steps", len(got))
	}
}

func TestTruncatedReplyIsAnError(t *testing.T) {
	var calls atomic.Int32
	srv := replyEach(t, &calls, func(_ int32, w http.ResponseWriter) bool {
		// A cut-off reply that happens to end after a closing brace.
		_, _ = w.Write([]byte(`{"stop_reason":"max_tokens","content":[{"type":"text","text":"{\"0\": \"Check {x}\", \"1\": \"Wat"}]}`))
		return true
	})
	defer srv.Close()
	a, _ := NewAnthropic(Config{BaseURL: srv.URL, Token: secret})
	_, err := a.Expand(context.Background(), sampleRunbook())
	if !errors.Is(err, ErrTruncated) {
		t.Errorf("got %v", err)
	}
	if IsFatal(err) {
		t.Error("a cut-off reply leaves the templates whole, so it is not fatal")
	}
}

func TestFailedChunkKeepsTheEarlierNotes(t *testing.T) {
	var calls atomic.Int32
	srv := replyEach(t, &calls, func(n int32, w http.ResponseWriter) bool {
		if n < 2 {
			return false
		}
		w.WriteHeader(http.StatusBadRequest)
		return true
	})
	defer srv.Close()
	a, _ := NewAnthropic(Config{BaseURL: srv.URL, Token: secret})
	got, err := a.Expand(context.Background(), bigRunbook(100))
	var se *StatusError
	if !errors.As(err, &se) || se.Status != 400 {
		t.Fatalf("got %v", err)
	}
	if len(got) != 1 || got[0] != "Note for Step 0." {
		t.Errorf("notes %v", got)
	}
	if calls.Load() != 2 {
		t.Errorf("%d calls: a 400 must not be retried", calls.Load())
	}
}

func TestRetries(t *testing.T) {
	for _, status := range []int{429, 500, 502, 503, 529} {
		var calls atomic.Int32
		srv := replyEach(t, &calls, func(n int32, w http.ResponseWriter) bool {
			if n <= 2 {
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"error":{"type":"overloaded_error"}}`))
				return true
			}
			return false
		})
		m, _ := NewManaged(Config{BaseURL: srv.URL, Token: secret, Backoff: time.Millisecond})
		got, err := m.Expand(context.Background(), sampleRunbook())
		srv.Close()
		if err != nil || len(got) != 1 || calls.Load() != 3 {
			t.Errorf("HTTP %d: notes %v, err %v, %d calls", status, got, err, calls.Load())
		}
	}

	// Gives up after the retries, and says what the last answer was.
	var calls atomic.Int32
	srv := replyEach(t, &calls, func(_ int32, w http.ResponseWriter) bool {
		w.WriteHeader(529)
		return true
	})
	defer srv.Close()
	m, _ := NewManaged(Config{BaseURL: srv.URL, Token: secret, Backoff: time.Millisecond})
	_, err := m.Expand(context.Background(), sampleRunbook())
	var se *StatusError
	if !errors.As(err, &se) || se.Status != 529 || calls.Load() != 3 {
		t.Errorf("err %v after %d calls", err, calls.Load())
	}

	// A refusal of the credential is never repeated, and retries can be off.
	for status, retries := range map[int]int{401: 0, 402: 0, 403: 0, 529: -1} {
		calls.Store(0)
		srv := replyEach(t, &calls, func(_ int32, w http.ResponseWriter) bool { w.WriteHeader(status); return true })
		m, _ := NewManaged(Config{BaseURL: srv.URL, Token: secret, Backoff: time.Millisecond, Retries: retries})
		_, _ = m.Expand(context.Background(), sampleRunbook())
		srv.Close()
		if calls.Load() != 1 {
			t.Errorf("HTTP %d, retries %d: %d calls, want 1", status, retries, calls.Load())
		}
	}
}

func TestRetryStopsWhenCanceled(t *testing.T) {
	var calls atomic.Int32
	srv := replyEach(t, &calls, func(_ int32, w http.ResponseWriter) bool { w.WriteHeader(503); return true })
	defer srv.Close()
	m, _ := NewManaged(Config{BaseURL: srv.URL, Token: secret, Backoff: time.Hour})
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	_, err := m.Expand(ctx, sampleRunbook())
	if !IsFatal(err) || calls.Load() != 1 {
		t.Errorf("err %v after %d calls", err, calls.Load())
	}
}

func TestCeilingOnCalls(t *testing.T) {
	var calls atomic.Int32
	srv := replyEach(t, &calls, nil)
	defer srv.Close()
	a, _ := NewAnthropic(Config{BaseURL: srv.URL, Token: secret, MaxCalls: 2})
	got, err := a.Expand(context.Background(), bigRunbook(100)) // 3 calls
	if !errors.Is(err, ErrLimit) || !IsExhausted(err) || IsFatal(err) {
		t.Fatalf("got %v", err)
	}
	if calls.Load() != 2 || len(got) != 2 {
		t.Errorf("%d calls, notes %v", calls.Load(), got)
	}
	// The ceiling is for the run: the next runbook gets no call.
	if _, err := a.Expand(context.Background(), sampleRunbook()); !errors.Is(err, ErrLimit) || calls.Load() != 2 {
		t.Errorf("after the ceiling: %v, %d calls", err, calls.Load())
	}
}

func TestCeilingOnTokens(t *testing.T) {
	var calls atomic.Int32
	srv := replyEach(t, &calls, nil) // reports 15 tokens a call
	defer srv.Close()
	a, _ := NewAnthropic(Config{BaseURL: srv.URL, Token: secret, MaxTokens: 20})
	_, err := a.Expand(context.Background(), bigRunbook(100))
	if !errors.Is(err, ErrLimit) || calls.Load() != 2 {
		t.Errorf("err %v after %d calls", err, calls.Load())
	}
}

func TestManagedBudgetIsExhaustedNotFatal(t *testing.T) {
	if !IsExhausted(ErrManagedBudget) || IsFatal(ErrManagedBudget) {
		t.Error("a spent budget ends the calls but the templates are whole")
	}
	if !IsFatal(ErrManagedPlan) || !IsFatal(ErrManagedToken) || !IsFatal(&StatusError{Status: 401}) {
		t.Error("a refused credential or plan is fatal")
	}
}
