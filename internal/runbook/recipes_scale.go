// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package runbook

import "github.com/arkwarden-io/arkwarden-runbooks/internal/estate"

var scaleRecipes = map[string]recipe{
	"aws_autoscaling_group":                awsASG,
	"aws_ecs_service":                      awsECS,
	"azurerm_kubernetes_cluster":           azureAKS,
	"azurerm_kubernetes_cluster_node_pool": azureAKS,
	"azurerm_service_plan":                 azurePlan,
	"azurerm_app_service_plan":             azurePlan,
	"google_container_cluster":             googleGKE,
	"google_container_node_pool":           googleGKE,
	"google_cloud_run_service":             googleRun,
	"google_cloud_run_v2_service":          googleRun,
}

// codeCatchUp is the Terraform step every scale-out ends with.
func codeCatchUp(r estate.Resource, what string) Step {
	return cmd(r, "Terraform: plan. A diff on "+what+" is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.", tfPlanTarget)
}

func awsASG(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the current minimum, desired and maximum size. You need them to roll back.", awsASGDescribe),
		cmd(r, "Raise the bounds first if the new size is outside them.", awsASGBounds),
		cmd(r, "Set the desired capacity.", awsASGDesired),
		cmd(r, "Check the group has the new capacity and the instances are InService.", awsASGDescribe),
		codeCatchUp(r, "capacity or size"),
		note(r, "Rollback: run the two commands above again with the recorded values, bounds first when shrinking below them."),
	}
}

func awsECS(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the desired, running and pending counts. You need them to roll back.", awsECSDescribe),
		cmd(r, "Set the new desired count. If the service has an autoscaling policy, it will move the count again within its bounds.", awsECSUpdate),
		cmd(r, "Wait until the service is stable.", awsECSWait),
		cmd(r, "Check the running count reached the target.", awsECSDescribe),
		codeCatchUp(r, "the desired count"),
		note(r, "Rollback: run the update again with the recorded count."),
	}
}

func azureAKS(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the node count, bounds and whether the autoscaler is on. You need them to roll back.", azAKSShow),
		cmd(r, "Set the node count. This fails while the autoscaler is on.", azAKSScale),
		cmd(r, "With the autoscaler on, change its bounds instead.", azAKSBounds),
		cmd(r, "Check the pool has the new count.", azAKSShow),
		codeCatchUp(r, "the node count or bounds"),
		note(r, "Rollback: run the same command again with the recorded values."),
	}
}

func azurePlan(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the SKU and worker count. You need them to roll back.", azPlanShow),
		cmd(r, "Set the number of workers. Changing the SKU needs a different command and may restart apps.", azPlanScale),
		cmd(r, "Check the plan has the new worker count.", azPlanShow),
		codeCatchUp(r, "the SKU capacity"),
		note(r, "Rollback: run the update again with the recorded worker count."),
	}
}

func googleGKE(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the node count and autoscaling bounds of the pool. You need them to roll back.", gcGKEDescribe),
		cmd(r, "Resize the pool. On a regional cluster the count is per zone. This does not work on a pool the autoscaler manages.", gcGKEResize),
		cmd(r, "With the autoscaler on, change its bounds instead. Counts are per zone.", gcGKEBounds),
		cmd(r, "Check the pool has the new size.", gcGKEDescribe),
		codeCatchUp(r, "the node count or autoscaling"),
		note(r, "Rollback: run the same command again with the recorded values."),
	}
}

func googleRun(r estate.Resource) []Step {
	return []Step{
		cmd(r, "Record the current scaling settings. You need them to roll back.", gcRunDescribe),
		cmd(r, "Set the instance bounds. This deploys a new revision.", gcRunUpdate),
		cmd(r, "Check the new revision is serving and carries the bounds.", gcRunDescribe),
		codeCatchUp(r, "the scaling settings"),
		note(r, "Rollback: run the update again with the recorded values, or route traffic back to the previous revision."),
	}
}
