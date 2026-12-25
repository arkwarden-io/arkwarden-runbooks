// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// Without a graph, another team's resource is found by its name, also where
// the code and the cloud spell it differently.
func TestAttachOthersMatchesTheSpellingsOfAName(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		typ, provider, code, cloud string
		held                       bool
	}{
		{"aws_route53_zone", "aws", "example.com", "example.com.", true},
		{"azurerm_storage_account", "azurerm", "mystore", "MyStore", true},
		{"aws_s3_bucket", "aws", "data", "Data", false},
	} {
		env := &estate.Environment{Resources: []estate.Resource{{Type: c.typ, Provider: c.provider, Address: c.typ + ".x", Names: estate.Names{Code: c.code}}}}
		inv := &inventoryDoc{Resources: []inventoryResource{{Type: c.typ, Name: c.cloud, ID: "id-1", Owner: estate.HeldTeam}}}
		attachOthers(map[string]*estate.Environment{"production": env}, nil, inv, nil)
		if held := env.Resources[0].Held != ""; held != c.held {
			t.Errorf("%s %q against %q: held %v, want %v", c.typ, c.code, c.cloud, held, c.held)
		}
	}
}
