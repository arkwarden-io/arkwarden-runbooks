# Restart a service

Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `module.service.aws_ecs_service.this`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Requests in progress can fail. A service with a single instance is down until it has restarted.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- AWS: `ecs:DescribeServices`, `ecs:UpdateService`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<PREVIOUS_TASK_DEFINITION>` | Task definition revision to deploy, such as web:41. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `module.service.aws_ecs_service.this`: *Read.* Record the task definition the service runs. You need it to go back.

   ```sh
   aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].taskDefinition" --output text
   ```

   Expected: One task definition ARN. Note it.

2. `module.service.aws_ecs_service.this`: *Change.* Start a new deployment: the tasks are replaced a few at a time.

   ```sh
   aws ecs update-service --region <REGION> --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --force-new-deployment
   ```

   Expected: The service is returned with a new deployment.

3. `module.service.aws_ecs_service.this`: *Read.* Wait until the service is stable.

   ```sh
   aws ecs wait services-stable --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME>
   ```

   Expected: The command returns with no output once the service is stable. If it gives up first (exit code 255), run it again.

4. `module.service.aws_ecs_service.this`: *Read.* Check the running count matches the desired count.

   ```sh
   aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

   Expected: The desired, running and pending counts are printed.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `module.service.aws_ecs_service.this`: *Change.* A restart cannot be undone, and the recorded task definition is what already runs. If the new tasks fail because an image tag has moved, register a revision of it that names the old image digest, and deploy that: give it as `<PREVIOUS_TASK_DEFINITION>`.

   ```sh
   aws ecs update-service --region <REGION> --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --task-definition <PREVIOUS_TASK_DEFINITION> --force-new-deployment
   ```

   Expected: The service is returned with the recorded task definition.
