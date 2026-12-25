# Restart a service

Restart one service, check it, and know the way back. Run the diagnosis first: a restart can remove the evidence.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. A value in angle brackets is not in the code or the inventory: fill it in from the table below. Each resource has its own steps; the same placeholder takes that resource's value. A step with a command says what it does: *Read* changes nothing in the cloud or the state, *Change* creates or alters something, *Destroy* deletes, overwrites, stops, promotes, unlocks or cannot be taken back.

## Resources

- `aws_autoscaling_group.web`
- `aws_ecs_service.api`
- `aws_eks_cluster.x`
- `aws_instance.x`

## Before you start

- Owner: Not recorded
- Escalation: Not recorded
- Last tested: Not recorded
- Service impact: Requests in progress can fail. A service with a single instance is down until it has restarted.
- Recovery targets: Not recorded

### Permissions needed

For the commands below, on the resources they name. Encrypted data can also need use of its key.

- AWS: `autoscaling:CancelInstanceRefresh`, `autoscaling:DescribeAutoScalingGroups`, `autoscaling:DescribeInstanceRefreshes`, `autoscaling:StartInstanceRefresh`, `ec2:DescribeInstanceStatus`, `ec2:DescribeInstances`, `ec2:RebootInstances`, `ec2:StartInstances`, `ec2:StopInstances`, `ecs:DescribeServices`, `ecs:UpdateService`, `eks:DescribeCluster`
- Kubernetes: Get and patch deployments; get, list and watch deployments; list pods

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<ASG_NAME>` | Name of the Auto Scaling group. |
| `<DEPLOYMENT_NAME>` | Name of the Kubernetes deployment. |
| `<ECS_CLUSTER_NAME>` | Name of the ECS cluster. |
| `<ECS_SERVICE_NAME>` | Name of the ECS service. |
| `<EKS_CLUSTER_NAME>` | Name of the EKS cluster. |
| `<INSTANCE_ID>` | ID of the virtual machine instance. |
| `<NAMESPACE>` | Kubernetes namespace of the service. |
| `<PREVIOUS_TASK_DEFINITION>` | Task definition revision to deploy, such as web:41. |

## Steps

1. `aws_autoscaling_group.web`: *Read.* Check the instances are healthy enough to be replaced a few at a time.

   ```sh
   aws autoscaling describe-auto-scaling-groups --region eu-west-1 --auto-scaling-group-names <ASG_NAME> --query "AutoScalingGroups[0].Instances[].[InstanceId,LifecycleState,HealthStatus]" --output table
   ```

   Expected: Each instance is InService and Healthy.

2. `aws_autoscaling_group.web`: *Destroy.* Replace the instances with new ones. Data on the old instances is lost: copy what you need first.

   ```sh
   aws autoscaling start-instance-refresh --region eu-west-1 --auto-scaling-group-name <ASG_NAME>
   ```

   Expected: An InstanceRefreshId is returned.

3. `aws_autoscaling_group.web`: *Read.* Check progress until it reads Successful.

   ```sh
   aws autoscaling describe-instance-refreshes --region eu-west-1 --auto-scaling-group-name <ASG_NAME>
   ```

   Expected: The newest refresh with its status and percentage complete.

4. `aws_ecs_service.api`: *Read.* Record the task definition the service runs. You need it to go back.

   ```sh
   aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].taskDefinition" --output text
   ```

   Expected: One task definition ARN. Note it.

5. `aws_ecs_service.api`: *Change.* Start a new deployment: the tasks are replaced a few at a time.

   ```sh
   aws ecs update-service --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --force-new-deployment
   ```

   Expected: The service is returned with a new deployment.

6. `aws_ecs_service.api`: *Read.* Wait until the service is stable.

   ```sh
   aws ecs wait services-stable --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME>
   ```

   Expected: The command returns with no output once the service is stable. If it gives up first (exit code 255), run it again.

7. `aws_ecs_service.api`: *Read.* Check the running count matches the desired count.

   ```sh
   aws ecs describe-services --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --services <ECS_SERVICE_NAME> --query "services[0].[desiredCount,runningCount,pendingCount]" --output text
   ```

   Expected: The desired, running and pending counts are printed.

8. `aws_eks_cluster.x`: *Read.* Point kubectl at the cluster.

   ```sh
   aws eks update-kubeconfig --region eu-west-1 --name <EKS_CLUSTER_NAME>
   ```

   Expected: "Updated context" or "Added new context" is printed. Check it names this cluster.

9. `aws_eks_cluster.x`: *Read.* List the pods and note their state.

   ```sh
   kubectl get pods --namespace <NAMESPACE>
   ```

   Expected: The pods with READY, STATUS and RESTARTS.

10. `aws_eks_cluster.x`: *Change.* Restart the deployment: pods are replaced a few at a time.

    ```sh
    kubectl rollout restart deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
    ```

    Expected: The deployment is reported as restarted.

11. `aws_eks_cluster.x`: *Read.* Wait until the rollout finishes.

    ```sh
    kubectl rollout status deployment/<DEPLOYMENT_NAME> --namespace <NAMESPACE>
    ```

    Expected: "successfully rolled out" is printed.

12. `aws_instance.x`: *Read.* Check the current state and status checks.

    ```sh
    aws ec2 describe-instance-status --region eu-west-1 --instance-ids <INSTANCE_ID> --include-all-instances
    ```

    Expected: running, with both status checks ok.

13. `aws_instance.x`: *Change.* Reboot the instance. It stays on the same host and keeps its addresses.

    ```sh
    aws ec2 reboot-instances --region eu-west-1 --instance-ids <INSTANCE_ID>
    ```

    Expected: The command returns with no output.

14. `aws_instance.x`: The reboot starts after the command returns, and the status checks can still read ok. After a few minutes, sign in to the instance and check that `uptime -s` is later than the reboot command.

15. `aws_instance.x`: *Read.* Then check that both status checks pass.

    ```sh
    aws ec2 wait instance-status-ok --region eu-west-1 --instance-ids <INSTANCE_ID>
    ```

    Expected: The command returns with no output once both checks pass. If it gives up first (exit code 255), run it again.

## Rolling back

Only to undo the steps above. These are not part of a normal run.

1. `aws_autoscaling_group.web`: *Change.* Cancel the refresh. Instances already replaced stay replaced.

   ```sh
   aws autoscaling cancel-instance-refresh --region eu-west-1 --auto-scaling-group-name <ASG_NAME>
   ```

   Expected: The id of the cancelled refresh is returned.

2. `aws_ecs_service.api`: *Change.* A restart cannot be undone, and the recorded task definition is what already runs. If the new tasks fail because an image tag has moved, register a revision of it that names the old image digest, and deploy that: give it as `<PREVIOUS_TASK_DEFINITION>`.

   ```sh
   aws ecs update-service --region eu-west-1 --cluster <ECS_CLUSTER_NAME> --service <ECS_SERVICE_NAME> --task-definition <PREVIOUS_TASK_DEFINITION> --force-new-deployment
   ```

   Expected: The service is returned with the recorded task definition.

3. `aws_eks_cluster.x`: A restart cannot be undone, and undoing the rollout would only remove the restart mark: it brings back no older image behind the same tag, ConfigMap or Secret. If the new pods fail, read why, then correct what changed since the old pods started.

4. `aws_instance.x`: *Destroy.* If it does not come back, stop it. This moves it to other hardware on the next start, and instance store data is lost: copy what you need first.

   ```sh
   aws ec2 stop-instances --region eu-west-1 --instance-ids <INSTANCE_ID>
   ```

   Expected: The state is stopping.

5. `aws_instance.x`: *Read.* Wait until it has stopped.

   ```sh
   aws ec2 wait instance-stopped --region eu-west-1 --instance-ids <INSTANCE_ID>
   ```

   Expected: The command returns with no output once the instance is stopped. If it gives up first (exit code 255), run it again.

6. `aws_instance.x`: *Change.* Start it again. A public address that is not an Elastic IP changes.

   ```sh
   aws ec2 start-instances --region eu-west-1 --instance-ids <INSTANCE_ID>
   ```

   Expected: The state is pending.
