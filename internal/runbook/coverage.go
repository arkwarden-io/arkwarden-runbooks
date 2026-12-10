// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"sort"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

// CoveredTypes returns, for each procedure that has recipes by resource type,
// the resource types it has them for, sorted. The recipes are the only list:
// Plan, the control mapping and the documentation all read it from here.
// region-failover is not in it (it applies to a covered type present in two or
// more regions), nor is finding-respond.
func CoveredTypes() map[string][]string {
	out := map[string][]string{}
	for _, p := range procedures {
		if p.recipes == nil {
			continue
		}
		types := make([]string, 0, len(p.recipes))
		for t := range p.recipes {
			types = append(types, t)
		}
		sort.Strings(types)
		out[p.id] = types
	}
	return out
}

// uncoveredStateful are resource types that hold data, secrets or keys and that
// no procedure has recipes for. A resource of one of them is listed as not
// covered rather than left out without a word: its backup and recovery are
// not described by any runbook. It is not every such type, only the common
// ones; a test keeps it disjoint from the types the recipes cover.
var uncoveredStateful = map[string]bool{
	"aws_docdb_cluster": true, "aws_dynamodb_table": true, "aws_ebs_volume": true,
	"aws_efs_file_system": true, "aws_elasticache_cluster": true, "aws_elasticache_replication_group": true,
	"aws_neptune_cluster": true, "aws_opensearch_domain": true, "aws_redshift_cluster": true,

	"azurerm_cosmosdb_account": true, "azurerm_managed_disk": true, "azurerm_mariadb_server": true,
	"azurerm_mssql_managed_instance": true, "azurerm_mysql_server": true, "azurerm_postgresql_server": true,
	"azurerm_redis_cache": true,

	"google_alloydb_cluster": true, "google_bigquery_dataset": true, "google_bigtable_instance": true,
	"google_compute_disk": true, "google_filestore_instance": true, "google_firestore_database": true,
	"google_redis_instance": true, "google_spanner_instance": true,
}

// Uncovered is the resources of one stateful type that no runbook covers.
type Uncovered struct {
	Type      string
	Addresses []string // sorted, each once
}

// UncoveredIn returns the resources of env whose type holds data, secrets or
// keys and has no runbook, grouped by type, sorted by type.
func UncoveredIn(env estate.Environment) []Uncovered {
	byType := map[string]map[string]bool{}
	for _, r := range env.Resources {
		if !uncoveredStateful[r.Type] {
			continue
		}
		if byType[r.Type] == nil {
			byType[r.Type] = map[string]bool{}
		}
		byType[r.Type][r.Address] = true
	}
	types := make([]string, 0, len(byType))
	for t := range byType {
		types = append(types, t)
	}
	sort.Strings(types)
	out := make([]Uncovered, 0, len(types))
	for _, t := range types {
		u := Uncovered{Type: t}
		for a := range byType[t] {
			u.Addresses = append(u.Addresses, a)
		}
		sort.Strings(u.Addresses)
		out = append(out, u)
	}
	return out
}
