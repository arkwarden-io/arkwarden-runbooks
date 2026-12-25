# Monitoring: `prod`

What the code of `prod` declares to watch it. An alarm made by hand, or by another repository, is not seen here.

## Alarms

| Address | Type | Declared in | Refers to |
| --- | --- | --- | --- |
| `module.database.aws_cloudwatch_metric_alarm.cpu` | `aws_cloudwatch_metric_alarm` | [`modules/database/main.tf:90`](../../../modules/database/main.tf#L90) | `module.database.aws_db_instance.this` |

```sh
aws cloudwatch describe-alarms --region <REGION> --query "MetricAlarms[].{name:AlarmName,state:StateValue,actions:AlarmActions}" --output table
```

## Logs

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.service.aws_cloudwatch_log_group.this` | `aws_cloudwatch_log_group` | [`modules/service/main.tf:14`](../../../modules/service/main.tf#L14) | `module.service.aws_ecs_task_definition.this` |

```sh
aws logs describe-log-groups --region <REGION> --query "logGroups[?retentionInDays==null].logGroupName" --output table
```

## Databases and services with no alarm

No alarm in the code refers to these. An alarm that names one as plain text, not by a Terraform reference, is not matched.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.service.aws_ecs_service.this` | `aws_ecs_service` | [`modules/service/main.tf:179`](../../../modules/service/main.tf#L179) | `module.service.aws_appautoscaling_target.this` |
| `module.service.aws_lb.this` | `aws_lb` | [`modules/service/main.tf:113`](../../../modules/service/main.tf#L113) | `module.service.aws_lb_listener.https` |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
