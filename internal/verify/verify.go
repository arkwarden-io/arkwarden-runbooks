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
	var shell bool
	for i, raw := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		n := i + 1
		trimmed := strings.TrimSpace(raw)
		if fence != "" {
			if closesFence(trimmed, fence) {
				fence = ""
				continue
			}
			if shell {
				c.command(n, trimmed)
			}
			continue
		}
		if marker, info, ok := opensFence(trimmed); ok {
			fence, shell = marker, isShell(info)
			continue
		}
		c.prose(n, raw)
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

// isShell is true for shell fences and for fences without a language. A fence
// tagged with another language (hcl, json, text) is left alone.
func isShell(info string) bool {
	lang := strings.ToLower(strings.Fields(info + " x")[0])
	switch lang {
	case "x", "sh", "bash", "shell", "zsh", "console", "shell-session", "terminal":
		return true
	}
	return false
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
