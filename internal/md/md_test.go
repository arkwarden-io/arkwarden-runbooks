// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package md

import (
	"strings"
	"testing"
)

func TestCode(t *testing.T) {
	for in, want := range map[string]string{
		"aws_vpc.main":      "`aws_vpc.main`",
		"a`b":               "`` a`b ``",
		"a``b`c":            "``` a``b`c ```",
		"`x`":               "`` `x` ``",
		"line1\nline2\r\n3": "`line1 line2 3`",
		"a\x00b\x1b[31m":    "`ab[31m`",
		"":                  "` `",
		"  ":                "` `",
	} {
		if got := Code(in); got != want {
			t.Errorf("Code(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCodeCannotBeClosed(t *testing.T) {
	for _, v := range []string{"a`b", "``", "x```y`", "`", "end`\n# heading", "|`|"} {
		got := Code(v)
		if strings.Contains(got, "\n") {
			t.Errorf("Code(%q) spans lines: %q", v, got)
		}
		fence := got[:strings.IndexFunc(got, func(r rune) bool { return r != '`' })]
		inner := strings.TrimSuffix(strings.TrimPrefix(got, fence), fence)
		if longestRun(inner, '`') >= len(fence) {
			t.Errorf("Code(%q) = %q: the fence can be closed from inside", v, got)
		}
	}
}

func TestCellCodeEscapesPipes(t *testing.T) {
	if got := CellCode("a|b"); got != "`a\\|b`" {
		t.Errorf("CellCode = %q", got)
	}
}

func TestFence(t *testing.T) {
	for in, want := range map[string]string{"x": "```", "a``b": "```", "a```b": "````", "``````": "```````"} {
		if got := Fence(in); got != want {
			t.Errorf("Fence(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestText(t *testing.T) {
	want := "a &lt;b&gt; \\[c\\](d) \\`e\\` \\| \\*f\\*"
	if got := Text("a <b>\n[c](d) `e` | *f*"); got != want {
		t.Errorf("Text = %q, want %q", got, want)
	}
}
