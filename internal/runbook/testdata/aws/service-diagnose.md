# Diagnose a failing service

First checks, all read-only. Note what you see and when before you change anything.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_autoscaling_group.web`
- `aws_ecs_service.api`
- `aws_eks_cluster.x`
- `aws_instance.x`
- `aws_lambda_function.x`
- `aws_lb.x`
- `aws_lb_target_group.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: None: the checks only read.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- AWS: `autoscaling:DescribeAutoScalingGroups`, `autoscaling:DescribeScalingActivities`, `ec2:DescribeInstanceStatus`, `ec2:GetConsoleOutput`, `ecs:DescribeServices`, `ecs:DescribeTasks`, `ecs:ListTasks`, `eks:DescribeCluster`, `elasticloadbalancing:DescribeLoadBalancers`, `elasticloadbalancing:DescribeTargetHealth`, `lambda:GetFunctionConfiguration`, `logs:FilterLogEvents`
- Kubernetes: Get pods and list events; get pods and pods/log; list events; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ASG_NAME>` | Name of the Auto Scaling group. |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<EKS_CLUSTER_NAME>` | Name of the EKS cluster. |
| `<FUNCTION_NAME>` | Name of the function. |
| `<INSTANCE_ID>` | ID of the virtual machine instance. |
| `<LOAD_BALANCER_ARN>` | ARN of the load balancer. |
| `<LOG_GROUP_NAME>` | Name of the log group the service writes to. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<POD_NAME>` | Name of a failing pod, from the pod list. |
| `<TARGET_GROUP_ARN>` | ARN of the target group. |
| `<TASK_ARN>` | ARN of a stopped task, from the list. |

## Steps

1. `aws_autoscaling_group.web`: *Read.* Check each instance's lifecycle state and health.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].Instances[].[InstanceId,LifecycleState,HealthStatus]" --output table
   ```

   Expected: Each instance is InService and Healthy.

2. `aws_autoscaling_group.web`: *Read.* Read the last scaling activities: launch failures show here.

   ```sh
   aws autoscaling describe-scaling-activities --region eu-west-1 --auto-scaling-group-name <ASG_NAME> --max-items 10
   ```

   Expected: The last activities with their status and cause.

3. `aws_ecs_service.api`: *Read.* Check desired, running and pending counts.

   ```sh
   aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

   Expected: The desired, running and pending counts are printed.

4. `aws_ecs_service.api`: *Read.* Read the last service events: placement, health check and image errors show here.

   ```sh
   aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].events[:10].[createdAt,message]" --output text
   ```

   Expected: Up to ten events, newest first.

5. `aws_ecs_service.api`: *Read.* List recently stopped tasks.

   ```sh
   aws ecs list-tasks --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --service-name <ECS_SERVICE_NAME> --desired-status STOPPED
   ```

   Expected: Task ARNs. An empty list means no task stopped recently.

6. `aws_ecs_service.api`: *Read.* Read why one of them stopped.

   ```sh
   aws ecs describe-tasks --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --tasks <TASK_ARN> --query "tasks[].[stoppedReason,containers[].reason]"
   ```

   Expected: Why the task and its containers stopped.

7. `aws_ecs_service.api`: *Read.* Read the logs of the last hour.

   ```sh
   aws logs tail <LOG_GROUP_NAME> --region eu-west-1 --since 1h
   ```

   Expected: The log lines of the last hour. No output means nothing was written.

8. `aws_eks_cluster.x`: *Read.* Check the cluster status and its health issues.

   ```sh
   aws eks describe-cluster --region eu-west-1 --name <EKS_CLUSTER_NAME> --query "cluster.[status,version,health]"
   ```

   Expected: ACTIVE, the version and an empty list of health issues.

9. `aws_eks_cluster.x`: *Read.* Point kubectl at the cluster. This changes your kubeconfig only.

   ```sh
   aws eks update-kubeconfig --region eu-west-1 --name <EKS_CLUSTER_NAME>
   ```

   Expected: "Updated context" or "Added new context" is printed. Check it names this cluster.

10. `aws_eks_cluster.x`: *Read.* List the pods and look for ones not Running or restarting often.

    ```sh
    kubectl get pods --namespace <NAMESPACE>
    ```

    Expected: The pods with READY, STATUS and RESTARTS.

11. `aws_eks_cluster.x`: *Read.* Read the events of the namespace.

    ```sh
    kubectl get events --namespace <NAMESPACE> --sort-by=.lastTimestamp
    ```

    Expected: The recent events, newest last. No resources found means there are none.

12. `aws_eks_cluster.x`: *Read.* Describe a failing pod.

    ```sh
    kubectl describe pod <POD_NAME> --namespace <NAMESPACE>
    ```

    Expected: The pod's state, its last state and its events.

13. `aws_eks_cluster.x`: *Read.* Read the log of its previous run.

    ```sh
    kubectl logs <POD_NAME> --namespace <NAMESPACE> --previous
    ```

    Expected: The log of the previous container. An error saying there is none means it has not restarted.

14. `aws_instance.x`: *Read.* Check the instance state and both status checks.

    ```sh
    aws ec2 describe-instance-status --region eu-west-1 --instance-ids <INSTANCE_ID> --include-all-instances
    ```

    Expected: running, with both status checks ok.

15. `aws_instance.x`: *Read.* Read the console output for boot and kernel errors.

    ```sh
    aws ec2 get-console-output --region eu-west-1 --instance-id <INSTANCE_ID> --latest --output text
    ```

    Expected: The console output of the instance.

16. `aws_lambda_function.x`: *Read.* Check the state and the result of the last update.

    ```sh
    aws lambda get-function-configuration --region eu-west-1 --function-name <FUNCTION_NAME> --query "[State,LastUpdateStatus,LastUpdateStatusReason,LastModified]"
    ```

    Expected: Active and Successful, unless something is wrong.

17. `aws_lambda_function.x`: *Read.* Read the logs of the last hour. The log group is usually /aws/lambda/ and the function name.

    ```sh
    aws logs tail <LOG_GROUP_NAME> --region eu-west-1 --since 1h
    ```

    Expected: The log lines of the last hour. No output means nothing was written.

18. `aws_lb.x`: *Read.* Check the load balancer is active. Then check the health of its target groups.

    ```sh
    aws elbv2 describe-load-balancers --region eu-west-1 --load-balancer-arns <LOAD_BALANCER_ARN> --query "LoadBalancers[0].State"
    ```

    Expected: The state code is active.

19. `aws_lb_target_group.x`: *Read.* Check which targets are healthy and why the others are not.

    ```sh
    aws elbv2 describe-target-health --region eu-west-1 --target-group-arn <TARGET_GROUP_ARN>
    ```

    Expected: Each target with its health and, if unhealthy, the reason.
