# Scale a service

Change capacity by hand, then bring the code in line so the next apply does not undo it.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_autoscaling_group.web`
- `aws_ecs_service.api`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Scaling out adds capacity without interruption. Scaling in can end requests in progress, and some changes restart instances.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- Terraform: Read the root module's resources through its providers; read the state
- AWS: `application-autoscaling:DescribeScalableTargets`, `application-autoscaling:RegisterScalableTarget`, `autoscaling:DescribeAutoScalingGroups`, `autoscaling:SetDesiredCapacity`, `autoscaling:UpdateAutoScalingGroup`, `ecs:DescribeServices`, `ecs:UpdateService`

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

1. `aws_autoscaling_group.web`: *Read.* Record the current minimum, desired and maximum size. You need them to roll back.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].[MinSize,DesiredCapacity,MaxSize]" --output text
   ```

   Expected: The minimum, desired and maximum sizes are printed.

2. `aws_autoscaling_group.web`: *Change.* Raise the bounds first if the new size is outside them.

   ```sh
   aws autoscaling update-auto-scaling-group --region eu-west-1 --auto-scaling-group-name <ASG_NAME> --min-size <MIN_SIZE> --max-size <MAX_SIZE>
   ```

   Expected: The command returns with no output.

3. `aws_autoscaling_group.web`: *Change.* Set the desired capacity.

   ```sh
   aws autoscaling set-desired-capacity --region eu-west-1 --auto-scaling-group-name <ASG_NAME> --desired-capacity <DESIRED_CAPACITY>
   ```

   Expected: The command returns with no output; instances start or stop over the next minutes.

4. `aws_autoscaling_group.web`: *Read.* Check the group has the new capacity and the instances are InService.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].[MinSize,DesiredCapacity,MaxSize]" --output text
   ```

   Expected: The minimum, desired and maximum sizes are printed.

5. `aws_autoscaling_group.web`: *Read.* Terraform: plan. A diff on capacity or size is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

   ```sh
   terraform -chdir=envs/prod plan -target=aws_autoscaling_group.web
   ```

   Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

6. `aws_ecs_service.api`: *Read.* Record the desired, running and pending counts. You need them to roll back.

   ```sh
   aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

   Expected: The desired, running and pending counts are printed.

7. `aws_appautoscaling_target.api`: *Read.* The code declares autoscaling for this service, and it moves the desired count back inside its bounds, so a count set by hand does not hold. Record the bounds.

   ```sh
   aws application-autoscaling describe-scalable-targets --region eu-west-1 --service-namespace ecs --resource-ids service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --query "ScalableTargets[0].[MinCapacity,MaxCapacity]" --output text
   ```

   Expected: The minimum and maximum capacity are printed.

8. `aws_appautoscaling_target.api`: *Change.* To hold a different capacity, change the bounds instead of the desired count, and skip the next step.

   ```sh
   aws application-autoscaling register-scalable-target --region eu-west-1 --service-namespace ecs --scalable-dimension ecs:service:DesiredCount --resource-id service/<ECS_CLUSTER_NAME>/<ECS_SERVICE_NAME> --min-capacity <MIN_CAPACITY> --max-capacity <MAX_CAPACITY>
   ```

   Expected: The command ends without an error.

9. `aws_ecs_service.api`: *Change.* Set the new desired count. If the service has an autoscaling policy, it will move the count again within its bounds.

   ```sh
   aws ecs update-service --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --desired-count <DESIRED_COUNT>
   ```

   Expected: The service is returned with the new desired count.

10. `aws_ecs_service.api`: *Read.* Wait until the service is stable.

    ```sh
    aws ecs wait services-stable --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME>
    ```

    Expected: The command returns with no output once the service is stable. If it gives up first (exit code 255), run it again.

11. `aws_ecs_service.api`: *Read.* Check the running count reached the target.

    ```sh
    aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
    ```

    Expected: The desired, running and pending counts are printed.

12. `aws_ecs_service.api`: *Read.* Terraform: plan. A diff on the desired count is your manual change. For a temporary change, leave it and undo it as Rolling back says. For a permanent one, change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_ecs_service.api
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

13. `aws_appautoscaling_target.api`: *Read.* Terraform: plan the autoscaling target. A diff on its minimum or maximum is your manual change: change the code to match, or the next apply undoes it.

    ```sh
    terraform -chdir=envs/prod plan -target=aws_appautoscaling_target.api
    ```

    Expected: The plan ends without an error. Compare every change it lists with what the step says to expect.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_autoscaling_group.web`: Set the desired capacity back first, then the bounds. If the recorded desired capacity is below the current minimum, lower the minimum first. A new maximum under the desired capacity lowers it to match.

2. `aws_appautoscaling_target.api`: Register the target again with the recorded bounds.

3. `aws_ecs_service.api`: Run the update again with the recorded count.
