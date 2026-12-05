// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"net/url"
	"path"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// codeRoot is the relative path from <out>/<env>/ back to the repository
// root, assuming <out> is docs/arkwarden.
const codeRoot = "../../../"

const maxListed = 5

func plural(n int, noun string) string {
	if n == 1 {
		return fmt.Sprintf("%d %s", n, noun)
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func ucfirst(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// inline formats s as a Markdown code span, widening the fence when s holds
// backticks.
func inline(s string) string {
	s = oneLine(s)
	longest, run := 0, 0
	for _, c := range s {
		if c == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	if longest == 0 {
		return "`" + s + "`"
	}
	fence := strings.Repeat("`", longest+1)
	return fence + " " + s + " " + fence
}

// cellCode is inline for a table cell: pipes are escaped.
func cellCode(s string) string {
	return inline(strings.ReplaceAll(s, "|", `\|`))
}

var cellEscaper = strings.NewReplacer(
	`\`, `\\`, "`", "\\`", "|", `\|`, "<", "&lt;", ">", "&gt;", "*", `\*`, "[", `\[`, "]", `\]`,
)

// esc escapes s for use as plain text in a table cell.
func esc(s string) string {
	return cellEscaper.Replace(oneLine(s))
}

// dash is the table cell for a missing value.
func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// joinList joins already formatted items as "a, b and c", showing at most
// maxListed and counting the rest.
func joinList(items []string) string {
	if len(items) > maxListed {
		extra := len(items) - maxListed
		items = append(append([]string{}, items[:maxListed]...), fmt.Sprintf("%d more", extra))
	}
	switch len(items) {
	case 0:
		return ""
	case 1:
		return items[0]
	}
	return strings.Join(items[:len(items)-1], ", ") + " and " + items[len(items)-1]
}

func codes(ss []string) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = inline(s)
	}
	return out
}

// fileHref is the link from <out>/<env>/ to a file, and to a line when known.
func fileHref(file string, line int) string {
	p := path.Clean(strings.ReplaceAll(file, `\`, "/"))
	p = (&url.URL{Path: p}).EscapedPath()
	p = strings.NewReplacer("(", "%28", ")", "%29").Replace(p)
	if line > 0 {
		return fmt.Sprintf("%s%s#L%d", codeRoot, p, line)
	}
	return codeRoot + p
}

// fileLink is a Markdown link to file:line, or "-" when the file is unknown.
func fileLink(file string, line int) string {
	if file == "" {
		return "-"
	}
	text := file
	if line > 0 {
		text = fmt.Sprintf("%s:%d", file, line)
	}
	return fmt.Sprintf("[%s](%s)", cellCode(text), fileHref(file, line))
}

func normRoot(r string) string {
	if r == "" || r == "." {
		return "."
	}
	return path.Clean(r)
}

// rootRef names a root directory in prose.
func rootRef(r string) string {
	if normRoot(r) == "." {
		return "the repository root"
	}
	return inline(r)
}

func cloudName(cloud string) string {
	switch strings.ToLower(cloud) {
	case "aws":
		return "AWS"
	case "azure":
		return "Azure"
	case "google", "gcp":
		return "Google Cloud"
	}
	return cloud
}

// accountNoun is what the cloud calls the billing and isolation boundary.
func accountNoun(cloud string) string {
	switch strings.ToLower(cloud) {
	case "azure":
		return "subscription"
	case "google", "gcp":
		return "project"
	}
	return "account"
}

func sortedResources(env estate.Environment) []estate.Resource {
	rs := append([]estate.Resource{}, env.Resources...)
	sort.SliceStable(rs, func(i, j int) bool {
		if rs[i].Address != rs[j].Address {
			return rs[i].Address < rs[j].Address
		}
		return rs[i].Type < rs[j].Type
	})
	return rs
}

func sortedModules(env estate.Environment) []estate.Module {
	ms := append([]estate.Module{}, env.Modules...)
	sort.SliceStable(ms, func(i, j int) bool { return ms[i].Address < ms[j].Address })
	return ms
}

type counted struct {
	Name  string
	Count int
}

// tally counts the values, most frequent first, then by name.
func tally(vals []string) []counted {
	m := map[string]int{}
	for _, v := range vals {
		m[v]++
	}
	out := make([]counted, 0, len(m))
	for k, n := range m {
		out = append(out, counted{k, n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func names(cs []counted) []string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Name
	}
	return out
}

// groupByArea returns the resources per area and the areas present in order.
func groupByArea(rs []estate.Resource) (map[string][]estate.Resource, []string) {
	by := map[string][]estate.Resource{}
	for _, r := range rs {
		a := areaOf(r.Type)
		by[a] = append(by[a], r)
	}
	areas := make([]string, 0, len(by))
	for a := range by {
		areas = append(areas, a)
	}
	sort.Slice(areas, func(i, j int) bool {
		ri, rj := areaRank(areas[i]), areaRank(areas[j])
		if ri != rj {
			return ri < rj
		}
		return areas[i] < areas[j]
	})
	return by, areas
}

func anchor(heading string) string {
	return strings.ReplaceAll(strings.ToLower(heading), " ", "-")
}
