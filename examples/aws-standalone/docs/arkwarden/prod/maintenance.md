# Maintenance calendar: `prod`

What to review in `prod` and how often. There is a row only for what the code declares. The intervals are defaults: set your own under `maintenance` in `arkwarden-runbooks.yaml`.

| Task | Every | Why |
| --- | --- | --- |
| [`drift-check`](#drift-check) | 7d | Changes made outside the code are undone or surprise you at the next apply. |
| [`provider-review`](#provider-review) | 90d | Old providers miss fixes, and a large jump is harder than several small ones. |
| [`state-check`](#state-check) | 90d | Without its state Terraform cannot manage what exists. |
| [`restore-test`](#restore-test) | 90d | A backup that has never been restored is not known to work. |
| [`secret-rotate`](#secret-rotate) | 90d | A secret that never changes stays usable by anyone who once saw it. |
| [`key-rotation-check`](#key-rotation-check) | 365d | Key rotation can be switched off, or never have been on. |
| [`cert-expiry-check`](#cert-expiry-check) | 30d | An expired certificate stops traffic, and automatic renewal can fail without notice. |
| [`access-review`](#access-review) | 90d | Permissions grow and are rarely taken back. |
| [`alarm-review`](#alarm-review) | 90d | An alarm that cannot fire, or that nobody receives, protects nothing. |
| [`log-retention-review`](#log-retention-review) | 180d | Logs kept for ever cost money; logs kept too briefly are gone when needed. |
| [`capacity-review`](#capacity-review) | 90d | Limits set for last year's load fail at this year's peak. |
| [`pipeline-secret-review`](#pipeline-secret-review) | 180d | A pipeline secret can change the estate from outside it. |

## drift-check

Plan each root module. Exit code 2 means the plan has changes: find out who made them.

```sh
terraform -chdir=envs/prod plan -detailed-exitcode
```

## provider-review

Compare the versions in [delivery.md](delivery.md) with the current releases. Upgrade in a pull request and read its plan.

```sh
terraform -chdir=envs/prod providers
```

## state-check

Check that the state can be read and that an older version of it can be brought back. Procedure: [`state-recover`](runbooks/state-recover.md).

```sh
terraform -chdir=envs/prod state list
```

## restore-test

Restore into a new resource, check the data, then remove it. Procedure: [`db-restore`](runbooks/db-restore.md), [`storage-restore`](runbooks/storage-restore.md).

## secret-rotate

Rotate each secret listed in [access.md](access.md). Procedure: [`secret-rotate`](runbooks/secret-rotate.md).

```sh
aws secretsmanager list-secrets --region <REGION> --query "SecretList[].{name:Name,rotation:RotationEnabled,lastRotated:LastRotatedDate}" --output table
```

## key-rotation-check

Check the rotation setting and date of each key listed in [access.md](access.md). Procedure: [`key-rotate`](runbooks/key-rotate.md).

## cert-expiry-check

Read the expiry dates. Renew what is due. Procedure: [`cert-renew`](runbooks/cert-renew.md).

```sh
aws acm list-certificates --region <REGION> --query "CertificateSummaryList[].{domain:DomainName,expires:NotAfter,status:Status}" --output table
```

## access-review

Review each identity in [access.md](access.md): what it may do, and whether it is still used.

```sh
aws iam list-roles --query "Roles[].{name:RoleName,created:CreateDate}" --output table
aws iam get-role --role-name <ROLE_NAME> --query Role.RoleLastUsed
```

## alarm-review

Check that each alarm has data and someone to tell, and look at what [monitoring.md](monitoring.md) lists with no alarm.

```sh
aws cloudwatch describe-alarms --region <REGION> --query "MetricAlarms[].{name:AlarmName,state:StateValue,actions:AlarmActions}" --output table
```

## log-retention-review

Check how long each log store keeps its data.

```sh
aws logs describe-log-groups --region <REGION> --query "logGroups[?retentionInDays==null].logGroupName" --output table
```

## capacity-review

Compare the peak load with the capacity and the maximum of each service. Procedure: [`service-scale`](runbooks/service-scale.md).

## pipeline-secret-review

For each secret name in [delivery.md](delivery.md), check that it is still needed and when it was last changed.

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
| `<ROLE_NAME>` | Name of the IAM role. |
