// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import (
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

func res(address, typ, region, account string) estate.Resource {
	provider, _, _ := strings.Cut(typ, "_")
	r := estate.Resource{
		Address: address, Type: typ, Region: region, Account: account,
		Provider: provider,
		Root:     "envs/prod", File: "envs/prod/main.tf", Line: 1,
	}
	if i := strings.Index(address, ".aws_"); i > 0 && strings.HasPrefix(address, "module.") {
		r.Module = address[:i]
	}
	return r
}

// awsEnv has every AWS type a procedure applies to, two regions of RDS for
// the failover runbook, a database that is one of several instances, and a
// type that no procedure applies to.
func awsEnv() estate.Environment {
	// module.db_dr is called with for_each, so its resources have instances.
	replica := res("module.db_dr.aws_db_instance.replica", "aws_db_instance", "eu-west-2", "111122223333")
	replica.Instance = "module.db_dr" + estate.InstanceKey + ".aws_db_instance.replica"
	return estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{
		res("module.db.aws_db_instance.main", "aws_db_instance", "eu-west-1", "111122223333"),
		replica,
		res("module.db.aws_db_subnet_group.main", "aws_db_subnet_group", "eu-west-1", "111122223333"),
		res("module.db.aws_db_parameter_group.main", "aws_db_parameter_group", "eu-west-1", "111122223333"),
		res("module.db.aws_security_group.db", "aws_security_group", "eu-west-1", "111122223333"),
		res("module.db.aws_security_group.client", "aws_security_group", "eu-west-1", "111122223333"),
		res("aws_db_subnet_group.reports", "aws_db_subnet_group", "eu-west-1", "111122223333"),
		res("aws_rds_cluster_parameter_group.reports", "aws_rds_cluster_parameter_group", "eu-west-1", "111122223333"),
		res("aws_rds_cluster.reports", "aws_rds_cluster", "eu-west-1", "111122223333"),
		res("aws_rds_cluster.reports_dr", "aws_rds_cluster", "eu-west-2", "111122223333"),
		res("aws_s3_bucket.assets", "aws_s3_bucket", "eu-west-1", "111122223333"),
		res(`aws_s3_bucket.logs["audit"]`, "aws_s3_bucket", "eu-west-1", "111122223333"),
		res("aws_secretsmanager_secret.api", "aws_secretsmanager_secret", "eu-west-1", "111122223333"),
		res("aws_kms_key.data", "aws_kms_key", "eu-west-1", "111122223333"),
		res("aws_acm_certificate.site", "aws_acm_certificate", "us-east-1", "111122223333"),
		res("aws_autoscaling_group.web", "aws_autoscaling_group", "eu-west-1", "111122223333"),
		res("aws_ecs_service.api", "aws_ecs_service", "eu-west-1", "111122223333"),
		res("aws_appautoscaling_target.api", "aws_appautoscaling_target", "eu-west-1", "111122223333"),
		res("aws_vpc.main", "aws_vpc", "eu-west-1", "111122223333"),
	}, Edges: []estate.Edge{ // the instance names its security group, so the other one is not offered
		{From: "aws_appautoscaling_target.api", To: "aws_ecs_service.api"},
		{From: "aws_rds_cluster.reports", To: "aws_db_subnet_group.reports"},
		{From: "aws_rds_cluster.reports", To: "aws_rds_cluster_parameter_group.reports"},
		{From: "module.db.aws_db_instance.main", To: "module.db.aws_db_subnet_group.main"},
		{From: "module.db.aws_db_instance.main", To: "module.db.aws_db_parameter_group.main"},
		{From: "module.db.aws_db_instance.main", To: "module.db.aws_security_group.db"},
	}, Modules: []estate.Module{{Address: "module.db", Source: "./modules/db", File: "envs/prod/main.tf", Root: "envs/prod"}}}
}

func azureEnv() estate.Environment {
	const sub = "00000000-0000-0000-0000-000000000001"
	return estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{
		res("azurerm_mssql_database.app", "azurerm_mssql_database", "westeurope", sub),
		res("azurerm_postgresql_flexible_server.orders", "azurerm_postgresql_flexible_server", "westeurope", sub),
		res("azurerm_mysql_flexible_server.cms", "azurerm_mysql_flexible_server", "westeurope", sub),
		res("azurerm_storage_account.data", "azurerm_storage_account", "westeurope", sub),
		res("azurerm_storage_account.data_dr", "azurerm_storage_account", "northeurope", sub),
		res("azurerm_key_vault_secret.db_password", "azurerm_key_vault_secret", "westeurope", sub),
		res("azurerm_key_vault_key.disk", "azurerm_key_vault_key", "westeurope", sub),
		res("azurerm_app_service_certificate.site", "azurerm_app_service_certificate", "westeurope", sub),
		res("azurerm_app_service_managed_certificate.www", "azurerm_app_service_managed_certificate", "westeurope", sub),
		res("azurerm_kubernetes_cluster.main", "azurerm_kubernetes_cluster", "westeurope", sub),
		res("azurerm_kubernetes_cluster_node_pool.batch", "azurerm_kubernetes_cluster_node_pool", "westeurope", sub),
		res("azurerm_service_plan.web", "azurerm_service_plan", "westeurope", sub),
		res("azurerm_resource_group.main", "azurerm_resource_group", "westeurope", sub),
	}, Modules: nil}
}

func googleEnv() estate.Environment {
	const proj = "acme-prod-1234"
	return estate.Environment{Name: "prod", Roots: []string{"envs/prod"}, Resources: []estate.Resource{
		res("google_sql_database_instance.main", "google_sql_database_instance", "europe-west2", proj),
		res("google_storage_bucket.assets", "google_storage_bucket", "europe-west2", proj),
		res("google_storage_bucket.assets_dr", "google_storage_bucket", "europe-west1", proj),
		res("google_secret_manager_secret.api", "google_secret_manager_secret", "", proj),
		res("google_kms_crypto_key.data", "google_kms_crypto_key", "", proj),
		res("google_certificate_manager_certificate.site", "google_certificate_manager_certificate", "", proj),
		res("google_compute_managed_ssl_certificate.legacy", "google_compute_managed_ssl_certificate", "", proj),
		res("google_container_cluster.main", "google_container_cluster", "europe-west2", proj),
		res("google_container_node_pool.batch", "google_container_node_pool", "europe-west2", proj),
		res("google_cloud_run_v2_service.api", "google_cloud_run_v2_service", "europe-west2", proj),
		res("google_cloud_run_service.worker", "google_cloud_run_service", "europe-west2", proj),
		res("google_compute_network.main", "google_compute_network", "", proj),
	}}
}

func fixtures() map[string]estate.Environment {
	return map[string]estate.Environment{"aws": moreAWS(awsEnv()), "azure": moreAzure(azureEnv()), "google": moreGoogle(googleEnv())}
}
