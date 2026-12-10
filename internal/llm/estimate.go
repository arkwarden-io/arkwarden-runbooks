// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"fmt"
	"strings"
)

// price is US dollars per million tokens.
type price struct{ in, out float64 }

// prices is a small table of list prices (Anthropic first-party API, checked
// 2026-11-03; Haiku 5.5 is the rate for prompts up to 100K tokens). Update it
// when prices change; an id not listed gives Cost.Known == false.
var prices = map[string]price{
	"claude-sonnet-5-5": {2, 10},
	"claude-sonnet-5":   {2, 10},
	"claude-opus-5-5":   {4, 20},
	"claude-haiku-5-5":  {0.10, 0.50},
	"claude-fable-5-2":  {8, 40},
}

// Estimation constants. The token counts are approximate by design: no
// tokenizer, no network call.
const (
	charsPerToken      = 3.0 // below the usual 3.5-4 for English, so the estimate errs high
	outputPerStep      = 80  // tokens of note per step
	outputOverhead     = 30  // braces, keys and quotes
	reasoningAllowance = 400 // adaptive thinking at low effort, per call
)

// Cost is the estimate for expanding a set of runbooks.
type Cost struct {
	Model        string
	Calls        int // one per chunk of up to maxStepsPerCall steps of each runbook that has steps
	InputTokens  int
	OutputTokens int
	// USD is the list price of those tokens. It is meaningful only if Known.
	USD float64
	// Known reports whether Model is in the price table.
	Known bool
}

// String is a one-line summary for the estimate command.
func (c Cost) String() string {
	usd := "price unknown for this model"
	if c.Known {
		usd = fmt.Sprintf("about $%.4f", c.USD)
	}
	return fmt.Sprintf("%d call(s) to %s: ~%d input and ~%d output tokens, %s",
		c.Calls, c.Model, c.InputTokens, c.OutputTokens, usd)
}

// Estimate counts the tokens Expand would send and receive for rbs, one call
// per chunk, and prices them for model (DefaultModel if empty). It makes no
// network call. The managed proxy chooses its own model, so for it the figure
// is a guide.
func Estimate(rbs []Runbook, model string) Cost {
	if model == "" {
		model = DefaultModel
	}
	c := Cost{Model: model}
	for _, rb := range rbs {
		for _, part := range chunks(rb) {
			system, user := buildPrompt(part)
			c.Calls++
			c.InputTokens += approxTokens(system) + approxTokens(user) + 8 // message framing
			c.OutputTokens += outputOverhead + outputPerStep*len(part.Steps) + reasoningAllowance
		}
	}
	if p, ok := prices[strings.TrimSpace(model)]; ok {
		c.Known = true
		c.USD = (float64(c.InputTokens)*p.in + float64(c.OutputTokens)*p.out) / 1e6
	}
	return c
}

func approxTokens(s string) int {
	n := int(float64(len([]rune(s)))/charsPerToken + 0.999)
	return n
}
