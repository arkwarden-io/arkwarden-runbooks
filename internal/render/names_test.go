// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"bytes"
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

func namesEstate() *estate.Estate {
	r := func(addr, typ string, line int, n estate.Names) estate.Resource {
		return estate.Resource{
			Address: addr, Type: typ, Provider: "aws", File: "main.tf", Line: line, Root: ".",
			Account: "111122223333", Region: "eu-west-1", Names: n,
		}
	}
	bucket := r("aws_s3_bucket.assets", "aws_s3_bucket", 1, estate.Names{Cloud: "shop-old", Code: "shop-new", GraphAt: "aws_s3_bucket.files"})
	bucket.Earlier = []string{"aws_s3_bucket.files"}
	db := r("aws_db_instance.main", "aws_db_instance", 2, estate.Names{Cloud: "shop", Code: "shop2"})
	queue := r("aws_sqs_queue.shared", "aws_sqs_queue", 3, estate.Names{SetBy: []string{"var.name"}})
	queue.Held = estate.HeldUnclear
	env := estate.Environment{
		Name:      "prod",
		Resources: []estate.Resource{db, bucket, queue, r("aws_kms_key.k", "aws_kms_key", 4, estate.Names{})},
		Edges: []estate.Edge{
			{From: "aws_s3_bucket.assets", To: "aws_kms_key.k"},
			{From: "aws_db_instance.main", To: "aws_kms_key.k"},
			{From: "aws_sqs_queue.shared", To: "aws_kms_key.k"},
			{From: "module.a", To: "aws_kms_key.k"},
			{From: "module.b", To: "aws_kms_key.k"},
			{From: "module.c", To: "aws_kms_key.k"},
		},
		Others: []estate.Other{
			{Type: "aws_iam_role", Name: "sec-audit", Account: "111122223333", Held: estate.HeldTeam, Team: "security"},
			{Type: "aws_sqs_queue", Name: "shared", Held: estate.HeldUnclear, Hint: "web", Address: "aws_sqs_queue.shared"},
		},
	}
	return &estate.Estate{Cloud: "aws", Environments: []estate.Environment{env}}
}

func TestCatalogueNames(t *testing.T) {
	e := namesEstate()
	var b bytes.Buffer
	if err := Catalogue(&b, e, e.Environments[0]); err != nil {
		t.Fatal(err)
	}
	golden(t, "names.catalogue.golden", b.Bytes())
	for _, want := range []string{
		"## Renamed or moved", "Applying the new name replaces the resource.", "## Managed by other teams",
		"## No owner decided", "set by `var.name`", "and 2 more",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
}

func TestCatalogueNamesTheRootWhenThereAreSeveral(t *testing.T) {
	env := estate.Environment{Name: "prod", Resources: []estate.Resource{
		{Address: "aws_s3_bucket.a", Type: "aws_s3_bucket", Root: "app"},
		{Address: "aws_s3_bucket.b", Type: "aws_s3_bucket", Root: "data"},
	}}
	for roots := 1; roots <= 2; roots++ {
		var b strings.Builder
		e := env
		e.Resources = env.Resources[:roots]
		if err := Catalogue(&b, nil, e); err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(b.String(), "| Address | Root |"); got != (roots == 2) {
			t.Errorf("%d root(s): Root column %v", roots, got)
		}
	}
}
