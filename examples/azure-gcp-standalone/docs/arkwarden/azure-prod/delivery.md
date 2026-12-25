# Delivery: `azure-prod`

How `azure-prod` is changed: its root modules, what each needs and what runs them. All of it is read from the repository. No default value and no backend setting is shown.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. Review the plan before the apply.

## Root module: `envs/azure-prod`

- State backend: `azurerm`.
- Engine version `>= 1.9`, set in [`envs/azure-prod/versions.tf:2`](../../../envs/azure-prod/versions.tf#L2).
- Dependency lock file: none in the repository, so provider versions can differ between runs.

### Plan and apply

```sh
terraform -chdir=envs/azure-prod init
terraform -chdir=envs/azure-prod plan -out=<PLAN_FILE>
terraform -chdir=envs/azure-prod apply <PLAN_FILE>
```

### Providers

| Provider | Constraint | Locked version |
| --- | --- | --- |
| `hashicorp/azurerm` | `~> 5.0` | - |

### Input variables

| Name | Type | Needed | Sensitive | Declared in | Description |
| --- | --- | --- | --- | --- | --- |
| `location` | `string` | optional | no | [`envs/azure-prod/variables.tf:6`](../../../envs/azure-prod/variables.tf#L6) | Azure region. |
| `secret_officer_object_id` | `string` | required | no | [`envs/azure-prod/variables.tf:17`](../../../envs/azure-prod/variables.tf#L17) | Object ID of the group that manages secrets and keys. |
| `subscription_id` | `string` | required | no | [`envs/azure-prod/variables.tf:1`](../../../envs/azure-prod/variables.tf#L1) | Subscription the environment is deployed to. |
| `tenant_id` | `string` | required | no | [`envs/azure-prod/variables.tf:12`](../../../envs/azure-prod/variables.tf#L12) | Entra tenant that owns the key vault. |

## Pipelines

The pipeline files of the repository. They are not split by environment. Secrets are listed by name only.

| File | System | Name | Triggers | Environments | Secret names |
| --- | --- | --- | --- | --- | --- |
| [`azure-pipelines.yml`](../../../azure-pipelines.yml) | Azure Pipelines | - | push (main) | azure-prod | `ARM_CLIENT_SECRET`, variable group ledger-terraform |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
