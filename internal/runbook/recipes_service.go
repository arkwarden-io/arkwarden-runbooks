// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

// First checks of a failing service, and restarts.

var diagnoseRecipes = map[string]recipe{
	"aws_ecs_service": fixed(
		st{"Check desired, running and pending counts.", awsECSDescribe},
		st{"Read the last service events: placement, health check and image errors show here.", awsECSEvents},
		st{"List recently stopped tasks.", awsECSStopped},
		st{"Read why one of them stopped.", awsECSTasks},
		st{"Read the logs of the last hour.", awsLogsTail},
	),
	"aws_lambda_function": fixed(
		st{"Check the state and the result of the last update.", awsLambdaState},
		st{"Read the logs of the last hour. The log group is usually /aws/lambda/ and the function name.", awsLogsTail},
	),
	"aws_autoscaling_group": fixed(
		st{"Check each instance's lifecycle state and health.", awsASGInstances},
		st{"Read the last scaling activities: launch failures show here.", awsASGActivities},
	),
	"aws_instance": fixed(
		st{"Check the instance state and both status checks.", awsEC2Status},
		st{"Read the console output for boot and kernel errors.", awsEC2Console},
	),
	"aws_lb":  loadBalancerChecks,
	"aws_alb": loadBalancerChecks,
	"aws_lb_target_group": fixed(
		st{"Check which targets are healthy and why the others are not.", awsTargetHealth},
	),
	"aws_eks_cluster": fixed(append([]st{
		{"Check the cluster status and its health issues.", awsEKSDescribe},
		{"Point kubectl at the cluster. This changes your kubeconfig only.", awsEKSKubeconfig},
	}, kubeChecks...)...),

	"azurerm_linux_web_app":        webAppChecks,
	"azurerm_windows_web_app":      webAppChecks,
	"azurerm_linux_function_app":   functionAppChecks,
	"azurerm_windows_function_app": functionAppChecks,
	"azurerm_container_app": fixed(
		st{"Check the revisions: which is active, how many replicas, and its health.", azContainerRevisions},
		st{"Read the last log lines.", azContainerLogs},
		st{"Read what changed in the resource group in the last day.", azActivity},
	),
	"azurerm_linux_virtual_machine":   vmChecks,
	"azurerm_windows_virtual_machine": vmChecks,
	"azurerm_linux_virtual_machine_scale_set": fixed(
		st{"Check each instance's provisioning state.", azVMSSInstances},
		st{"Read what changed in the resource group in the last day.", azActivity},
	),
	"azurerm_windows_virtual_machine_scale_set": fixed(
		st{"Check each instance's provisioning state.", azVMSSInstances},
		st{"Read what changed in the resource group in the last day.", azActivity},
	),
	"azurerm_kubernetes_cluster": fixed(append([]st{
		{"Check the cluster is running and provisioned.", azAKSPower},
		{"Point kubectl at the cluster. This changes your kubeconfig only.", azAKSCredentials},
	}, kubeChecks...)...),

	"google_cloud_run_service":    cloudRunChecks,
	"google_cloud_run_v2_service": cloudRunChecks,
	"google_cloudfunctions2_function": fixed(
		st{"Check the function's state and when it was last changed.", gcFunctionDescribe},
		st{"Read the last log lines.", gcFunctionLogs},
	),
	"google_compute_instance": fixed(
		st{"Check the instance status and when it last started.", gcVMStatus},
		st{"Read the serial console for boot and kernel errors.", gcVMSerial},
	),
	"google_compute_instance_group_manager": fixed(
		st{"Check each instance's status and current action.", gcMIGList},
		st{"Read the errors of the group.", gcMIGErrors},
	),
	"google_compute_region_instance_group_manager": fixed(
		st{"Check each instance's status and current action.", gcRegionMIGList},
		st{"Read the errors of the group.", gcRegionMIGErrors},
	),
	"google_container_cluster": fixed(append([]st{
		{"Check the cluster status.", gcGKEStatus},
		{"Point kubectl at the cluster. This changes your kubeconfig only.", gcGKECredentials},
	}, kubeChecks...)...),
}

var kubeChecks = []st{
	{"List the pods and look for ones not Running or restarting often.", kubePods},
	{"Read the events of the namespace.", kubeEvents},
	{"Describe a failing pod.", kubeDescribe},
	{"Read the log of its previous run.", kubeLogs},
}

var (
	loadBalancerChecks = fixed(
		st{"Check the load balancer is active. Then check the health of its target groups.", awsLBState},
	)
	webAppChecks = fixed(
		st{"Check the app's state and availability.", azWebShow},
		st{"Read what changed in the resource group in the last day.", azActivity},
		st{"Follow the log. It shows lines only when application logging is on. Stop with Ctrl+C.", azWebLogs},
	)
	functionAppChecks = fixed(
		st{"Check the function app's state and availability.", azFuncShow},
		st{"Read what changed in the resource group in the last day.", azActivity},
	)
	vmChecks = fixed(
		st{"Check the power and provisioning state.", azVMStatus},
		st{"Read the boot log. Boot diagnostics must be on.", azVMBootLog},
		st{"Read what changed in the resource group in the last day.", azActivity},
	)
	cloudRunChecks = fixed(
		st{"Read the service's settings and conditions.", gcRunDescribe},
		st{"List the revisions: a new one that never became ready is a common cause.", gcRunRevisions},
		st{"Read the errors of the last hour.", gcRunLogs},
	)
)

var restartRecipes = map[string]recipe{
	"aws_ecs_service": fixed(
		st{"Record the task definition the service runs. You need it to go back.", awsECSTaskDefinition},
		st{"Start a new deployment: the tasks are replaced a few at a time.", awsECSRestart},
		st{"Wait until the service is stable.", awsECSWait},
		st{"Check the running count matches the desired count.", awsECSDescribe},
		st{"Rollback: a restart cannot be undone, and the recorded task definition is what already runs. If the new tasks fail because an image tag has moved, register a revision of it that names the old image digest, and deploy that: give it as <PREVIOUS_TASK_DEFINITION>.", awsECSRevert},
	),
	"aws_instance": fixed(
		st{"Check the current state and status checks.", awsEC2Status},
		st{"Reboot the instance. It stays on the same host and keeps its addresses.", awsEC2Reboot},
		st{"The reboot starts after the command returns, and the status checks can still read ok. After a few minutes, sign in to the instance and check that `uptime -s` is later than the reboot command.", ""},
		st{"Then check that both status checks pass.", awsEC2Wait},
		st{"Rollback: if it does not come back, stop it. This moves it to other hardware on the next start, and instance store data is lost: copy what you need first.", awsEC2Stop},
		st{"Rollback: wait until it has stopped.", awsEC2Stopped},
		st{"Rollback: start it again. A public address that is not an Elastic IP changes.", awsEC2Start},
	),
	"aws_autoscaling_group": fixed(
		st{"Check the instances are healthy enough to be replaced a few at a time.", awsASGInstances},
		st{"Replace the instances with new ones. Data on the old instances is lost: copy what you need first.", awsASGRefresh},
		st{"Check progress until it reads Successful.", awsASGRefreshStatus},
		st{"Rollback: cancel the refresh. Instances already replaced stay replaced.", awsASGRefreshCancel},
	),
	"aws_eks_cluster": fixed(append([]st{{"Point kubectl at the cluster.", awsEKSKubeconfig}}, kubeRestartLines...)...),

	"azurerm_linux_web_app":        webAppRestart,
	"azurerm_windows_web_app":      webAppRestart,
	"azurerm_linux_function_app":   functionAppRestart,
	"azurerm_windows_function_app": functionAppRestart,
	"azurerm_container_app": fixed(
		st{"List the revisions, inactive ones included, and note the active one.", azContainerRevisions},
		st{"Restart the active revision.", azContainerRestart},
		st{"Check it is running and healthy.", azContainerRevisions},
		st{"Rollback: activate the revision that was healthy before. This needs multiple revision mode, and it moves no traffic: set the traffic weight to that revision in the code.", azContainerActivate},
	),
	"azurerm_linux_virtual_machine":             vmRestart,
	"azurerm_windows_virtual_machine":           vmRestart,
	"azurerm_linux_virtual_machine_scale_set":   scaleSetRestart,
	"azurerm_windows_virtual_machine_scale_set": scaleSetRestart,
	"azurerm_kubernetes_cluster":                fixed(append([]st{{"Point kubectl at the cluster.", azAKSCredentials}}, kubeRestartLines...)...),

	"google_cloud_run_service":    cloudRunRestart,
	"google_cloud_run_v2_service": cloudRunRestart,
	"google_compute_instance": fixed(
		st{"Check the current status.", gcVMStatus},
		st{"Reset the instance. This is a hard power cycle: unsaved data in memory is lost.", gcVMReset},
		st{"Check it reads RUNNING. Then sign in and check that `uptime -s` is later than the reset command.", gcVMStatus},
		st{"Rollback: a reset cannot be undone. If the instance is stopped, start it.", gcVMStart},
	),
	"google_compute_instance_group_manager": fixed(
		st{"Check the instances are healthy enough to be restarted a few at a time.", gcMIGList},
		st{"Restart the instances in a rolling action.", gcMIGRestart},
		st{"Wait until the group is stable.", gcMIGWait},
		st{"Rollback: stop the rolling action. Instances already restarted stay restarted. This leaves the group's update type opportunistic: the next plan can show it.", gcMIGStop},
	),
	"google_compute_region_instance_group_manager": fixed(
		st{"Check the instances are healthy enough to be restarted a few at a time.", gcRegionMIGList},
		st{"Restart the instances in a rolling action.", gcRegionMIGRestart},
		st{"Wait until the group is stable.", gcRegionMIGWait},
		st{"Rollback: stop the rolling action. Instances already restarted stay restarted. This leaves the group's update type opportunistic: the next plan can show it.", gcRegionMIGStop},
	),
	"google_container_cluster": fixed(append([]st{{"Point kubectl at the cluster.", gcGKECredentials}}, kubeRestartLines...)...),
}

var kubeRestartLines = []st{
	{"List the pods and note their state.", kubePods},
	{"Restart the deployment: pods are replaced a few at a time.", kubeRestart},
	{"Wait until the rollout finishes.", kubeStatus},
	{"Rollback: a restart cannot be undone, and undoing the rollout would only remove the restart mark: it brings back no older image behind the same tag, ConfigMap or Secret. If the new pods fail, read why, then correct what changed since the old pods started.", ""},
}

var (
	webAppRestart = fixed(
		st{"Check the current state.", azWebShow},
		st{"Restart the app. Requests can fail while it starts.", azWebRestart},
		st{"Check it reads Running, then call it.", azWebShow},
		st{"Rollback: a restart cannot be undone. If the app stays stopped, start it.", azWebStart},
	)
	functionAppRestart = fixed(
		st{"Check the current state.", azFuncShow},
		st{"Restart the function app.", azFuncRestart},
		st{"Check it reads Running.", azFuncShow},
		st{"Rollback: a restart cannot be undone. If the app stays stopped, start it.", azFuncStart},
	)
	vmRestart = fixed(
		st{"Check the current state.", azVMStatus},
		st{"Restart the virtual machine.", azVMRestart},
		st{"Check it reads running.", azVMStatus},
		st{"Rollback: a restart cannot be undone. If the machine is stopped, start it.", azVMStart},
	)
	scaleSetRestart = fixed(
		st{"List the instances and pick one. Restart one at a time.", azVMSSInstances},
		st{"Restart it.", azVMSSRestart},
		st{"Check it has succeeded and passes its health check before the next one.", azVMSSInstances},
		st{"Rollback: a restart cannot be undone. If the instance is stopped, start it.", azVMSSStart},
	)
	cloudRunRestart = fixed(
		st{"List the revisions and note the one serving now.", gcRunRevisions},
		st{"Deploy a new revision by changing a label, which starts fresh instances. An image named by tag is resolved again, so it can run a newer image. The next Terraform plan may show the label: applying that deploys one more revision.", gcRunRestart},
		st{"Check the new revision is ready and serving. If the traffic is pinned to revisions, the new one gets none and nothing has restarted: move the traffic to it in the code.", gcRunRevisions},
		st{"Rollback: send all traffic to the revision that served before.", gcRunTraffic},
		st{"Rollback: once it is fixed, send traffic to the latest revision again. This replaces any traffic split: if the code sets one, apply the code instead.", gcRunLatest},
	)
)
