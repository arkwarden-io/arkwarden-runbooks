# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.service.aws_ecs_service.this`
- `module.service.aws_lb.this`
- `module.service.aws_lb_target_group.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- AWS: `ecs:DescribeServices`, `ecs:DescribeTasks`, `ecs:ListTasks`, `elasticloadbalancing:DescribeLoadBalancers`, `elasticloadbalancing:DescribeTargetHealth`, `logs:FilterLogEvents`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<LOAD_BALANCER_ARN>` | ARN of the load balancer. |
| `<LOG_GROUP_NAME>` | Name of the log group the service writes to. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<TARGET_GROUP_ARN>` | ARN of the target group. |
| `<TASK_ARN>` | ARN of a stopped task, from the list. |

## Steps

1. `module.service.aws_ecs_service.this`: *Read.* Check desired, running and pending counts.

   ```sh
   aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

   Expected: The desired, running and pending counts are printed.

2. `module.service.aws_ecs_service.this`: *Read.* Read the last service events: placement, health check and image errors show here.

   ```sh
   aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].events[:10].[createdAt,message]" --output text
   ```

   Expected: Up to ten events, newest first.

3. `module.service.aws_ecs_service.this`: *Read.* List recently stopped tasks.

   ```sh
   aws ecs list-tasks --region <REGION> --cluster <ECS_CLUSTER_NAME> --service-name <ECS_SERVICE_NAME> --desired-status STOPPED
   ```

   Expected: Task ARNs. An empty list means no task stopped recently.

4. `module.service.aws_ecs_service.this`: *Read.* Read why one of them stopped.

   ```sh
   aws ecs describe-tasks --region <REGION> --cluster <ECS_CLUSTER_NAME> --tasks <TASK_ARN> --query "tasks[].[stoppedReason,containers[].reason]"
   ```

   Expected: Why the task and its containers stopped.

5. `module.service.aws_ecs_service.this`: *Read.* Read the logs of the last hour.

   ```sh
   aws logs tail <LOG_GROUP_NAME> --region <REGION> --since 1h
   ```

   Expected: The log lines of the last hour. No output means nothing was written.

6. `module.service.aws_lb.this`: *Read.* Check the load balancer is active. Then check the health of its target groups.

   ```sh
   aws elbv2 describe-load-balancers --region <REGION> --load-balancer-arns <LOAD_BALANCER_ARN> --query "LoadBalancers[0].State"
   ```

   Expected: The state code is active.

7. `module.service.aws_lb_target_group.this`: *Read.* Check which targets are healthy and why the others are not.

   ```sh
   aws elbv2 describe-target-health --region <REGION> --target-group-arn <TARGET_GROUP_ARN>
   ```

   Expected: Each target with its health and, if unhealthy, the reason.
