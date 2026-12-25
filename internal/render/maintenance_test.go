// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"os"
	"regexp"
	"slices"
	"testing"
)

// A facts file may set the interval of any task the calendar can have, so the
// list its ids are checked against must hold each of them.
func TestMaintenanceTasksHoldsEveryTask(t *testing.T) {
	src, err := os.ReadFile("maintenance.go")
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, m := range regexp.MustCompile(`task\{id: "([a-z-]+)"`).FindAllSubmatch(src, -1) {
		ids = append(ids, string(m[1]))
	}
	if len(ids) == 0 || !slices.Equal(ids, MaintenanceTasks) {
		t.Errorf("tasks %v, list %v", ids, MaintenanceTasks)
	}
}
