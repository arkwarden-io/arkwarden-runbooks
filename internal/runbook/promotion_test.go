// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strings"
	"testing"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// A failover that moves traffic but leaves the database read-only fails over
// nothing: each database that can have a replica is promoted, then waited for,
// before traffic moves.
func TestFailoverPromotesDatabasesBeforeTraffic(t *testing.T) {
	for typ, want := range map[string][2]string{
		"azurerm_mssql_database":             {"sql db replica set-primary", "sql db replica list-links"},
		"azurerm_postgresql_flexible_server": {"postgres flexible-server replica promote", "postgres flexible-server show"},
		"azurerm_mysql_flexible_server":      {"mysql flexible-server replica stop-replication", "mysql flexible-server show"},
		"google_sql_database_instance":       {"sql instances promote-replica", "sql instances describe"},
		"google_alloydb_cluster":             {"alloydb clusters promote", "alloydb clusters describe"},
		"azurerm_mssql_failover_group":       {"sql failover-group set-primary", "sql failover-group show"},
	} {
		resources := []estate.Resource{res(typ+".a", typ, "westeurope", "p"), res(typ+".b", typ, "northeurope", "p")}
		if typ == failoverGroup { // one resource, and no region of its own
			resources = []estate.Resource{res(typ+".a", typ, "", "p")}
		}
		rb, ok := planned(estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: resources}, RegionFailover)
		if !ok {
			t.Errorf("%s: no failover runbook", typ)
			continue
		}
		all := commands(rb)
		promote, wait := strings.Index(all, want[0]), strings.LastIndex(all, want[1])
		traffic := strings.Index(all, "traffic-manager")
		if strings.HasPrefix(typ, "google_") {
			traffic = strings.Index(all, "gcloud dns")
		}
		if promote < 0 || wait < promote || traffic < wait {
			t.Errorf("%s: want promote, wait, then traffic:\n%s", typ, all)
		}
		for _, s := range rb.Steps {
			if strings.Contains(s.Command, want[0]) {
				if class, _ := ClassOf(s.Command); class != Destroy {
					t.Errorf("%s: %q is %s, want Destroy", typ, s.Command, class)
				}
			}
		}
	}
}
