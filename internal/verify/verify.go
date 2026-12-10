// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package verify

import (
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

// Problem is one thing wrong in one line of one document.
type Problem struct {
	File    string // as the key in the files map
	Line    int    // 1-based
	Message string
}

func (p Problem) String() string { return fmt.Sprintf("%s:%d: %s", p.File, p.Line, p.Message) }

// Check verifies generated documents against the repository and the estate:
//
//   - every backticked Terraform address (a managed resource or a module call)
//     is one of env's resources or modules, ignoring index suffixes;
//   - every relative link points at a file under repo, or at another document in
//     files;
//   - every line in a fenced shell block (any fence not tagged with another
//     language) is a command runbook.CommandTemplates can produce, and the
//     Terraform addresses in it exist.
//
// files maps a path relative to repo, with forward slashes, to the document's
// text; links are resolved against that path. The problems come sorted by
// file, line and message, so the output is the same on every run.
func Check(repo string, env estate.Environment, files map[string][]byte) []Problem {
	known := knownAddresses(env)
	vals := knownValues(env)

	docs := make(map[string]bool, len(files))
	for name := range files {
		docs[path.Clean(filepath.ToSlash(name))] = true
	}

	var out []Problem
	seen := map[Problem]bool{}
	add := func(p Problem) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}

	for name, body := range files {
		c := checker{repo: repo, name: name, docs: docs, known: known, vals: vals, env: env.Name, add: add}
		c.document(string(body))
	}

	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Message < b.Message
	})
	return out
}

type checker struct {
	repo, name, env string
	docs            map[string]bool
	known           map[string]bool
	vals            values
	add             func(Problem)
}

func (c checker) problem(line int, format string, args ...any) {
	c.add(Problem{File: c.name, Line: line, Message: fmt.Sprintf(format, args...)})
}

func (c checker) document(body string) {
	var fence string // the opening fence marker while inside a block
	var shell, quoted bool
	prevBlank := true // the line before is blank, or this is the first line
	var lists []int   // content offsets of the list items the line is inside
	for i, raw := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		n := i + 1
		text, depth := stripQuote(raw)
		trimmed := strings.TrimSpace(text)
		if fence != "" {
			if quoted && depth == 0 {
				fence = "" // the block quote ended, and a fence ends with its container
			} else {
				if closesFence(trimmed, fence) {
					fence = ""
					prevBlank = false
				} else if shell {
					c.command(n, trimmed)
				}
				continue
			}
		}
		if marker, info, ok := opensFence(stripListMarkers(trimmed)); ok {
			fence, shell, quoted = marker, isShell(info), depth > 0
			continue
		}
		if trimmed == "" {
			prevBlank = true
			continue
		}
		if c.indentedCode(n, text, prevBlank, &lists) {
			prevBlank = false
			continue
		}
		prevBlank = false
		c.prose(n, raw)
	}
}

// indentedCode keeps track of the list items a line is inside and reports
// whether the line is an indented code block, which CommonMark renders as code
// but which the checks above never see: the runbook package emits none, so one
// is a problem.
func (c checker) indentedCode(line int, text string, prevBlank bool, lists *[]int) bool {
	ind := indentOf(text)
	if prevBlank { // a blank line ends the list items the line is not indented into
		for len(*lists) > 0 && ind < (*lists)[len(*lists)-1] {
			*lists = (*lists)[:len(*lists)-1]
		}
	}
	if m := listItemRE.FindStringSubmatch(text); m != nil {
		for len(*lists) > 0 && ind < (*lists)[len(*lists)-1] {
			*lists = (*lists)[:len(*lists)-1]
		}
		spaces := len(m[3])
		if spaces == 0 || spaces > 4 {
			spaces = 1
		}
		*lists = append(*lists, ind+len(m[2])+spaces)
		return false
	}
	base := 0
	if len(*lists) > 0 {
		base = (*lists)[len(*lists)-1]
	}
	if prevBlank && ind >= base+4 {
		c.problem(line, "indented code block is not one the runbook package emits: %s", strings.TrimSpace(text))
		return true
	}
	return false
}

// indentOf is the width of the leading white space of s, a tab counting as four.
func indentOf(s string) int {
	n := 0
	for _, r := range s {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

// listItemRE matches the start of a list item: the indent, the marker, and the
// spaces after it.
var listItemRE = regexp.MustCompile(`^(\s*)([-+*]|\d{1,9}[.)])( *)(?:\S|$)`)

// stripQuote removes the block quote markers at the start of a line and returns
// the rest with the number of levels.
func stripQuote(s string) (string, int) {
	depth := 0
	for {
		t := strings.TrimLeft(s, " \t")
		if !strings.HasPrefix(t, ">") {
			return s, depth
		}
		s = strings.TrimPrefix(strings.TrimPrefix(t, ">"), " ")
		depth++
	}
}

// stripListMarkers removes the list item markers at the start of a trimmed line
// ("- ", "1. ", and a block quote inside one), so a fence that opens inside a
// list item is seen as the fence it is.
func stripListMarkers(s string) string {
	for {
		m := listItemRE.FindStringSubmatch(s)
		if m == nil || m[3] == "" && s != m[2] {
			return s
		}
		s = strings.TrimLeft(strings.TrimPrefix(strings.TrimLeft(s, " \t"), m[2]), " \t")
		if t, d := stripQuote(s); d > 0 {
			s = strings.TrimSpace(t)
		}
	}
}

// command checks one line of a shell block.
func (c checker) command(line int, text string) {
	if text == "" || strings.HasPrefix(text, "#") {
		return
	}
	m, ok := runbook.MatchCommand(text)
	if !ok {
		c.problem(line, "command is not one the runbook package emits: %s", text)
		return
	}
	for _, a := range m.Addresses {
		c.address(line, a)
	}
	for _, r := range m.Roots {
		if !canonicalRoot(r) {
			c.problem(line, "root module directory %q is not a clean relative path inside the repository", r)
			continue
		}
		c.value(line, "root module directory", r, c.vals.roots)
	}
	for _, r := range m.Regions {
		if r != "global" { // what a command uses for a resource that has no region
			c.value(line, "region", r, c.vals.regions)
		}
	}
	for _, a := range m.Accounts {
		c.value(line, "account", a, c.vals.accounts)
	}
}

// value reports a command value that is not one of the environment's.
func (c checker) value(line int, what, v string, known map[string]bool) {
	if !known[v] {
		c.problem(line, "%s %q is not one of environment %q", what, v, c.env)
	}
}

// canonicalRoot reports whether r is a clean relative path inside the
// repository: no absolute path, backslash, "." or ".." segment (but "." itself
// for the repository root).
func canonicalRoot(r string) bool {
	if r == "." {
		return true
	}
	return r != "" && !path.IsAbs(r) && !strings.Contains(r, `\`) && path.Clean(r) == r && r != ".." && !strings.HasPrefix(r, "../")
}

// values are the roots, regions and accounts of an environment's resources,
// which are the only ones a command may name.
type values struct{ roots, regions, accounts map[string]bool }

func knownValues(env estate.Environment) values {
	v := values{map[string]bool{}, map[string]bool{}, map[string]bool{}}
	// A resource with no root is declared at the repository root, which a
	// command writes as ".". An empty value is never a known one.
	root := func(r string) {
		if r == "" {
			r = "."
		}
		v.roots[r] = true
	}
	add := func(set map[string]bool, s string) {
		if s != "" {
			set[s] = true
		}
	}
	for _, r := range env.Roots {
		root(r)
	}
	for _, r := range env.Resources {
		root(r.Root)
		add(v.regions, r.Region)
		add(v.accounts, r.Account)
	}
	for _, m := range env.Modules {
		root(m.Root)
	}
	return v
}

// prose checks the code spans and links of one line outside a fence.
func (c checker) prose(line int, text string) {
	spans, rest := codeSpans(text)
	for _, s := range spans {
		if addressRE.MatchString(s) {
			c.address(line, s)
		}
		if looksLikeCommand(s) {
			c.spanCommand(line, s)
		}
	}
	for _, m := range linkRE.FindAllStringSubmatch(rest, -1) {
		c.link(line, m[1])
	}
	if m := definitionRE.FindStringSubmatch(rest); m != nil {
		c.link(line, m[1])
	}
}

func (c checker) address(line int, a string) {
	if c.known[a] || c.known[stripIndexes(a)] {
		return
	}
	c.problem(line, "Terraform address `%s` is not in environment %q", a, c.env)
}

func (c checker) link(line int, target string) {
	if target == "" || strings.HasPrefix(target, "#") || strings.Contains(target, "://") ||
		strings.HasPrefix(target, "mailto:") || strings.HasPrefix(target, "tel:") {
		return
	}
	if i := strings.IndexAny(target, "#?"); i >= 0 {
		target = target[:i]
	}
	if target == "" {
		return
	}
	if dec, err := url.PathUnescape(target); err == nil {
		target = dec
	}
	var p string
	if strings.HasPrefix(target, "/") {
		p = path.Clean(strings.TrimPrefix(target, "/"))
	} else {
		p = path.Join(path.Dir(path.Clean(filepath.ToSlash(c.name))), target)
	}
	if p == ".." || strings.HasPrefix(p, "../") {
		c.problem(line, "link target %q leaves the repository", target)
		return
	}
	if c.docs[p] {
		return
	}
	if _, err := os.Stat(filepath.Join(c.repo, filepath.FromSlash(p))); err != nil {
		c.problem(line, "link target %q does not exist in the repository", p)
	}
}

// knownAddresses holds the resource and module addresses of env, the module
// prefixes of every resource address, and each of them without index suffixes.
func knownAddresses(env estate.Environment) map[string]bool {
	known := map[string]bool{}
	add := func(a string) {
		known[a] = true
		known[stripIndexes(a)] = true
	}
	for _, r := range env.Resources {
		add(r.Address)
		// module.a.module.b.type.name implies module.a and module.a.module.b.
		parts := strings.Split(stripIndexes(r.Address), ".")
		for i := 0; i+1 < len(parts) && parts[i] == "module"; i += 2 {
			known[strings.Join(parts[:i+2], ".")] = true
		}
	}
	for _, m := range env.Modules {
		add(m.Address)
	}
	return known
}

// stripIndexes removes [..] index suffixes, which may hold quoted dots.
func stripIndexes(a string) string {
	var b strings.Builder
	depth := 0
	inQuote := false
	for i := 0; i < len(a); i++ {
		ch := a[i]
		switch {
		case inQuote:
			switch ch {
			case '\\':
				i++
			case '"':
				inQuote = false
			}
		case ch == '"' && depth > 0:
			inQuote = true
		case ch == '[':
			depth++
		case ch == ']' && depth > 0:
			depth--
		case depth == 0:
			b.WriteByte(ch)
		}
	}
	return b.String()
}

const (
	nameRE  = `[A-Za-z0-9_-]+`
	indexRE = `(?:\[(?:"(?:[^"\\]|\\.)*"|[^\]])*\])?`
	modRE   = `module\.` + nameRE + indexRE
	resRE   = `(?:aws|azurerm|azuread|azapi|google)_[a-z0-9_]+\.` + nameRE + indexRE
)

var (
	// addressRE matches a resource or module address. Data sources are not
	// matched: the model holds managed resources only.
	addressRE    = regexp.MustCompile(`^(?:` + modRE + `\.)*(?:` + modRE + `|` + resRE + `)$`)
	linkRE       = regexp.MustCompile(`!?\[[^\]]*\]\(\s*<?([^)\s>]*)>?(?:\s+(?:"[^"]*"|'[^']*'))?\s*\)`)
	definitionRE = regexp.MustCompile(`^\s{0,3}\[[^\]]+\]:\s*<?([^\s>]+)`)
)

// cliBinaries are the programs a command in a runbook starts with, and the
// ones a note's code span may start with only as a whole command.
var cliBinaries = map[string]bool{
	"terraform": true, "tofu": true, "aws": true, "az": true, "gcloud": true, "gsutil": true,
	"kubectl": true, "helm": true, "docker": true, "curl": true, "wget": true, "bash": true,
	"sh": true, "sudo": true, "rm": true, "psql": true, "ssh": true, "git": true,
}

// looksLikeCommand reports whether a code span in prose starts with a program
// of a runbook command and goes on.
func looksLikeCommand(span string) bool {
	f := strings.Fields(span)
	return len(f) > 1 && cliBinaries[f[0]]
}

// spanCommand checks a code span in prose that reads as a command. One with a
// flag or an argument must be a whole command the runbook package emits: a
// piece of one, such as an apply without its -replace flag, is a different
// command. Only the name of a command (`aws rds describe-db-instances`, as the
// table of values to fill in gives it) may be the start of one.
func (c checker) spanCommand(line int, span string) {
	if _, ok := runbook.MatchCommand(span); !ok && !hasFlag(span) && templateStart(span) {
		return
	}
	c.command(line, span)
}

func hasFlag(span string) bool {
	for _, w := range strings.Fields(span)[1:] {
		if strings.HasPrefix(w, "-") || strings.ContainsAny(w, "=<>${") {
			return true
		}
	}
	return false
}

// templateStart reports whether the words of span are the first words of a
// command template.
func templateStart(span string) bool {
	words := strings.Fields(span)
	for _, tpl := range runbook.CommandTemplates {
		t := strings.Fields(tpl)
		if len(t) >= len(words) && slices.Equal(t[:len(words)], words) {
			return true
		}
	}
	return false
}

// opensFence reports whether a trimmed line opens a fenced block, with the
// marker and the info string.
func opensFence(trimmed string) (marker, info string, ok bool) {
	for _, ch := range []string{"`", "~"} {
		n := 0
		for n < len(trimmed) && trimmed[n:n+1] == ch {
			n++
		}
		if n >= 3 {
			info = strings.TrimSpace(trimmed[n:])
			if ch == "`" && strings.Contains(info, "`") {
				return "", "", false // inline code, not a fence
			}
			return strings.Repeat(ch, n), info, true
		}
	}
	return "", "", false
}

func closesFence(trimmed, marker string) bool {
	return strings.HasPrefix(trimmed, marker) && strings.Trim(trimmed, marker[:1]) == ""
}

// isShell is true for every fence except one tagged with a language that is
// data and not commands (hcl, json, yaml, text, mermaid). A fence tagged
// powershell, fish or anything else is checked as shell, so a command cannot be
// hidden from the check by the name of its language; the runbook package emits
// only sh, so such a command fails it.
func isShell(info string) bool {
	switch strings.ToLower(strings.Fields(info + " x")[0]) {
	case "hcl", "terraform", "tf", "json", "yaml", "yml", "text", "txt", "mermaid":
		return false
	}
	return true
}

// codeSpans returns the inline code spans of a line and the line with them
// blanked out.
func codeSpans(line string) (spans []string, rest string) {
	var b strings.Builder
	for i := 0; i < len(line); {
		if line[i] != '`' {
			b.WriteByte(line[i])
			i++
			continue
		}
		n := 0
		for i+n < len(line) && line[i+n] == '`' {
			n++
		}
		end := -1
		for j := i + n; j < len(line); j++ {
			if line[j] != '`' {
				continue
			}
			m := 0
			for j+m < len(line) && line[j+m] == '`' {
				m++
			}
			if m == n {
				end = j
				break
			}
			j += m - 1
		}
		if end < 0 {
			b.WriteString(line[i : i+n])
			i += n
			continue
		}
		spans = append(spans, strings.TrimSpace(line[i+n:end]))
		b.WriteString(" ")
		i = end + n
	}
	return spans, b.String()
}
