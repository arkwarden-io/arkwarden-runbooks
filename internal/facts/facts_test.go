// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package facts

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const full = `environments:
  production:
    purpose: Payments ledger for the UK business
    owner: payments-platform
    support_hours: Mon to Fri, 08:00 to 18:00
    escalation:
      - { name: On-call engineer, contact: "https://example.com/oncall" }
    review: { last: 2026-12-01, every: 90d }
    recovery:
      module.database.aws_db_instance.this: { rto: 4h, rpo: 15m, last_test: 2026-11-10, result: passed }
    critical: [aws_ecs_service.api]
    vendors:
      - { name: Example Payments, support: "https://example.com/support", renews: 2027-06-30 }
    procedures:
      db-restore: { last_test: 2026-11-10, result: partial, expected_duration: 1h30m }
    maintenance:
      certificate-review: 6mo
    access:
      request: Raise a ticket in the platform queue
      emergency:
        - { name: Break-glass account, contact: Held by the head of platform }
    decisions: docs/adr
`

func TestParse(t *testing.T) {
	f, err := Parse([]byte(full))
	if err != nil {
		t.Fatal(err)
	}
	e := f.Environment("production")
	if e == nil {
		t.Fatal("no production environment")
	}
	r := e.Recovery["module.database.aws_db_instance.this"]
	if e.Owner != "payments-platform" || r.RTO != "4h" || r.LastTest != "2026-11-10" || r.Line != 10 ||
		e.Maintenance["certificate-review"] != "6mo" || e.Procedures["db-restore"].ExpectedDuration != "1h30m" ||
		e.Access.Emergency[0].Name != "Break-glass account" || e.Vendors[0].Renews != "2027-06-30" ||
		e.Critical[0].Address != "aws_ecs_service.api" || e.Review.Every != "90d" {
		t.Errorf("parsed %+v", e)
	}
	if f.Environment("staging") != nil {
		t.Error("staging is not in the file")
	}
	var none *File
	if none.Environment("production") != nil {
		t.Error("no file has no environments")
	}
}

func TestParseEmptyAnswers(t *testing.T) {
	for _, src := range []string{"", "# only a comment\n", "environments:\n", "environments:\n  dev:\n    purpose:\n    escalation: []\n    review: { last: , every: }\n    recovery:\n      aws_s3_bucket.a: { rto: , rpo: , last_test: , result: }\n    vendors:\n      - { name: , support: , renews: }\n    access:\n"} {
		f, err := Parse([]byte(src))
		if err != nil {
			t.Fatalf("%q: %v", src, err)
		}
		if e := f.Environment("dev"); e != nil && (e.Purpose != "" || len(e.Vendors) != 0) {
			t.Errorf("%q: %+v", src, e)
		}
	}
}

func TestParseRefuses(t *testing.T) {
	for _, c := range []struct{ name, src, want string }{
		{"unknown top key", "environment: {}\n", "arkwarden-runbooks.yaml:1: unknown key \"environment\""},
		{"unknown key", "environments:\n  p:\n    ownr: x\n", ":3: unknown key \"ownr\""},
		{"duplicate key", "environments:\n  p:\n    owner: a\n    owner: b\n", ":4: key \"owner\" is given twice"},
		{"wrong type", "environments:\n  p:\n    owner: [a]\n", ":3: environments.p.owner must be a single value"},
		{"list for map", "environments:\n  - p\n", ":2: environments must be a mapping"},
		{"bad date", "environments:\n  p:\n    review: { last: 1/12/2026 }\n", ":3: environments.p.review.last must be a date"},
		{"bad interval", "environments:\n  p:\n    review: { every: 3m }\n", "such as 90d"},
		{"bad target", "environments:\n  p:\n    recovery:\n      a.b: { rto: soon }\n", "such as 4h"},
		{"bad result", "environments:\n  p:\n    procedures:\n      db-restore: { result: ok }\n", "passed, failed or partial"},
		{"bad task id", "environments:\n  p:\n    maintenance:\n      Cert Review: 90d\n", "lower-case words"},
		{"backtick", "environments:\n  p:\n    owner: \"a `b`\"\n", "plain text"},
		{"markdown link", "environments:\n  p:\n    owner: \"[a](b)\"\n", "plain text"},
		{"alias", "environments:\n  p: &p {}\n  q: *p\n", "aliases"},
		{"two documents", "environments: {}\n---\nenvironments: {}\n", "one YAML document"},
		{"not yaml", "environments: [\n", "arkwarden-runbooks.yaml:"},
	} {
		_, err := Parse([]byte(c.src))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want it to hold %q", c.name, err, c.want)
		}
	}
}

func TestParseRefusesCredentials(t *testing.T) {
	// Built from pieces so that no scanner reads this file as holding a secret.
	for name, secret := range map[string]string{
		"aws key id":     "AKIA" + "ABCDEFGHIJKLMNOP",
		"aws secret":     "wJalrXUtnFEMI/K7MDENG/" + "bPxRfiCYEXAMPLEKEY",
		"private key":    "-----BEGIN RSA " + "PRIVATE KEY-----",
		"github":         "ghp_" + strings.Repeat("a1B2", 9),
		"slack hook":     "https://hooks.slack.com/" + "services/T000/B000/XXXX",
		"url password":   "https://admin:" + "hunter2@example.com/x",
		"url token":      "https://example.com/x?token=" + "abc123",
		"assignment":     "password: " + "hunter2",
		"jwt":            "eyJhbGciOiJIUzI1NiJ9." + "eyJzdWIiOiIxIn0.c2ln",
		"google api key": "AIza" + strings.Repeat("a1B2c", 7),
		"long random":    "Q2" + strings.Repeat("aZ9x", 9),
	} {
		src := "environments:\n  p:\n    purpose: '" + secret + "'\n"
		_, err := Parse([]byte(src))
		if err == nil || !strings.Contains(err.Error(), ":3: ") || !strings.Contains(err.Error(), "credential") {
			t.Errorf("%s: error %v, want a credential refused on line 3", name, err)
		}
		if err != nil && strings.Contains(err.Error(), secret) {
			t.Errorf("%s: the error repeats the value", name)
		}
		if _, err := Parse([]byte("environments:\n  p:\n    '" + secret + "': x\n")); err == nil || strings.Contains(err.Error(), secret) {
			t.Errorf("%s: as a key: %v", name, err)
		}
	}
}

func TestParseAcceptsOrdinaryText(t *testing.T) {
	for _, v := range []string{
		"https://wiki.example.com/spaces/OPS/pages/123456789/Payments-Ledger-Runbook-2026",
		"https://example.pagerduty.com/schedules/PABC123",
		"Passwords are kept in the vault; ask the platform team",
		"oncall@example.com, +44 20 7946 0000",
		"module.database.aws_db_instance.this",
	} {
		if _, err := Parse([]byte("environments:\n  p:\n    purpose: '" + v + "'\n")); err != nil {
			t.Errorf("%q: %v", v, err)
		}
	}
}

func TestDue(t *testing.T) {
	today := time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		last, every, want string
		overdue           bool
	}{
		{"2026-09-26", "90d", "2026-12-25", false},
		{"2026-09-25", "90d", "2026-12-24", true},
		{"2026-06-01", "6mo", "2026-12-01", true},
		{"2026-12-01", "2w", "2026-12-15", true},
		{"2025-12-31", "1y", "2026-12-31", false},
		{"", "90d", "", false},
		{"2026-01-01", "", "", false},
	} {
		due, overdue := Review{Last: c.last, Every: c.every}.Due(today)
		if due != c.want || overdue != c.overdue {
			t.Errorf("%s + %s: %q %v, want %q %v", c.last, c.every, due, overdue, c.want, c.overdue)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if f, err := Load(dir); f != nil || err != nil {
		t.Fatalf("no file: %v %v", f, err)
	}
	if err := os.WriteFile(filepath.Join(dir, Name), []byte(full), 0o600); err != nil {
		t.Fatal(err)
	}
	if f, err := Load(dir); err != nil || f.Environment("production") == nil {
		t.Fatalf("%v %v", f, err)
	}
	outside := filepath.Join(t.TempDir(), "f.yaml")
	if err := os.WriteFile(outside, []byte(full), 0o600); err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(other, Name)); err != nil {
		t.Skip(err)
	}
	if _, err := Load(other); err == nil {
		t.Error("a link out of the repository was followed")
	}
}
