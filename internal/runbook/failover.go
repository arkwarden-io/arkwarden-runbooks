// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"fmt"
	"sort"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
)

// planFailover builds the region-failover runbook from every type that has
// resources in two or more regions. Only types the other runbooks operate on
// count: a bucket's versioning or a route table in two regions is a setting
// of the thing that fails over, not a copy to fail over to.
func planFailover(p procedure, resources []estate.Resource) Runbook {
	byType := map[string][]estate.Resource{}
	regions := map[string]map[string]bool{}
	for _, r := range resources {
		if r.Region == "" || !hasRecipe(r.Type) {
			continue
		}
		byType[r.Type] = append(byType[r.Type], r)
		if regions[r.Type] == nil {
			regions[r.Type] = map[string]bool{}
		}
		regions[r.Type][r.Region] = true
	}
	var types []string
	for t, rs := range regions {
		if len(rs) >= 2 {
			types = append(types, t)
		}
	}
	sort.Strings(types)

	// A failover group spans two regions by itself and has no region of its own.
	var groups []estate.Resource
	for _, r := range resources {
		if r.Type == failoverGroup {
			groups = append(groups, r)
		}
	}

	rb := Runbook{ID: p.id, Title: p.title}
	var all []estate.Resource
	for _, t := range types {
		rs := byType[t]
		all = append(all, rs...)
		rb.Steps = append(rb.Steps, Step{Text: regionSummary(t, rs)})
		for _, r := range rs {
			rb.Steps = append(rb.Steps, cmd(r, fmt.Sprintf("If %s is the copy that survives, plan it and expect no changes. A diff means it does not match the code and may not carry the load.", md.Code(r.Region)), tfPlanTarget))
			switch r.Type {
			case "aws_db_instance":
				rb.Steps = append(rb.Steps, cmd(r, "If this is the replica and the primary region is down, promote it. Promotion is one way: it leaves replication for good.", awsRDSPromote),
					cmd(r, "Wait for the promotion: repeat until the status is available and no replication source is shown. Only then send clients there.", awsRDSPromoted))
			case "aws_rds_cluster":
				rb.Steps = append(rb.Steps, cmd(r, "If this is the replica cluster and the primary region is down, promote it. Promotion is one way: it leaves replication for good. A member of an Aurora global database is not promoted this way: use `failover-global-cluster` instead.", awsAuroraPromote),
					cmd(r, "Wait for the promotion: repeat until the status is available and no replication source is shown. Only then send clients there.", awsAuroraPromoted))
			default:
				rb.Steps = append(rb.Steps, promotion(r)...)
			}
		}
	}
	for _, r := range groups {
		all = append(all, r)
		rb.Steps = append(rb.Steps, promotion(r)...)
	}
	for _, r := range all {
		rb.Resources = append(rb.Resources, r.Address)
	}
	sort.Strings(rb.Resources)
	if len(all) == 0 {
		return rb
	}

	first := map[string]estate.Resource{}
	for _, r := range all {
		c := cloud(r.Type)
		if _, ok := first[c]; !ok {
			first[c] = r
		}
	}
	if r, ok := first["aws"]; ok {
		rb.Steps = append(rb.Steps,
			global(cmd(r, "Read the record that sends clients to the failed region.", awsDNSList)),
			note0("Write a change batch that UPSERTs the record to the surviving region's endpoint. Keep the batch that restores the old value: it is the rollback."),
			global(cmd(r, "Apply the change batch. It overwrites the record, so write the batch that restores it first.", awsDNSChange)),
			global(cmd(r, "Wait until the change reads INSYNC.", awsDNSChangeState)),
			global(cmd(r, "Check what Route 53 answers now. This works for public zones only.", awsDNSAnswer)),
		)
	}
	if r, ok := first["azure"]; ok {
		rb.Steps = append(rb.Steps,
			global(cmd(r, "List the endpoints and their monitor status.", azTMShow)),
			global(cmd(r, "Disable the endpoint of the failed region, only when you have decided that side has failed, so Traffic Manager stops sending clients there. If a Front Door sits in front instead, take the origin out of its group.", azTMDisable)),
			global(cmd(r, "Check only the surviving endpoint is enabled and Online.", azTMShow)),
		)
	}
	if r, ok := first["google"]; ok {
		rb.Steps = append(rb.Steps,
			global(cmd(r, "Read the record that sends clients to the failed region.", gcDNSList)),
			global(cmd(r, "Point the record at the surviving region's address. Note the old rrdatas first: they are the rollback.", gcDNSUpdate)),
			global(cmd(r, "Check the record now holds the new address.", gcDNSList)),
		)
	}

	roots := map[string]estate.Resource{}
	for _, r := range all {
		if _, ok := roots[r.Root]; !ok {
			roots[r.Root] = r
		}
	}
	var rootKeys []string
	for k := range roots {
		rootKeys = append(rootKeys, k)
	}
	sort.Strings(rootKeys)
	for _, k := range rootKeys {
		rb.Steps = append(rb.Steps, global(cmd(roots[k], "Terraform: plan the root module. Exit code 2 lists the drift the failover caused, such as a promoted replica. Reconcile it in code or with an import; do not apply before you have read it.", tfPlanExitcode)))
	}

	back := "Rollback: fail back. Once the failed region is healthy and in sync, reverse the traffic change of the steps with the values you noted. A promoted replica cannot rejoin replication: rebuild it as a new replica of the surviving primary."
	failBack := failBacks(all)
	if len(failBack) > 0 {
		back += " Azure SQL is different: the old primary rejoins as the secondary by itself."
	}
	rb.Steps = append(rb.Steps, note0(back))
	rb.Steps = append(rb.Steps, failBack...)
	if r, ok := first["azure"]; ok {
		rb.Steps = append(rb.Steps, global(cmd(r, "Rollback: re-enable the endpoint.", azTMEnable)))
	}
	return rb
}

// failBacks moves an Azure SQL primary back, the one promotion that can be
// reversed without rebuilding a replica.
func failBacks(all []estate.Resource) []Step {
	var out []Step
	for _, r := range all {
		var tpl string
		switch r.Type {
		case failoverGroup:
			tpl = azGroupFailBack
		case "azurerm_mssql_database":
			tpl = azSQLFailBack
		default:
			continue
		}
		out = append(out, cmd(r, "Rollback: only when the old primary is back and has caught up as the secondary, move the primary back. No data is lost. <SQL_SERVER_NAME> is the old primary's server.", tpl))
	}
	return out
}

const failoverGroup = "azurerm_mssql_failover_group"

// promotion is the steps that make the database in the surviving region the
// one that takes writes, and wait for it. Nothing in the estate says which
// copy is the replica, so each step says when it applies.
func promotion(r estate.Resource) []Step {
	switch r.Type {
	case failoverGroup:
		return []Step{
			cmd(r, "Read the role of the server in the surviving region. Secondary: go on. Primary: the group has already failed over.", azGroupRole),
			cmd(r, "If the primary region is down, force the group over. Transactions not yet replicated are lost. With the primary up, leave out --allow-data-loss and none are.", azGroupPromote),
			cmd(r, "Wait until it reads Primary. The group's listener names follow it.", azGroupRole),
		}
	case "azurerm_mssql_database":
		return []Step{
			cmd(r, "If this database is a geo-replica, read its links on the surviving server. A member of a failover group cannot be failed over alone: use the group's steps.", azSQLLinks),
			cmd(r, "If the primary region is down, make the secondary primary. Transactions not yet replicated are lost. With the primary up, leave out --allow-data-loss and none are.", azSQLPromote),
			cmd(r, "Wait until its role reads Primary. Then send clients to this server's name.", azSQLLinks),
		}
	case "azurerm_postgresql_flexible_server":
		return []Step{
			cmd(r, "If there is a read replica and the primary region is down, promote it. Promotion is one way: it becomes a standalone server. Writes not yet replicated are lost. With the primary up, use --promote-option planned instead, which syncs first.", azPGPromote),
			cmd(r, "Wait for the promotion: repeat until it reads Ready and the role is no longer AsyncReplica or GeoAsyncReplica. Only then send clients there.", azPGPromoted),
		}
	case "azurerm_mysql_flexible_server":
		return []Step{
			cmd(r, "If there is a read replica and the primary region is down, stop its replication. This is one way: it becomes a standalone server. Writes not yet replicated are lost. It has no high availability until you turn it on.", azMySQLPromote),
			cmd(r, "Wait for the promotion: repeat until it reads Ready and the role is no longer Replica. Only then send clients there.", azMySQLPromoted),
		}
	case "google_sql_database_instance":
		return []Step{
			cmd(r, "If there is a read replica and the primary region is down, promote it. Promotion is one way: it becomes a standalone primary. Writes not yet replicated are lost. With the primary up, stop writes and let the replica lag reach 0 first.", gcSQLPromote),
			cmd(r, "Wait for the promotion: repeat until it reads RUNNABLE with no primary instance. Only then send clients there.", gcSQLPromoted),
		}
	case "google_alloydb_cluster":
		return []Step{
			cmd(r, "If there is a secondary cluster and the primary region is down, promote it. Promotion is one way: it becomes an independent primary cluster. Writes not yet replicated are lost. With the primary up, use an AlloyDB switchover instead, which loses none.", gcAlloyPromote),
			cmd(r, "Wait for the promotion: repeat until it reads PRIMARY and READY. Only then send clients there.", gcAlloyPromoted),
		}
	}
	return nil
}

func note0(text string) Step { return Step{Text: text} }

// global clears the address of a step that is about the whole estate, not one resource.
func global(s Step) Step { s.Address = ""; return s }

// regionSummary names, per region, the resources of one type.
func regionSummary(t string, rs []estate.Resource) string {
	byRegion := map[string][]string{}
	for _, r := range rs {
		byRegion[r.Region] = append(byRegion[r.Region], md.Code(r.Address))
	}
	var regions []string
	for k := range byRegion {
		regions = append(regions, k)
	}
	sort.Strings(regions)
	var parts []string
	for _, k := range regions {
		parts = append(parts, fmt.Sprintf("%s (%s)", md.Code(k), strings.Join(byRegion[k], ", ")))
	}
	return fmt.Sprintf("%s runs in %s. Decide which region serves; the other is the failed side.", md.Code(t), strings.Join(parts, " and "))
}

// hasRecipe reports whether a procedure that operates on the resource itself
// has steps for the type: the ones a second region can stand in for. Diagnosis,
// restart, DNS, decommission and data restore do not make a failover pair.
func hasRecipe(typ string) bool {
	if typ == "google_alloydb_cluster" { // only its restore is a recipe, but it has secondaries
		return true
	}
	for _, p := range procedures {
		if _, ok := p.recipes[typ]; ok && failsOver(p.id) {
			return true
		}
	}
	return false
}

func failsOver(id string) bool {
	switch id {
	case DBRestore, StorageRestore, SecretRotate, KeyRotate, CertRenew, ServiceScale:
		return true
	}
	return false
}
