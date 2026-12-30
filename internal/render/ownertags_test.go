// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"strings"
	"testing"
)

func TestOwnerTagsWithholdCredentials(t *testing.T) {
	issued := "ghp_" + strings.Repeat("a1", 12)
	for name, c := range map[string]struct {
		tags map[string]string
		gone string
		kept string
	}{
		"value":            {map[string]string{"owner": issued}, issued, "owner="},
		"named by the key": {map[string]string{"owner_password": "hunter2"}, "hunter2", "owner_password="},
		"key":              {map[string]string{"owner-" + issued: "x"}, issued, withheld},
	} {
		t.Run(name, func(t *testing.T) {
			got := ownerTags(c.tags)
			if strings.Contains(got, c.gone) || !strings.Contains(got, c.kept) || !strings.Contains(got, withheld) {
				t.Errorf("ownerTags(%v) = %q", c.tags, got)
			}
		})
	}
	if got := ownerTags(map[string]string{"owner": "platform", "contact": "ops@example.com"}); strings.Contains(got, withheld) ||
		!strings.Contains(got, "owner=platform") || !strings.Contains(got, "ops@example.com") {
		t.Errorf("ordinary owner tags = %q", got)
	}
}
