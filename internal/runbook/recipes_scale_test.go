// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// A service with no autoscaling of its own is not given its neighbour's.
func TestScalingLeavesAnotherServicesTargetAlone(t *testing.T) {
	t.Parallel()
	api := estate.Resource{Type: "aws_ecs_service", Address: "aws_ecs_service.api"}
	worker := estate.Resource{Type: "aws_ecs_service", Address: "aws_ecs_service.worker"}
	target := estate.Resource{Type: "aws_appautoscaling_target", Address: "aws_appautoscaling_target.api"}
	env := estate.Environment{Resources: []estate.Resource{api, worker, target}, Edges: []estate.Edge{{From: target.Address, To: api.Address}}}
	steps := []Step{{Text: "first"}, {Text: "middle"}, {Text: "last"}}
	about := func(r estate.Resource) (n int) {
		for _, s := range withECSAutoscaling(r, steps, env, env.Resources) {
			if strings.Contains(s.Address, target.Address) {
				n++
			}
		}
		return n
	}
	if about(api) == 0 || about(worker) != 0 {
		t.Errorf("steps about the target: %d for its service and %d for the other, want some and 0", about(api), about(worker))
	}
}
