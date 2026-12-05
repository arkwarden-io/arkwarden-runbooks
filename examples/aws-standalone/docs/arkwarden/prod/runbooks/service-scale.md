# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `module.service.aws_ecs_service.this`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<DESIRED_COUNT>` | Number of tasks to run. |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<MAX_CAPACITY>` | Maximum number of tasks autoscaling starts. Keep it at or above the minimum. |
| `<MIN_CAPACITY>` | Minimum number of tasks autoscaling keeps. Keep it at or below the maximum. |
| `<REGION>` | Region of the resource; the model does not carry one for it. |

## Steps

1. `module.service.aws_ecs_service.this`: Record the desired, running and pending counts. You need them to roll back.

   ```sh
   aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

2. `module.service.aws_appautoscaling_target.this`: The code declares autoscaling for this service, and it moves the desired count back inside its bounds, so a count set by hand does not hold. Record the bounds.

   ```sh
   aws application-autoscaling describe-scalable-targets --region <REGION> --service-namespace ecs --resource-ids service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --query "ScalableTargets[0].[MinCapacity,MaxCapacity]" --output text
   ```

3. `module.service.aws_appautoscaling_target.this`: To hold a different capacity, change the bounds instead of the desired count, and skip the next step.

   ```sh
   aws application-autoscaling register-scalable-target --region <REGION> --service-namespace ecs --scalable-dimension ecs:service:DesiredCount --resource-id service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --min-capacity <MIN_CAPACITY> --max-capacity <MAX_CAPACITY>
   ```

4. `module.service.aws_ecs_service.this`: Set the new desired count. If the service has an autoscaling policy, it will move the count again within its bounds.

   ```sh
   aws ecs update-service --region <REGION> --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --desired-count <DESIRED_COUNT>
   ```

5. `module.service.aws_ecs_service.this`: Wait until the service is stable.

   ```sh
   aws ecs wait services-stable --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME>
   ```

6. `module.service.aws_ecs_service.this`: Check the running count reached the target.

   ```sh
   aws ecs describe-services --region <REGION> --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

7. `module.service.aws_ecs_service.this`: Terraform: plan. A diff on the desired count is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=module.service.aws_ecs_service.this
   ```

8. `module.service.aws_appautoscaling_target.this`: Terraform: plan the autoscaling target. A diff on its minimum or maximum is your manual change: change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=module.service.aws_appautoscaling_target.this
   ```

9. `module.service.aws_appautoscaling_target.this`: Rollback: register the target again with the recorded bounds.

10. `module.service.aws_ecs_service.this`: Rollback: run the update again with the recorded count.
