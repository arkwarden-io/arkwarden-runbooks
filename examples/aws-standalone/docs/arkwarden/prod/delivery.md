# Delivery: `prod`

How `prod` is changed: its root modules, what each needs and what runs them. All of it is read from the repository. No default value and no backend setting is shown.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. Review the plan before the apply.

## Root module: `envs/prod`

- State backend: `s3`.
- Engine version `>= 1.9`, set in [`envs/prod/versions.tf:2`](../../../envs/prod/versions.tf#L2).
- Dependency lock file: [`envs/prod/.terraform.lock.hcl`](../../../envs/prod/.terraform.lock.hcl).

### Plan and apply

```sh
terraform -chdir=envs/prod init
terraform -chdir=envs/prod plan -out=<PLAN_FILE>
terraform -chdir=envs/prod apply <PLAN_FILE>
```

### Providers

| Provider | Constraint | Locked version |
| --- | --- | --- |
| `hashicorp/aws` | `~> 6.0` | `6.12.0` |

### Input variables

| Name | Type | Needed | Sensitive | Declared in | Description |
| --- | --- | --- | --- | --- | --- |
| `image` | `string` | optional | no | [`envs/prod/variables.tf:13`](../../../envs/prod/variables.tf#L13) | Container image the service runs. |
| `region` | `string` | optional | no | [`envs/prod/variables.tf:1`](../../../envs/prod/variables.tf#L1) | Region the environment runs in. |
| `zone_name` | `string` | optional | no | [`envs/prod/variables.tf:7`](../../../envs/prod/variables.tf#L7) | Public Route 53 zone of the environment's domain. |

## Pipelines

The pipeline files of the repository. They are not split by environment. Secrets are listed by name only.

| File | System | Name | Triggers | Environments | Secret names |
| --- | --- | --- | --- | --- | --- |
| [`.github/workflows/terraform.yml`](../../../.github/workflows/terraform.yml) | GitHub Actions | Terraform | pull_request (paths: envs/\*\*, modules/\*\*), push (branches: main) | production | `AWS_DEPLOY_ROLE_ARN` |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
