# Delivery: `gcp-prod`

How `gcp-prod` is changed: its root modules, what each needs and what runs them. All of it is read from the repository. No default value and no backend setting is shown.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. Review the plan before the apply.

## Root module: `envs/gcp-prod`

- State backend: `gcs`.
- Engine version `>= 1.9`, set in [`envs/gcp-prod/versions.tf:2`](../../../envs/gcp-prod/versions.tf#L2).
- Dependency lock file: none in the repository, so provider versions can differ between runs.

### Plan and apply

```sh
terraform -chdir=envs/gcp-prod init
terraform -chdir=envs/gcp-prod plan -out=<PLAN_FILE>
terraform -chdir=envs/gcp-prod apply <PLAN_FILE>
```

### Providers

| Provider | Constraint | Locked version |
| --- | --- | --- |
| `hashicorp/google` | `~> 8.0` | - |

### Input variables

| Name | Type | Needed | Sensitive | Declared in | Description |
| --- | --- | --- | --- | --- | --- |
| `image` | `string` | required | no | [`envs/gcp-prod/variables.tf:17`](../../../envs/gcp-prod/variables.tf#L17) | Container image of the orders API, with tag or digest. |
| `network_id` | `string` | required | no | [`envs/gcp-prod/variables.tf:12`](../../../envs/gcp-prod/variables.tf#L12) | VPC network the database gets its private address on. |
| `project_id` | `string` | required | no | [`envs/gcp-prod/variables.tf:1`](../../../envs/gcp-prod/variables.tf#L1) | Project the environment is deployed to. |
| `region` | `string` | optional | no | [`envs/gcp-prod/variables.tf:6`](../../../envs/gcp-prod/variables.tf#L6) | Region of the regional resources. |

## Pipelines

The pipeline files of the repository. They are not split by environment. Secrets are listed by name only.

| File | System | Name | Triggers | Environments | Secret names |
| --- | --- | --- | --- | --- | --- |
| [`azure-pipelines.yml`](../../../azure-pipelines.yml) | Azure Pipelines | - | push (main) | azure-prod | `ARM_CLIENT_SECRET`, variable group ledger-terraform |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
