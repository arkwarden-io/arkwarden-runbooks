# Delivery: `production`

How `production` is changed: its root modules, what each needs and what runs them. All of it is read from the repository. No default value and no backend setting is shown.

Run the commands from the repository root. They use `terraform`; use `tofu` if you run OpenTofu. Review the plan before the apply.

## Root module: `envs/prod`

- State backend: `s3`.
- Engine version `>= 1.9`, set in [`envs/prod/versions.tf:2`](../../../envs/prod/versions.tf#L2).
- Dependency lock file: none in the repository, so provider versions can differ between runs.

### Plan and apply

```sh
terraform -chdir=envs/prod init
terraform -chdir=envs/prod plan -out=<PLAN_FILE>
terraform -chdir=envs/prod apply <PLAN_FILE>
```

### Providers

| Provider | Constraint | Locked version |
| --- | --- | --- |
| `hashicorp/aws` | `~> 6.0` | - |

### Input variables

| Name | Type | Needed | Sensitive | Declared in | Description |
| --- | --- | --- | --- | --- | --- |
| `dr_kms_key_arn` | `string` | required | no | [`envs/prod/variables.tf:38`](../../../envs/prod/variables.tf#L38) | KMS key in the disaster-recovery region that encrypts the replica. |
| `dr_region` | `string` | optional | no | [`envs/prod/variables.tf:32`](../../../envs/prod/variables.tf#L32) | Region of the disaster-recovery copies. |
| `image` | `string` | required | no | [`envs/prod/variables.tf:27`](../../../envs/prod/variables.tf#L27) | Container image the service runs. |
| `private_subnet_ids` | `list(string)` | required | no | [`envs/prod/variables.tf:12`](../../../envs/prod/variables.tf#L12) | Private subnets of that VPC. |
| `region` | `string` | optional | no | [`envs/prod/variables.tf:1`](../../../envs/prod/variables.tf#L1) | Region the environment runs in. |
| `service_security_group_ids` | `list(string)` | required | no | [`envs/prod/variables.tf:22`](../../../envs/prod/variables.tf#L22) | Security groups of the service's tasks. |
| `vpc_cidr_block` | `string` | required | no | [`envs/prod/variables.tf:17`](../../../envs/prod/variables.tf#L17) | CIDR block of that VPC. |
| `vpc_id` | `string` | required | no | [`envs/prod/variables.tf:7`](../../../envs/prod/variables.tf#L7) | VPC of the environment, managed by the platform team. |

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<PLAN_FILE>` | File for the saved plan. It can hold secrets: keep it out of the repository and delete it afterwards. |
