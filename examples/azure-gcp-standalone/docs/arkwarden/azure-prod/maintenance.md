# Maintenance calendar: `azure-prod`

What to review in `azure-prod` and how often. There is a row only for what the code declares. The intervals are defaults: set your own under `maintenance` in `arkwarden-runbooks.yaml`.

| Task | Every | Why |
| --- | --- | --- |
| [`drift-check`](#drift-check) | 7d | Changes made outside the code are undone or surprise you at the next apply. |
| [`provider-review`](#provider-review) | 90d | Old providers miss fixes, and a large jump is harder than several small ones. |
| [`state-check`](#state-check) | 90d | Without its state Terraform cannot manage what exists. |
| [`restore-test`](#restore-test) | 90d | A backup that has never been restored is not known to work. |
| [`secret-rotate`](#secret-rotate) | 90d | A secret that never changes stays usable by anyone who once saw it. |
| [`key-rotation-check`](#key-rotation-check) | 365d | Key rotation can be switched off, or never have been on. |
| [`alarm-review`](#alarm-review) | 90d | An alarm that cannot fire, or that nobody receives, protects nothing. |
| [`dns-review`](#dns-review) | 180d | A record that points at something removed can be taken over by someone else. |
| [`capacity-review`](#capacity-review) | 90d | Limits set for last year's load fail at this year's peak. |
| [`pipeline-secret-review`](#pipeline-secret-review) | 180d | A pipeline secret can change the estate from outside it. |

## drift-check

Plan each root module. Exit code 2 means the plan has changes: find out who made them.

```sh
terraform -chdir=envs/azure-prod plan -detailed-exitcode
```

## provider-review

Compare the versions in [delivery.md](delivery.md) with the current releases. Upgrade in a pull request and read its plan.

```sh
terraform -chdir=envs/azure-prod providers
```

## state-check

Check that the state can be read and that an older version of it can be brought back. Procedure: [`state-recover`](runbooks/state-recover.md).

```sh
terraform -chdir=envs/azure-prod state list
```

## restore-test

Restore into a new resource, check the data, then remove it. Procedure: [`db-restore`](runbooks/db-restore.md), [`storage-restore`](runbooks/storage-restore.md).

## secret-rotate

Rotate each secret listed in [access.md](access.md). Procedure: [`secret-rotate`](runbooks/secret-rotate.md).

```sh
az keyvault secret list --vault-name <KEY_VAULT_NAME> --query "[].{name:name,expires:attributes.expires}" --output table
```

## key-rotation-check

Check the rotation setting and date of each key listed in [access.md](access.md). Procedure: [`key-rotate`](runbooks/key-rotate.md).

## alarm-review

Check that each alarm has data and someone to tell, and look at what [monitoring.md](monitoring.md) lists with no alarm.

## dns-review

Check that each record in the zones listed in [network.md](network.md) still has a target you own. Procedure: [`dns-change`](runbooks/dns-change.md).

```sh
az network private-dns zone list --subscription <SUBSCRIPTION_ID> --output table
```

## capacity-review

Compare the peak load with the capacity and the maximum of each service. Procedure: [`service-scale`](runbooks/service-scale.md).

## pipeline-secret-review

For each secret name in [delivery.md](delivery.md), check that it is still needed and when it was last changed.

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<KEY_VAULT_NAME>` | Name of the Key Vault. |
| `<SUBSCRIPTION_ID>` | Azure subscription ID or name; the model does not carry one for this resource. |
