// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package facts

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"
)

var (
	intervalRE = regexp.MustCompile(`^([1-9][0-9]{0,3})(d|w|mo|y)$`)
	durationRE = regexp.MustCompile(`^([1-9][0-9]{0,5}[smhdw])+$|^0[smh]?$`)
	idRE       = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
)

func atoi(s string) int {
	n, _ := strconv.Atoi(s) // only digits reach it
	return n
}

// parser walks the YAML nodes, so every complaint can name its line. A
// complaint never repeats a value: it may be the thing that must not be
// printed.
type parser struct{ errs []error }

func (p *parser) failf(line int, format string, args ...any) {
	p.errs = append(p.errs, fmt.Errorf("%s:%d: "+format, append([]any{Name, line}, args...)...))
}

// Parse reads the facts file from its bytes.
func Parse(data []byte) (*File, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	switch err := dec.Decode(&doc); {
	case errors.Is(err, io.EOF):
		return &File{Environments: map[string]*Environment{}}, nil
	case err != nil:
		return nil, syntaxError(err)
	}
	var more yaml.Node
	if err := dec.Decode(&more); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s:%d: the file must hold one YAML document", Name, max(more.Line, 1))
	}
	p := &parser{}
	f := &File{Environments: map[string]*Environment{}}
	if len(doc.Content) == 1 {
		p.fields(doc.Content[0], "the file", map[string]func(*yaml.Node){
			"environments": func(n *yaml.Node) {
				p.entries(n, "environments", func(k, v *yaml.Node) {
					e := p.environment(v, "environments."+k.Value)
					e.Line = k.Line
					f.Environments[k.Value] = e
				})
			},
		})
	}
	if len(p.errs) > 0 {
		return nil, errors.Join(p.errs...)
	}
	return f, nil
}

var yamlLineRE = regexp.MustCompile(`line (\d+)`)

// syntaxError reports only the line: the parser's message can quote the file.
func syntaxError(err error) error {
	line := 1
	if m := yamlLineRE.FindStringSubmatch(err.Error()); m != nil {
		line = atoi(m[1])
	}
	return fmt.Errorf("%s:%d: not valid YAML", Name, line)
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}

// entries calls fn for each key of a mapping. An empty value is an empty one.
func (p *parser) entries(n *yaml.Node, at string, fn func(k, v *yaml.Node)) {
	switch {
	case n.Kind == yaml.AliasNode:
		p.failf(n.Line, "%s uses an alias; aliases are not read", at)
		return
	case isNull(n):
		return
	case n.Kind != yaml.MappingNode:
		p.failf(n.Line, "%s must be a mapping", at)
		return
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(n.Content); i += 2 {
		k, v := n.Content[i], n.Content[i+1]
		switch {
		case k.Kind != yaml.ScalarNode:
			p.failf(k.Line, "a key in %s is not a single word", at)
		case !p.clean(k, "a key in "+at):
		case seen[k.Value]:
			p.failf(k.Line, "key %q is given twice in %s", k.Value, at)
		default:
			seen[k.Value] = true
			fn(k, v)
		}
	}
}

// fields is entries for a mapping whose keys are fixed.
func (p *parser) fields(n *yaml.Node, at string, fields map[string]func(v *yaml.Node)) {
	p.entries(n, at, func(k, v *yaml.Node) {
		if fn, ok := fields[k.Value]; ok {
			fn(v)
			return
		}
		keys := make([]string, 0, len(fields))
		for key := range fields {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		p.failf(k.Line, "unknown key %q in %s; the keys are %s", k.Value, at, strings.Join(keys, ", "))
	})
}

func (p *parser) items(n *yaml.Node, at string, fn func(v *yaml.Node)) {
	switch {
	case n.Kind == yaml.AliasNode:
		p.failf(n.Line, "%s uses an alias; aliases are not read", at)
	case isNull(n):
	case n.Kind != yaml.SequenceNode:
		p.failf(n.Line, "%s must be a list", at)
	default:
		for _, v := range n.Content {
			fn(v)
		}
	}
}

// clean checks a scalar that may be printed in a document.
func (p *parser) clean(n *yaml.Node, at string) bool {
	switch {
	case looksLikeCredential(n.Value):
		p.failf(n.Line, "%s looks like a credential; the documents are committed, so say where it is kept instead", at)
	case strings.ContainsRune(n.Value, '`') || strings.Contains(n.Value, "](") ||
		strings.ContainsFunc(n.Value, func(r rune) bool { return unicode.IsControl(r) && !unicode.IsSpace(r) }):
		p.failf(n.Line, "%s must be plain text: no backticks, Markdown links or control characters", at)
	default:
		return true
	}
	return false
}

// text reads one value as a single line; an empty one is "".
func (p *parser) text(dst *string, at string) func(*yaml.Node) {
	return func(n *yaml.Node) {
		switch {
		case n.Kind == yaml.AliasNode:
			p.failf(n.Line, "%s uses an alias; aliases are not read", at)
		case n.Kind != yaml.ScalarNode:
			p.failf(n.Line, "%s must be a single value", at)
		case !isNull(n) && p.clean(n, at):
			*dst = strings.Join(strings.Fields(n.Value), " ")
		}
	}
}

// matching is text that must also have a form.
func (p *parser) matching(dst *string, at, form string, ok func(string) bool) func(*yaml.Node) {
	return func(n *yaml.Node) {
		var s string
		p.text(&s, at)(n)
		switch {
		case s == "":
		case !ok(s):
			p.failf(n.Line, "%s must be %s", at, form)
		default:
			*dst = s
		}
	}
}

func (p *parser) date(dst *string, at string) func(*yaml.Node) {
	return p.matching(dst, at, "a date such as 2026-12-01", func(s string) bool {
		_, err := time.Parse(time.DateOnly, s)
		return err == nil
	})
}

func (p *parser) interval(dst *string, at string) func(*yaml.Node) {
	return p.matching(dst, at, "an interval such as 90d, 2w, 6mo or 1y", intervalRE.MatchString)
}

func (p *parser) duration(dst *string, at string) func(*yaml.Node) {
	return p.matching(dst, at, "a time such as 4h, 15m or 1h30m", durationRE.MatchString)
}

func (p *parser) result(dst *string, at string) func(*yaml.Node) {
	return p.matching(dst, at, "passed, failed or partial", func(s string) bool {
		return s == "passed" || s == "failed" || s == "partial"
	})
}

func (p *parser) contacts(dst *[]Contact, at string) func(*yaml.Node) {
	return func(n *yaml.Node) {
		p.items(n, at, func(v *yaml.Node) {
			var c Contact
			p.fields(v, at, map[string]func(*yaml.Node){
				"name":    p.text(&c.Name, at+".name"),
				"contact": p.text(&c.Contact, at+".contact"),
			})
			if c != (Contact{}) {
				*dst = append(*dst, c)
			}
		})
	}
}

func (p *parser) environment(n *yaml.Node, at string) *Environment {
	e := &Environment{
		Recovery: map[string]Recovery{}, Procedures: map[string]Procedure{}, Maintenance: map[string]string{},
	}
	p.fields(n, at, map[string]func(*yaml.Node){
		"purpose":       p.text(&e.Purpose, at+".purpose"),
		"owner":         p.text(&e.Owner, at+".owner"),
		"support_hours": p.text(&e.SupportHours, at+".support_hours"),
		"decisions":     p.text(&e.Decisions, at+".decisions"),
		"escalation":    p.contacts(&e.Escalation, at+".escalation"),
		"teams":         p.contacts(&e.Teams, at+".teams"),
		"review": func(v *yaml.Node) {
			p.fields(v, at+".review", map[string]func(*yaml.Node){
				"last":  p.date(&e.Review.Last, at+".review.last"),
				"every": p.interval(&e.Review.Every, at+".review.every"),
			})
		},
		"recovery":   func(v *yaml.Node) { p.recovery(e, v, at+".recovery") },
		"critical":   func(v *yaml.Node) { p.critical(e, v, at+".critical") },
		"vendors":    func(v *yaml.Node) { p.vendors(e, v, at+".vendors") },
		"procedures": func(v *yaml.Node) { p.procedures(e, v, at+".procedures") },
		"maintenance": func(v *yaml.Node) {
			p.entries(v, at+".maintenance", func(k, v *yaml.Node) {
				if !idRE.MatchString(k.Value) {
					p.failf(k.Line, "%s.maintenance: a task id is lower-case words joined by hyphens", at)
					return
				}
				var every string
				p.interval(&every, at+".maintenance."+k.Value)(v)
				if every != "" {
					e.Maintenance[k.Value] = every
				}
			})
		},
		"access": func(v *yaml.Node) {
			p.fields(v, at+".access", map[string]func(*yaml.Node){
				"request":   p.text(&e.Access.Request, at+".access.request"),
				"emergency": p.contacts(&e.Access.Emergency, at+".access.emergency"),
			})
		},
	})
	return e
}

func (p *parser) recovery(e *Environment, n *yaml.Node, at string) {
	p.entries(n, at, func(k, v *yaml.Node) {
		r, at := Recovery{Line: k.Line}, at+"."+k.Value
		p.fields(v, at, map[string]func(*yaml.Node){
			"rto":       p.duration(&r.RTO, at+".rto"),
			"rpo":       p.duration(&r.RPO, at+".rpo"),
			"last_test": p.date(&r.LastTest, at+".last_test"),
			"result":    p.result(&r.Result, at+".result"),
		})
		e.Recovery[k.Value] = r
	})
}

func (p *parser) procedures(e *Environment, n *yaml.Node, at string) {
	p.entries(n, at, func(k, v *yaml.Node) {
		if !idRE.MatchString(k.Value) {
			p.failf(k.Line, "%s: a procedure id is lower-case words joined by hyphens", at)
			return
		}
		r, at := Procedure{Line: k.Line}, at+"."+k.Value
		p.fields(v, at, map[string]func(*yaml.Node){
			"last_test":         p.date(&r.LastTest, at+".last_test"),
			"result":            p.result(&r.Result, at+".result"),
			"expected_duration": p.duration(&r.ExpectedDuration, at+".expected_duration"),
		})
		e.Procedures[k.Value] = r
	})
}

func (p *parser) critical(e *Environment, n *yaml.Node, at string) {
	p.items(n, at, func(v *yaml.Node) {
		var a string
		p.text(&a, at)(v)
		if a != "" {
			e.Critical = append(e.Critical, Critical{Line: v.Line, Address: a})
		}
	})
}

func (p *parser) vendors(e *Environment, n *yaml.Node, at string) {
	p.items(n, at, func(v *yaml.Node) {
		var x Vendor
		p.fields(v, at, map[string]func(*yaml.Node){
			"name":    p.text(&x.Name, at+".name"),
			"support": p.text(&x.Support, at+".support"),
			"renews":  p.date(&x.Renews, at+".renews"),
		})
		if x != (Vendor{}) {
			e.Vendors = append(e.Vendors, x)
		}
	})
}
