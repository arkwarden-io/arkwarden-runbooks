// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// Package facts reads arkwarden-runbooks.yaml, the file in which a team writes
// what no scan of the code can find: owners, contacts, recovery targets,
// vendors and test dates. The team owns the file; the tool never changes it.
//
// The schema is closed, so a typing mistake cannot hide a fact, and a value
// that looks like a credential is refused: the values are copied into
// documents that are committed to the repository.
package facts

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"time"
)

// Name is the facts file, at the root of the repository.
const Name = "arkwarden-runbooks.yaml"

// NotRecorded is what a document prints where a fact is missing.
const NotRecorded = "Not recorded"

// maxSize bounds the file; a team's facts are a few pages.
const maxSize = 1 << 20

// File is the whole facts file.
type File struct {
	Environments map[string]*Environment
}

// Environment is what the team wrote about one environment. An empty field is a
// fact that is not recorded.
type Environment struct {
	Line         int // line of the environment's name in the file
	Purpose      string
	Owner        string
	SupportHours string
	Escalation   []Contact
	Review       Review
	Recovery     map[string]Recovery  // by Terraform address
	Critical     []Critical           // in the order written
	Vendors      []Vendor             // in the order written
	Procedures   map[string]Procedure // by procedure id
	Maintenance  map[string]string    // interval, such as 90d, by maintenance task id
	Access       Access
	Teams        []Contact // other teams, by the name the inventory gives them
	Decisions    string    // where the decision records are
}

// Contact is someone to reach, and how. It is never a credential.
type Contact struct{ Name, Contact string }

// Review is when the documents were last reviewed and how often they should be.
type Review struct{ Last, Every string }

// Recovery is the targets of one resource and its last recovery test.
type Recovery struct {
	Line                       int
	RTO, RPO, LastTest, Result string
}

// Critical is the address of a resource the service cannot do without.
type Critical struct {
	Line    int
	Address string
}

// Vendor is an external service and how to get support for it.
type Vendor struct{ Name, Support, Renews string }

// Procedure is what the team knows about one of the runbooks.
type Procedure struct {
	Line                               int
	LastTest, Result, ExpectedDuration string
}

// Access is how access is asked for and the accounts for an emergency.
type Access struct {
	Request   string
	Emergency []Contact
}

// TeamContact is how to reach another team, or "". A nil Environment knows none.
func (e *Environment) TeamContact(team string) string {
	if e != nil {
		for _, t := range e.Teams {
			if strings.EqualFold(t.Name, team) {
				return t.Contact
			}
		}
	}
	return ""
}

// Environment returns the facts of one environment, or nil. A nil File has none.
func (f *File) Environment(name string) *Environment {
	if f == nil {
		return nil
	}
	return f.Environments[name]
}

// Load reads the facts file of the repository. A repository without one is
// (nil, nil). The file is read through an os.Root, so a link cannot lead the
// read out of the repository.
func Load(repo string) (*File, error) {
	root, err := os.OpenRoot(repo)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	f, err := root.Open(Name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("%s: %w", Name, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxSize+1))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", Name, err)
	}
	if len(data) > maxSize {
		return nil, fmt.Errorf("%s: larger than %d bytes", Name, maxSize)
	}
	return Parse(data)
}

// Due returns the date the next review is due, "" when the last date or the
// interval is not recorded, and whether that day has passed.
func (r Review) Due(today time.Time) (string, bool) {
	last, err := time.Parse(time.DateOnly, r.Last)
	if err != nil {
		return "", false
	}
	m := intervalRE.FindStringSubmatch(r.Every)
	if m == nil {
		return "", false
	}
	n := atoi(m[1])
	var due time.Time
	switch m[2] {
	case "d":
		due = last.AddDate(0, 0, n)
	case "w":
		due = last.AddDate(0, 0, 7*n)
	case "mo":
		due = last.AddDate(0, n, 0)
	case "y":
		due = last.AddDate(n, 0, 0)
	}
	d := due.Format(time.DateOnly)
	return d, today.Format(time.DateOnly) > d
}
