// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// Owner tags and team names that look like a credential are not copied into any
// document. Module sources are cleaned when they are read (see internal/input).
func TestCredentialsAreNotCopiedFromOwnerTags(t *testing.T) {
	const marker = "DUMMYMARKER"
	env := estate.Environment{
		Name: "prod", Roots: []string{"."},
		Resources: []estate.Resource{{
			Address: "aws_s3_bucket.a", Type: "aws_s3_bucket", Root: ".", File: "main.tf", Line: 9,
			Tags: map[string]string{"contact": "slack https://hooks.slack.com/services/T000/B000/" + marker + "4", "owner": "payments"},
		}},
		Others: []estate.Other{{Type: "aws_sqs_queue", Name: "q", Held: estate.HeldTeam, Team: "password=" + marker + "5"}},
	}
	var b bytes.Buffer
	if err := Overview(&b, &estate.Estate{}, env); err != nil {
		t.Fatal(err)
	}
	if err := Catalogue(&b, &estate.Estate{}, env); err != nil {
		t.Fatal(err)
	}
	doc := b.String()
	if strings.Contains(doc, marker) {
		t.Errorf("a credential reached a document:\n%s", doc)
	}
	for _, want := range []string{"owner=payments", "`contact=`(not shown"} {
		if !strings.Contains(doc, want) {
			t.Errorf("the documents lack %q:\n%s", want, doc)
		}
	}
}
