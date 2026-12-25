// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import "github.com/arkwarden-io/arkwarden-runbooks/internal/estate"

// withMore adds to a fixture one resource of every further type a procedure
// applies to, and the state backend of its root.
func withMore(env estate.Environment, backend, region, account string, types ...string) estate.Environment {
	for _, t := range types {
		env.Resources = append(env.Resources, res(t+".x", t, region, account))
	}
	env.Backends = map[string]string{"envs/prod": backend}
	return env
}

func moreAWS(env estate.Environment) estate.Environment {
	env = withMore(env, "s3", "eu-west-1", "111122223333",
		"aws_dynamodb_table", "aws_docdb_cluster", "aws_neptune_cluster", "aws_redshift_cluster",
		"aws_elasticache_cluster", "aws_elasticache_replication_group", "aws_opensearch_domain",
		"aws_ebs_volume", "aws_efs_file_system",
		"aws_instance", "aws_lambda_function", "aws_lb", "aws_lb_target_group", "aws_eks_cluster",
		"aws_route53_record", "aws_route53_zone")
	// Two roots with no other procedure: one with local state, one in HCP Terraform.
	for root, backend := range map[string]string{"envs/local": "", "envs/hcp": "cloud"} {
		r := res("aws_vpc."+root[5:], "aws_vpc", "eu-west-1", "111122223333")
		r.Root = root
		env.Resources = append(env.Resources, r)
		env.Roots = append(env.Roots, root)
		if backend != "" {
			env.Backends[root] = backend
		}
	}
	return env
}

func moreAzure(env estate.Environment) estate.Environment {
	const sub = "00000000-0000-0000-0000-000000000001"
	// The second region of each database, and a failover group, which has none.
	for _, t := range []string{"azurerm_mssql_database", "azurerm_postgresql_flexible_server", "azurerm_mysql_flexible_server"} {
		env.Resources = append(env.Resources, res(t+".dr", t, "northeurope", sub))
	}
	env.Resources = append(env.Resources, res("azurerm_mssql_failover_group.app", "azurerm_mssql_failover_group", "", sub))
	return withMore(env, "azurerm", "westeurope", "00000000-0000-0000-0000-000000000001",
		"azurerm_cosmosdb_account", "azurerm_managed_disk", "azurerm_mssql_managed_instance", "azurerm_redis_cache",
		"azurerm_linux_web_app", "azurerm_windows_web_app", "azurerm_linux_function_app", "azurerm_windows_function_app",
		"azurerm_container_app", "azurerm_linux_virtual_machine", "azurerm_windows_virtual_machine",
		"azurerm_linux_virtual_machine_scale_set", "azurerm_windows_virtual_machine_scale_set",
		"azurerm_dns_zone", "azurerm_dns_a_record", "azurerm_private_dns_zone", "azurerm_private_dns_a_record")
}

func moreGoogle(env estate.Environment) estate.Environment {
	for _, t := range []string{"google_sql_database_instance", "google_alloydb_cluster"} {
		env.Resources = append(env.Resources, res(t+".dr", t, "europe-west1", "acme-prod-1234"))
	}
	return withMore(env, "gcs", "europe-west2", "acme-prod-1234",
		"google_alloydb_cluster", "google_bigquery_dataset", "google_bigtable_instance", "google_compute_disk",
		"google_filestore_instance", "google_firestore_database", "google_redis_instance", "google_spanner_instance",
		"google_compute_instance", "google_compute_instance_group_manager",
		"google_compute_region_instance_group_manager", "google_cloudfunctions2_function",
		"google_dns_managed_zone", "google_dns_record_set")
}
