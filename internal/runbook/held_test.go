// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// No procedure targets a resource another team manages. One in this code that
// nobody has claimed is still this repository's to run.
func TestPlanSkipsHeld(t *testing.T) {
	env := estate.Environment{Name: "prod", Resources: []estate.Resource{
		{Address: "aws_s3_bucket.a", Type: "aws_s3_bucket", Held: estate.HeldTeam},
		{Address: "aws_db_instance.b", Type: "aws_db_instance", Held: estate.HeldUnclear},
		{Address: "aws_ebs_volume.c", Type: "aws_ebs_volume", Held: estate.HeldTeam},
	}}
	p := Plan(env)
	if len(p) == 0 {
		t.Error("no runbook for the unclaimed database in this code")
	}
	for _, rb := range p {
		if len(rb.Resources) != 1 || rb.Resources[0] != "aws_db_instance.b" {
			t.Errorf("%s targets %v", rb.ID, rb.Resources)
		}
	}
	if u := UncoveredIn(env); len(u) != 0 {
		t.Errorf("uncovered %+v", u)
	}
}
