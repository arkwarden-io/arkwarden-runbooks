// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package verify

import (
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

func TestEarlierAddresses(t *testing.T) {
	env := estate.Environment{Name: "prod", Resources: []estate.Resource{
		{Address: "aws_s3_bucket.new", Earlier: []string{"aws_s3_bucket.old"}},
	}}
	ok := "## Storage\n\n`aws_s3_bucket.new`\n\n## Renamed or moved\n\n`aws_s3_bucket.old` is now `aws_s3_bucket.new`\n"
	if p := Check(".", env, map[string][]byte{"docs/catalogue.md": []byte(ok)}); len(p) != 0 {
		t.Errorf("problems %v", p)
	}
	for name, doc := range map[string]string{
		"docs/catalogue.md":    "## Renamed or moved\n\nx\n\n## Storage\n\n`aws_s3_bucket.old`\n",
		"docs/architecture.md": "## Renamed or moved\n\n`aws_s3_bucket.old`\n",
		"docs/runbooks/x.md":   "```sh\nterraform state show 'aws_s3_bucket.old'\n```\n",
	} {
		if p := Check(".", env, map[string][]byte{name: []byte(doc)}); len(p) == 0 {
			t.Errorf("%s: an earlier address was accepted as current", name)
		}
	}
}
