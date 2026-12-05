# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value.

## Resources

- `aws_autoscaling_group.web`
- `aws_ecs_service.api`

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ASG_NAME>` | Name of the Auto Scaling group. |
| `<DESIRED_CAPACITY>` | Number of instances to run. |
| `<DESIRED_COUNT>` | Number of tasks to run. |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<MAX_CAPACITY>` | Maximum number of tasks autoscaling starts. Keep it at or above the minimum. |
| `<MAX_SIZE>` | Maximum group size to set. Keep it at or above the desired capacity. |
| `<MIN_CAPACITY>` | Minimum number of tasks autoscaling keeps. Keep it at or below the maximum. |
| `<MIN_SIZE>` | Minimum group size to set. Keep it at or below the desired capacity. |

## Steps

1. `aws_autoscaling_group.web`: Record the current minimum, desired and maximum size. You need them to roll back.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].[MinSize,DesiredCapacity,MaxSize]" --output text
   ```

2. `aws_autoscaling_group.web`: Raise the bounds first if the new size is outside them.

   ```sh
   aws autoscaling update-auto-scaling-group --region eu-west-1 --auto-scaling-group-name <ASG_NAME> --min-size <MIN_SIZE> --max-size <MAX_SIZE>
   ```

3. `aws_autoscaling_group.web`: Set the desired capacity.

   ```sh
   aws autoscaling set-desired-capacity --region eu-west-1 --auto-scaling-group-name <ASG_NAME> --desired-capacity <DESIRED_CAPACITY>
   ```

4. `aws_autoscaling_group.web`: Check the group has the new capacity and the instances are InService.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].[MinSize,DesiredCapacity,MaxSize]" --output text
   ```

5. `aws_autoscaling_group.web`: Terraform: plan. A diff on capacity or size is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_autoscaling_group.web
   ```

6. `aws_autoscaling_group.web`: Rollback: set the desired capacity back first, then the bounds. If the recorded desired capacity is below the current minimum, lower the minimum first; the maximum cannot go below the desired capacity.

7. `aws_ecs_service.api`: Record the desired, running and pending counts. You need them to roll back.

   ```sh
   aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

8. `aws_appautoscaling_target.api`: The code declares autoscaling for this service, and it moves the desired count back inside its bounds, so a count set by hand does not hold. Record the bounds.

   ```sh
   aws application-autoscaling describe-scalable-targets --region eu-west-1 --service-namespace ecs --resource-ids service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --query "ScalableTargets[0].[MinCapacity,MaxCapacity]" --output text
   ```

9. `aws_appautoscaling_target.api`: To hold a different capacity, change the bounds instead of the desired count, and skip the next step.

   ```sh
   aws application-autoscaling register-scalable-target --region eu-west-1 --service-namespace ecs --scalable-dimension ecs:service:DesiredCount --resource-id service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --min-capacity <MIN_CAPACITY> --max-capacity <MAX_CAPACITY>
   ```

10. `aws_ecs_service.api`: Set the new desired count. If the service has an autoscaling policy, it will move the count again within its bounds.

    ```sh
    aws ecs update-service --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --desired-count <DESIRED_COUNT>
    ```

11. `aws_ecs_service.api`: Wait until the service is stable.

    ```sh
    aws ecs wait services-stable --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME>
    ```

12. `aws_ecs_service.api`: Check the running count reached the target.

    ```sh
    aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
    ```

13. `aws_ecs_service.api`: Terraform: plan. A diff on the desired count is your manual change. For a temporary change, leave it and revert it below. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_ecs_service.api
    ```

14. `aws_appautoscaling_target.api`: Terraform: plan the autoscaling target. A diff on its minimum or maximum is your manual change: change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_appautoscaling_target.api
    ```

15. `aws_appautoscaling_target.api`: Rollback: register the target again with the recorded bounds.

16. `aws_ecs_service.api`: Rollback: run the update again with the recorded count.
