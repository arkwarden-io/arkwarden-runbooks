# Monitoring: `production`

What the code of `production` declares to watch it. An alarm made by hand, or by another repository, is not seen here.

## Alarms

No alarm is declared for `production`.

## Logs

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `aws_cloudwatch_log_group.api` | `aws_cloudwatch_log_group` | [`envs/prod/main.tf:97`](../../../envs/prod/main.tf#L97) | `aws_ecs_task_definition.api` |

```sh
aws logs describe-log-groups --region eu-west-2 --query "logGroups[?retentionInDays==null].logGroupName" --output table
```

## Databases and services with no alarm

No alarm in the code refers to these. An alarm that names one as plain text, not by a Terraform reference, is not matched.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `aws_db_instance.replica` | `aws_db_instance` | [`envs/prod/main.tf:178`](../../../envs/prod/main.tf#L178) | - |
| `aws_ecs_service.api` | `aws_ecs_service` | [`envs/prod/main.tf:146`](../../../envs/prod/main.tf#L146) | `aws_appautoscaling_target.api` |
| `module.database.aws_db_instance.this` | `aws_db_instance` | [`modules/database/main.tf:51`](../../../modules/database/main.tf#L51) | `aws_db_instance.replica` |
