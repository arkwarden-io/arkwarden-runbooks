# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_ecs_service.api`

## Before you start

- Owner: payments-platform
- Escalation: On-call engineer (https://example.com/oncall), then Head of platform (platform-lead@example.com)
- Last tested: Not recorded
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- AWS: `ecs:DescribeServices`, `ecs:DescribeTasks`, `ecs:ListTasks`, `logs:FilterLogEvents`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<LOG_GROUP_NAME>` | Name of the log group the service writes to. |
| `<TASK_ARN>` | ARN of a stopped task, from the list. |

## Steps

1. `aws_ecs_service.api`: *Read.* Check desired, running and pending counts.

   ```sh
   aws ecs describe-services --region eu-west-2 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

   Expected: The desired, running and pending counts are printed.

2. `aws_ecs_service.api`: *Read.* Read the last service events: placement, health check and image errors show here.

   ```sh
   aws ecs describe-services --region eu-west-2 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].events[:10].[createdAt,message]" --output text
   ```

   Expected: Up to ten events, newest first.

3. `aws_ecs_service.api`: *Read.* List recently stopped tasks.

   ```sh
   aws ecs list-tasks --region eu-west-2 --cluster <ECS_CLUSTER_NAME> --service-name <ECS_SERVICE_NAME> --desired-status STOPPED
   ```

   Expected: Task ARNs. An empty list means no task stopped recently.

4. `aws_ecs_service.api`: *Read.* Read why one of them stopped.

   ```sh
   aws ecs describe-tasks --region eu-west-2 --cluster <ECS_CLUSTER_NAME> --tasks <TASK_ARN> --query "tasks[].[stoppedReason,containers[].reason]"
   ```

   Expected: Why the task and its containers stopped.

5. `aws_ecs_service.api`: *Read.* Read the logs of the last hour.

   ```sh
   aws logs tail <LOG_GROUP_NAME> --region eu-west-2 --since 1h
   ```

   Expected: The log lines of the last hour. No output means nothing was written.
