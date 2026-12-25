# Monitoring: `staging`

What the code of `staging` declares to watch it. An alarm made by hand, or by another repository, is not seen here.

## Alarms

No alarm is declared for `staging`.

## Logs

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `aws_cloudwatch_log_group.api` | `aws_cloudwatch_log_group` | [`envs/staging/main.tf:92`](../../../envs/staging/main.tf#L92) | `aws_ecs_task_definition.api` |

```sh
aws logs describe-log-groups --region eu-west-1 --query "logGroups[?retentionInDays==null].logGroupName" --output table
```

## Databases and services with no alarm

No alarm in the code refers to these. An alarm that names one as plain text, not by a Terraform reference, is not matched.

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `aws_ecs_service.api` | `aws_ecs_service` | [`envs/staging/main.tf:141`](../../../envs/staging/main.tf#L141) | `aws_appautoscaling_target.api` |
| `module.database.aws_db_instance.this` | `aws_db_instance` | [`modules/database/main.tf:51`](../../../modules/database/main.tf#L51) | - |
