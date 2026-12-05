// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import "strings"

// Service areas, in the order the documents list them.
const (
	areaCompute    = "Compute"
	areaContainers = "Containers"
	areaDatabases  = "Databases"
	areaStorage    = "Storage"
	areaNetworking = "Networking"
	areaSecurity   = "Security and identity"
	areaMessaging  = "Messaging"
	areaMonitoring = "Monitoring"
	areaGovernance = "Management and governance"
	areaOther      = "Other"
)

var areaOrder = []string{
	areaCompute, areaContainers, areaDatabases, areaStorage, areaNetworking,
	areaSecurity, areaMessaging, areaMonitoring, areaGovernance, areaOther,
}

type areaRule struct{ prefix, area string }

// areaRules maps a resource type prefix to its service area; the longest
// matching prefix wins, so "aws_cloudwatch_event_" beats "aws_cloudwatch_".
var areaRules = []areaRule{
	// AWS
	{"aws_instance", areaCompute}, {"aws_autoscaling_", areaCompute}, {"aws_launch_", areaCompute},
	{"aws_lambda_", areaCompute}, {"aws_batch_", areaCompute}, {"aws_ami", areaCompute},
	{"aws_apprunner_", areaCompute}, {"aws_elastic_beanstalk_", areaCompute},
	{"aws_ecs_", areaContainers}, {"aws_eks_", areaContainers}, {"aws_ecr_", areaContainers},
	{"aws_db_", areaDatabases}, {"aws_rds_", areaDatabases}, {"aws_dynamodb_", areaDatabases},
	{"aws_elasticache_", areaDatabases}, {"aws_docdb_", areaDatabases}, {"aws_neptune_", areaDatabases},
	{"aws_redshift_", areaDatabases}, {"aws_rds", areaDatabases}, {"aws_memorydb_", areaDatabases},
	{"aws_s3_", areaStorage}, {"aws_s3control_", areaStorage}, {"aws_ebs_", areaStorage},
	{"aws_efs_", areaStorage}, {"aws_backup_", areaStorage}, {"aws_fsx_", areaStorage},
	{"aws_vpc", areaNetworking}, {"aws_subnet", areaNetworking}, {"aws_route", areaNetworking},
	{"aws_security_group", areaNetworking}, {"aws_lb", areaNetworking}, {"aws_alb", areaNetworking},
	{"aws_nat_gateway", areaNetworking}, {"aws_internet_gateway", areaNetworking}, {"aws_eip", areaNetworking},
	{"aws_cloudfront_", areaNetworking}, {"aws_api_gateway_", areaNetworking}, {"aws_apigatewayv2_", areaNetworking},
	{"aws_network_", areaNetworking}, {"aws_vpn_", areaNetworking}, {"aws_customer_gateway", areaNetworking},
	{"aws_ec2_transit_gateway", areaNetworking}, {"aws_default_", areaNetworking}, {"aws_main_route_table", areaNetworking},
	{"aws_kms_", areaSecurity}, {"aws_secretsmanager_", areaSecurity}, {"aws_acm_", areaSecurity},
	{"aws_wafv2_", areaSecurity}, {"aws_cognito_", areaSecurity}, {"aws_guardduty_", areaSecurity},
	{"aws_securityhub_", areaSecurity}, {"aws_ssm_parameter", areaSecurity},
	{"aws_sqs_", areaMessaging}, {"aws_sns_", areaMessaging}, {"aws_kinesis_", areaMessaging},
	{"aws_cloudwatch_event_", areaMessaging}, {"aws_sfn_", areaMessaging}, {"aws_mq_", areaMessaging},
	{"aws_cloudwatch_", areaMonitoring}, {"aws_cloudtrail", areaMonitoring}, {"aws_flow_log", areaMonitoring},
	{"aws_organizations_", areaGovernance}, {"aws_config_", areaGovernance}, {"aws_ssm_", areaGovernance},

	// Azure
	{"azurerm_linux_virtual_machine", areaCompute}, {"azurerm_windows_virtual_machine", areaCompute},
	{"azurerm_virtual_machine", areaCompute}, {"azurerm_orchestrated_virtual_machine_scale_set", areaCompute},
	{"azurerm_service_plan", areaCompute}, {"azurerm_app_service", areaCompute},
	{"azurerm_linux_web_app", areaCompute}, {"azurerm_windows_web_app", areaCompute},
	{"azurerm_linux_function_app", areaCompute}, {"azurerm_windows_function_app", areaCompute},
	{"azurerm_function_app", areaCompute}, {"azurerm_batch_", areaCompute},
	{"azurerm_kubernetes_", areaContainers}, {"azurerm_container_", areaContainers},
	{"azurerm_mssql_", areaDatabases}, {"azurerm_postgresql_", areaDatabases}, {"azurerm_mysql_", areaDatabases},
	{"azurerm_mariadb_", areaDatabases}, {"azurerm_cosmosdb_", areaDatabases}, {"azurerm_redis_", areaDatabases},
	{"azurerm_sql_", areaDatabases}, {"azurerm_databricks_", areaDatabases},
	{"azurerm_storage_", areaStorage}, {"azurerm_managed_disk", areaStorage}, {"azurerm_backup_", areaStorage},
	{"azurerm_recovery_services_", areaStorage}, {"azurerm_netapp_", areaStorage},
	{"azurerm_virtual_network", areaNetworking}, {"azurerm_subnet", areaNetworking}, {"azurerm_network_", areaNetworking},
	{"azurerm_lb", areaNetworking}, {"azurerm_application_gateway", areaNetworking}, {"azurerm_dns_", areaNetworking},
	{"azurerm_private_dns_", areaNetworking}, {"azurerm_public_ip", areaNetworking}, {"azurerm_route", areaNetworking},
	{"azurerm_private_endpoint", areaNetworking}, {"azurerm_firewall", areaNetworking}, {"azurerm_frontdoor", areaNetworking},
	{"azurerm_cdn_", areaNetworking}, {"azurerm_nat_gateway", areaNetworking}, {"azurerm_api_management", areaNetworking},
	{"azurerm_virtual_wan", areaNetworking}, {"azurerm_vpn_", areaNetworking}, {"azurerm_express_route_", areaNetworking},
	{"azurerm_key_vault", areaSecurity}, {"azurerm_role_", areaSecurity}, {"azurerm_user_assigned_identity", areaSecurity},
	{"azurerm_security_center_", areaSecurity}, {"azurerm_sentinel_", areaSecurity}, {"azurerm_web_application_firewall_", areaSecurity},
	{"azurerm_servicebus_", areaMessaging}, {"azurerm_eventhub", areaMessaging}, {"azurerm_eventgrid_", areaMessaging},
	{"azurerm_monitor_", areaMonitoring}, {"azurerm_log_analytics_", areaMonitoring}, {"azurerm_application_insights", areaMonitoring},
	{"azurerm_resource_group", areaGovernance}, {"azurerm_management_", areaGovernance}, {"azurerm_policy_", areaGovernance},
	{"azurerm_subscription_", areaGovernance}, {"azurerm_resource_group_policy_", areaGovernance},

	// Google Cloud
	{"google_compute_instance", areaCompute}, {"google_cloudfunctions", areaCompute}, {"google_cloud_run", areaCompute},
	{"google_app_engine_", areaCompute}, {"google_compute_autoscaler", areaCompute}, {"google_compute_region_autoscaler", areaCompute},
	{"google_container_", areaContainers}, {"google_artifact_registry_", areaContainers},
	{"google_sql_", areaDatabases}, {"google_spanner_", areaDatabases}, {"google_bigtable_", areaDatabases},
	{"google_redis_", areaDatabases}, {"google_firestore_", areaDatabases}, {"google_alloydb_", areaDatabases},
	{"google_storage_", areaStorage}, {"google_compute_disk", areaStorage}, {"google_compute_region_disk", areaStorage},
	{"google_filestore_", areaStorage},
	{"google_compute_network", areaNetworking}, {"google_compute_subnetwork", areaNetworking},
	{"google_compute_firewall", areaNetworking}, {"google_compute_address", areaNetworking},
	{"google_compute_global_address", areaNetworking}, {"google_compute_forwarding_rule", areaNetworking},
	{"google_compute_global_forwarding_rule", areaNetworking}, {"google_compute_backend_service", areaNetworking},
	{"google_compute_url_map", areaNetworking}, {"google_compute_router", areaNetworking}, {"google_compute_route", areaNetworking},
	{"google_compute_target_", areaNetworking}, {"google_compute_health_check", areaNetworking}, {"google_dns_", areaNetworking},
	{"google_compute_vpn_", areaNetworking}, {"google_compute_ssl_", areaNetworking}, {"google_vpc_access_", areaNetworking},
	{"google_kms_", areaSecurity}, {"google_secret_manager_", areaSecurity}, {"google_service_account", areaSecurity},
	{"google_compute_security_policy", areaSecurity}, {"google_certificate_manager_", areaSecurity},
	{"google_pubsub_", areaMessaging}, {"google_cloud_tasks_", areaMessaging},
	{"google_logging_", areaMonitoring}, {"google_monitoring_", areaMonitoring},
	{"google_project", areaGovernance}, {"google_folder", areaGovernance}, {"google_organization_", areaGovernance},
	{"google_billing_", areaGovernance},
}

// areaOf returns the service area of a Terraform resource type. Types it has
// no rule for are Other.
func areaOf(resourceType string) string {
	if strings.Contains(resourceType, "_iam_") {
		return areaSecurity
	}
	best, bestLen := areaOther, 0
	for _, r := range areaRules {
		if len(r.prefix) > bestLen && strings.HasPrefix(resourceType, r.prefix) {
			best, bestLen = r.area, len(r.prefix)
		}
	}
	return best
}

// areaRank is the position of an area in areaOrder.
func areaRank(area string) int {
	for i, a := range areaOrder {
		if a == area {
			return i
		}
	}
	return len(areaOrder)
}
