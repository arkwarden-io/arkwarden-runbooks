// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// Package md is how every document writes a value that came from the
// repository (an address, a path, a region, an id) into Markdown. A value is
// never written bare: it goes through Code, which makes it one line and a code
// span that the value cannot close, or through Text, for plain text.
package md

import (
	"strings"
	"unicode"
)

// OneLine collapses every run of white space, newlines included, to one space
// and drops control characters, so a value cannot start a new line.
func OneLine(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

// longestRun is the length of the longest run of c in s.
func longestRun(s string, c rune) int {
	longest, run := 0, 0
	for _, r := range s {
		if r == c {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return longest
}

// Code formats s as an inline code span: one line, and a fence one backtick
// longer than the longest run of backticks in s, so s cannot end the span.
func Code(s string) string {
	s = OneLine(s)
	if s == "" {
		return "` `"
	}
	n := longestRun(s, '`')
	if n == 0 {
		return "`" + s + "`"
	}
	fence := strings.Repeat("`", n+1)
	return fence + " " + s + " " + fence
}

// CellCode is Code for a table cell: pipes are escaped.
func CellCode(s string) string {
	return Code(strings.ReplaceAll(s, "|", `\|`))
}

// Fence is the marker of a fenced code block that holding s cannot close: three
// backticks, or more when s holds a run of three or more.
func Fence(s string) string {
	return strings.Repeat("`", max(3, longestRun(s, '`')+1))
}

var textEscaper = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "|", `\|`, "<", "&lt;", ">", "&gt;", "*", `\*`, "[", `\[`, "]", `\]`,
)

// Text escapes s for use as plain text, in a paragraph or a table cell.
func Text(s string) string {
	return textEscaper.Replace(OneLine(s))
}
