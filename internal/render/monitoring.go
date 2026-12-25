// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"
	"slices"
	"strings"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/md"
	"github.com/arkwarden-io/arkwarden-runbooks/internal/runbook"
)

var (
	awsAlarmTypes    = []string{"aws_cloudwatch_metric_alarm", "aws_cloudwatch_composite_alarm"}
	azureAlarmTypes  = []string{"azurerm_monitor_metric_alert", "azurerm_monitor_activity_log_alert", "azurerm_monitor_scheduled_query_rules_alert", "azurerm_monitor_scheduled_query_rules_alert_v2", "azurerm_monitor_smart_detector_alert_rule"}
	googleAlarmTypes = []string{"google_monitoring_alert_policy"}
	alarmTypes       = slices.Concat(awsAlarmTypes, azureAlarmTypes, googleAlarmTypes)
	checkTypes       = []string{"aws_route53_health_check", "azurerm_application_insights_web_test", "azurerm_application_insights_standard_web_test", "google_monitoring_uptime_check_config"}
	noticeTypes      = []string{"azurerm_monitor_action_group", "google_monitoring_notification_channel"}
	awsLogTypes      = []string{"aws_cloudwatch_log_group"}
	azureLogTypes    = []string{"azurerm_log_analytics_workspace", "azurerm_application_insights"}
	googleLogTypes   = []string{"google_logging_project_sink", "google_logging_project_bucket_config", "google_logging_metric"}
	logTypes         = slices.Concat(awsLogTypes, []string{"aws_cloudwatch_log_metric_filter"}, azureLogTypes, googleLogTypes)
	dashboardTypes   = []string{"aws_cloudwatch_dashboard", "azurerm_portal_dashboard", "google_monitoring_dashboard"}
	// watchedTypes are the databases and services an alarm is expected for.
	watchedTypes = []string{
		"aws_db_instance", "aws_rds_cluster", "aws_rds_cluster_instance", "aws_dynamodb_table", "aws_docdb_cluster",
		"aws_neptune_cluster", "aws_redshift_cluster", "aws_elasticache_cluster", "aws_elasticache_replication_group",
		"aws_opensearch_domain", "aws_ecs_service", "aws_eks_cluster", "aws_lambda_function", "aws_autoscaling_group",
		"aws_instance", "aws_lb", "aws_api_gateway_rest_api", "aws_apigatewayv2_api",
		"azurerm_mssql_database", "azurerm_postgresql_flexible_server", "azurerm_mysql_flexible_server",
		"azurerm_cosmosdb_account", "azurerm_redis_cache", "azurerm_kubernetes_cluster", "azurerm_linux_web_app",
		"azurerm_windows_web_app", "azurerm_linux_function_app", "azurerm_windows_function_app", "azurerm_container_app",
		"azurerm_linux_virtual_machine", "azurerm_windows_virtual_machine", "azurerm_linux_virtual_machine_scale_set",
		"azurerm_windows_virtual_machine_scale_set", "azurerm_application_gateway",
		"google_sql_database_instance", "google_spanner_instance", "google_bigtable_instance", "google_redis_instance",
		"google_container_cluster", "google_cloud_run_service", "google_cloud_run_v2_service",
		"google_cloudfunctions_function", "google_cloudfunctions2_function", "google_compute_instance",
		"google_compute_instance_group_manager", "google_compute_region_instance_group_manager",
	}
)

var (
	alarmCommands = []command{
		{awsAlarmTypes, runbook.AWSAlarmStates}, {azureAlarmTypes, runbook.AzureAlerts}, {googleAlarmTypes, runbook.GoogleAlerts},
	}
	logCommands = []command{
		{awsLogTypes, runbook.AWSLogKeptEver}, {azureLogTypes, runbook.AzureLogStores}, {googleLogTypes, runbook.GoogleLogStore},
	}
)

// unwatched are the databases and services no alarm in the code refers to.
func (h *handbook) unwatched() []estate.Resource {
	alarms := map[string]bool{}
	for _, r := range h.ofTypes(alarmTypes...) {
		alarms[r.Address] = true
	}
	var out []estate.Resource
	for _, r := range h.ofTypes(watchedTypes...) {
		if !slices.ContainsFunc(h.referrers(r), func(a string) bool { return alarms[a] }) {
			out = append(out, r)
		}
	}
	return out
}

// refersTo are the resources of the environment that r refers to.
func (h *handbook) refersTo(r estate.Resource) []string {
	var out []string
	for _, other := range h.rs {
		if normRoot(other.Root) == normRoot(r.Root) && slices.Contains(h.referrers(other), r.Address) {
			out = append(out, other.Address)
		}
	}
	return out
}

func (h *handbook) monitoring() string {
	alarms, logs, dashboards := h.ofTypes(alarmTypes...), h.ofTypes(logTypes...), h.ofTypes(dashboardTypes...)
	checks, notices, watched := h.ofTypes(checkTypes...), h.ofTypes(noticeTypes...), h.ofTypes(watchedTypes...)
	if len(alarms)+len(logs)+len(dashboards)+len(checks)+len(notices)+len(watched) == 0 {
		return ""
	}
	env := md.Code(h.env.Name)
	var b strings.Builder
	fmt.Fprintf(&b, "# Monitoring: %s\n\nWhat the code of %s declares to watch it. An alarm made by hand, or by another repository, is not seen here.\n\n## Alarms\n\n", env, env)
	if len(alarms) == 0 {
		fmt.Fprintf(&b, "No alarm is declared for %s.\n\n", env)
	} else {
		b.WriteString("| Address | Type | Declared in | Refers to |\n| --- | --- | --- | --- |\n")
		for _, r := range alarms {
			fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", md.CellCode(r.Address), md.CellCode(r.Type),
				fileLink(r.File, r.Line), dash(joinList(cellCodes(h.refersTo(r)))))
		}
		b.WriteString("\n")
		shellBlock(&b, commandsFor(alarms, alarmCommands))
	}
	for _, s := range []struct {
		heading  string
		rs       []estate.Resource
		commands []command
	}{
		{"Health and uptime checks", checks, nil},
		{"Notification targets", notices, nil},
		{"Logs", logs, logCommands},
		{"Dashboards", dashboards, nil},
	} {
		if len(s.rs) == 0 {
			continue
		}
		fmt.Fprintf(&b, "## %s\n\n", s.heading)
		h.resourceTable(&b, s.rs)
		shellBlock(&b, commandsFor(s.rs, s.commands))
	}
	if missing := h.unwatched(); len(missing) > 0 {
		b.WriteString("## Databases and services with no alarm\n\nNo alarm in the code refers to these. An alarm that names one as plain text, not by a Terraform reference, is not matched.")
		if h.hasExternalModules() {
			b.WriteString(" A module whose code is not in the repository may also declare alarms.")
		}
		b.WriteString("\n\n")
		h.resourceTable(&b, missing)
	} else if len(watched) > 0 {
		b.WriteString("## Databases and services with no alarm\n\nEvery database and service in the code is referred to by an alarm.\n")
	}
	return withValues(b.String())
}

func (h *handbook) hasExternalModules() bool {
	for _, r := range h.roots() {
		if len(r.External) > 0 {
			return true
		}
	}
	return false
}
