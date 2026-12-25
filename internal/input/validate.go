// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Everything this package reads comes from a repository a pull request can
// change: *.tf files, the inventory and graph files. A value that reaches a
// document or a command must be of a known shape, so a name cannot carry
// Markdown, HTML or shell syntax into the output. A value that is not is an
// error that names where it was read, never a value that is quietly changed.
var (
	// identRE is Terraform's identifier grammar for resource types and names,
	// module names and data sources.
	identRE = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)
	// envRE is what an environment name must look like: it is a directory name
	// under the output directory.
	envRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$`)
	// placeRE is a region, account, subscription or project as the cloud names it.
	placeRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.:@%+=,/-]{0,127}$`)
	// addressRE is a Terraform address: module calls and a resource, each name
	// optionally indexed by a number or a plain quoted key.
	addressRE = regexp.MustCompile(`^(?:module\.` + nameRE + indexRE + `\.)*(?:module\.` + nameRE + indexRE + `|[A-Za-z][A-Za-z0-9]*_[A-Za-z0-9_]*\.` + nameRE + indexRE + `)$`)
	nameRE    = `[A-Za-z_][A-Za-z0-9_-]*`
	indexRE   = `(?:\[(?:[0-9]+|"[A-Za-z0-9_.:/@+=,~ -]{0,128}")\])?`
	// segmentRE is one element of a repository path.
	segmentRE = regexp.MustCompile(`^[A-Za-z0-9._@%+=:,~ -]+$`)
	// versionRE is a module version or constraint such as "~> 5.1, < 6".
	versionRE = regexp.MustCompile(`^[0-9A-Za-z.+*,=<>~! -]{1,128}$`)
	// sourceRE is a module source: a path, a registry address or a git URL.
	sourceRE = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./~?&#-]{1,512}$`)
)

const maxTextRunes = 512

// validIdent reports whether s is a Terraform identifier.
func validIdent(s string) bool { return identRE.MatchString(s) }

// validRelPath reports whether p is a clean, relative, forward-slash path
// inside the repository whose elements use only ordinary file name characters.
func validRelPath(p string) bool {
	if p == "." {
		return true
	}
	if p == "" || path.IsAbs(p) || path.Clean(p) != p || p == ".." || strings.HasPrefix(p, "../") {
		return false
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == "." || seg == ".." || !segmentRE.MatchString(seg) || seg != strings.TrimSpace(seg) {
			return false
		}
	}
	return true
}

// validText reports whether s is printable text of a sane length: for free text
// such as ids and tags, which the output escapes.
func validText(s string) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxTextRunes {
		return false
	}
	for _, r := range s {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}

// checker collects the first problem found in one JSON file.
type checker struct {
	file string
	err  error
}

func (c *checker) check(field, v string, ok func(string) bool, what string) {
	if c.err != nil || ok(v) {
		return
	}
	c.err = fmt.Errorf("%s: %s %q is not %s", c.file, field, v, what)
}

func matches(re *regexp.Regexp) func(string) bool {
	return func(s string) bool { return re.MatchString(s) }
}

// optional applies a check only to a value that is present.
func (c *checker) optional(field, v string, ok func(string) bool, what string) {
	if v != "" {
		c.check(field, v, ok, what)
	}
}

// readGraph reads and checks a graph/v1 file.
func readGraph(file string, g *graphDoc) error {
	if err := readValidated(file, "graph", g); err != nil {
		return err
	}
	return validateGraph(file, g)
}

// readInventory reads and checks an inventory/v1 file.
func readInventory(file string, inv *inventoryDoc) error {
	if err := readValidated(file, "inventory", inv); err != nil {
		return err
	}
	return validateInventory(file, inv)
}

// validateGraph checks the fields of graph/v1 the estate reads.
func validateGraph(file string, g *graphDoc) error {
	c := &checker{file: file}
	plain := g.Redac.Addresses == "" || g.Redac.Addresses == "plain"
	for i, n := range g.Nodes {
		at := func(f string) string { return fmt.Sprintf("nodes[%d].%s", i, f) }
		c.optional(at("type"), n.Type, validIdent, "a Terraform identifier")
		c.optional(at("id"), n.ID, validText, "printable text")
		c.optional(at("account"), n.Account, matches(placeRE), "an account, subscription or project id")
		c.optional(at("region"), n.Region, matches(placeRE), "a region name")
		c.optional(at("environment"), n.Environment, matches(envRE), "an environment name")
		if plain {
			c.optional(at("address"), n.Address, matches(addressRE), "a Terraform address")
		}
		c.optional(at("root"), n.Root, validRelPath, "a clean relative path")
	}
	return c.err
}

// validateInventory checks the fields of inventory/v1 the estate reads.
func validateInventory(file string, inv *inventoryDoc) error {
	c := &checker{file: file}
	for i, r := range inv.Resources {
		at := func(f string) string { return fmt.Sprintf("resources[%d].%s", i, f) }
		c.optional(at("type"), r.Type, validIdent, "a Terraform identifier")
		c.optional(at("id"), r.ID, validText, "printable text")
		c.optional(at("account"), r.Account, matches(placeRE), "an account, subscription or project id")
		c.optional(at("region"), r.Region, matches(placeRE), "a region name")
		c.optional(at("team"), r.Team, validText, "printable text")
		c.optional(at("team_hint"), r.TeamHint, validText, "printable text")
		for _, k := range slices.Sorted(maps.Keys(r.Tags)) {
			c.check(at("tags key"), k, validText, "printable text")
			c.optional(at("tags["+k+"]"), r.Tags[k], validText, "printable text")
		}
	}
	return c.err
}

// plain returns s with every control or non-printable rune written as an
// escape (\n, \x1b, \u202e). Paths and parse messages come from the scanned
// repository and end up in logs, where a newline could forge a line, such as a
// GitHub Actions "::" workflow command, and a control character could rewrite
// the terminal. Ordinary spaces and printable text are kept.
func plain(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == ' ' || unicode.IsPrint(r) {
			b.WriteRune(r)
			continue
		}
		q := strconv.QuoteRune(r)
		b.WriteString(q[1 : len(q)-1])
	}
	return b.String()
}
