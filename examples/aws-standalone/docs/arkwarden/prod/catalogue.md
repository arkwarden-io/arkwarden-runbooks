# Resource catalogue: `prod`

47 resources in code, in 7 service areas. The file column links to the line that declares each resource.

- [Containers](#containers): 3
- [Databases](#databases): 3
- [Storage](#storage): 6
- [Networking](#networking): 24
- [Security and identity](#security-and-identity): 8
- [Monitoring](#monitoring): 1
- [Other](#other): 2

## Containers

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.service.aws_ecs_cluster.this` | `aws_ecs_cluster` | [`modules/service/main.tf:3`](../../../modules/service/main.tf#L3) | `module.service` | - | - | - |
| `module.service.aws_ecs_service.this` | `aws_ecs_service` | [`modules/service/main.tf:179`](../../../modules/service/main.tf#L179) | `module.service` | - | - | - |
| `module.service.aws_ecs_task_definition.this` | `aws_ecs_task_definition` | [`modules/service/main.tf:151`](../../../modules/service/main.tf#L151) | `module.service` | - | - | - |

## Databases

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.database.aws_db_instance.this` | `aws_db_instance` | [`modules/database/main.tf:53`](../../../modules/database/main.tf#L53) | `module.database` | - | - | - |
| `module.database.aws_db_parameter_group.this` | `aws_db_parameter_group` | [`modules/database/main.tf:8`](../../../modules/database/main.tf#L8) | `module.database` | - | - | - |
| `module.database.aws_db_subnet_group.this` | `aws_db_subnet_group` | [`modules/database/main.tf:1`](../../../modules/database/main.tf#L1) | `module.database` | - | - | - |

## Storage

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.storage.aws_s3_bucket.this` | `aws_s3_bucket` | [`modules/storage/main.tf:1`](../../../modules/storage/main.tf#L1) | `module.storage` | - | - | - |
| `module.storage.aws_s3_bucket_lifecycle_configuration.this` | `aws_s3_bucket_lifecycle_configuration` | [`modules/storage/main.tf:45`](../../../modules/storage/main.tf#L45) | `module.storage` | - | - | - |
| `module.storage.aws_s3_bucket_ownership_controls.this` | `aws_s3_bucket_ownership_controls` | [`modules/storage/main.tf:16`](../../../modules/storage/main.tf#L16) | `module.storage` | - | - | - |
| `module.storage.aws_s3_bucket_public_access_block.this` | `aws_s3_bucket_public_access_block` | [`modules/storage/main.tf:7`](../../../modules/storage/main.tf#L7) | `module.storage` | - | - | - |
| `module.storage.aws_s3_bucket_server_side_encryption_configuration.this` | `aws_s3_bucket_server_side_encryption_configuration` | [`modules/storage/main.tf:32`](../../../modules/storage/main.tf#L32) | `module.storage` | - | - | - |
| `module.storage.aws_s3_bucket_versioning.this` | `aws_s3_bucket_versioning` | [`modules/storage/main.tf:24`](../../../modules/storage/main.tf#L24) | `module.storage` | - | - | - |

## Networking

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.certificate.aws_route53_record.validation` | `aws_route53_record` | [`modules/certificate/main.tf:17`](../../../modules/certificate/main.tf#L17) | `module.certificate` | - | - | - |
| `module.database.aws_security_group.this` | `aws_security_group` | [`modules/database/main.tf:30`](../../../modules/database/main.tf#L30) | `module.database` | - | - | - |
| `module.database.aws_vpc_security_group_ingress_rule.postgres` | `aws_vpc_security_group_ingress_rule` | [`modules/database/main.tf:42`](../../../modules/database/main.tf#L42) | `module.database` | - | - | - |
| `module.network.aws_eip.nat` | `aws_eip` | [`modules/network/main.tf:40`](../../../modules/network/main.tf#L40) | `module.network` | - | - | - |
| `module.network.aws_internet_gateway.this` | `aws_internet_gateway` | [`modules/network/main.tf:13`](../../../modules/network/main.tf#L13) | `module.network` | - | - | - |
| `module.network.aws_nat_gateway.this` | `aws_nat_gateway` | [`modules/network/main.tf:46`](../../../modules/network/main.tf#L46) | `module.network` | - | - | - |
| `module.network.aws_route.private_nat` | `aws_route` | [`modules/network/main.tf:73`](../../../modules/network/main.tf#L73) | `module.network` | - | - | - |
| `module.network.aws_route.public_internet` | `aws_route` | [`modules/network/main.tf:61`](../../../modules/network/main.tf#L61) | `module.network` | - | - | - |
| `module.network.aws_route_table.private` | `aws_route_table` | [`modules/network/main.tf:67`](../../../modules/network/main.tf#L67) | `module.network` | - | - | - |
| `module.network.aws_route_table.public` | `aws_route_table` | [`modules/network/main.tf:55`](../../../modules/network/main.tf#L55) | `module.network` | - | - | - |
| `module.network.aws_route_table_association.private` | `aws_route_table_association` | [`modules/network/main.tf:86`](../../../modules/network/main.tf#L86) | `module.network` | - | - | - |
| `module.network.aws_route_table_association.public` | `aws_route_table_association` | [`modules/network/main.tf:79`](../../../modules/network/main.tf#L79) | `module.network` | - | - | - |
| `module.network.aws_subnet.private` | `aws_subnet` | [`modules/network/main.tf:30`](../../../modules/network/main.tf#L30) | `module.network` | - | - | - |
| `module.network.aws_subnet.public` | `aws_subnet` | [`modules/network/main.tf:19`](../../../modules/network/main.tf#L19) | `module.network` | - | - | - |
| `module.network.aws_vpc.this` | `aws_vpc` | [`modules/network/main.tf:5`](../../../modules/network/main.tf#L5) | `module.network` | - | - | - |
| `module.service.aws_lb.this` | `aws_lb` | [`modules/service/main.tf:113`](../../../modules/service/main.tf#L113) | `module.service` | - | - | - |
| `module.service.aws_lb_listener.https` | `aws_lb_listener` | [`modules/service/main.tf:138`](../../../modules/service/main.tf#L138) | `module.service` | - | - | - |
| `module.service.aws_lb_target_group.this` | `aws_lb_target_group` | [`modules/service/main.tf:123`](../../../modules/service/main.tf#L123) | `module.service` | - | - | - |
| `module.service.aws_security_group.alb` | `aws_security_group` | [`modules/service/main.tf:77`](../../../modules/service/main.tf#L77) | `module.service` | - | - | - |
| `module.service.aws_security_group.service` | `aws_security_group` | [`modules/service/main.tf:59`](../../../modules/service/main.tf#L59) | `module.service` | - | - | - |
| `module.service.aws_vpc_security_group_egress_rule.alb_to_service` | `aws_vpc_security_group_egress_rule` | [`modules/service/main.tf:97`](../../../modules/service/main.tf#L97) | `module.service` | - | - | - |
| `module.service.aws_vpc_security_group_egress_rule.service_all` | `aws_vpc_security_group_egress_rule` | [`modules/service/main.tf:71`](../../../modules/service/main.tf#L71) | `module.service` | - | - | - |
| `module.service.aws_vpc_security_group_ingress_rule.alb_https` | `aws_vpc_security_group_ingress_rule` | [`modules/service/main.tf:89`](../../../modules/service/main.tf#L89) | `module.service` | - | - | - |
| `module.service.aws_vpc_security_group_ingress_rule.service_from_alb` | `aws_vpc_security_group_ingress_rule` | [`modules/service/main.tf:105`](../../../modules/service/main.tf#L105) | `module.service` | - | - | - |

## Security and identity

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.api_key.aws_secretsmanager_secret.this` | `aws_secretsmanager_secret` | [`modules/secret/main.tf:3`](../../../modules/secret/main.tf#L3) | `module.api_key` | - | - | - |
| `module.certificate.aws_acm_certificate.this` | `aws_acm_certificate` | [`modules/certificate/main.tf:6`](../../../modules/certificate/main.tf#L6) | `module.certificate` | - | - | - |
| `module.certificate.aws_acm_certificate_validation.this` | `aws_acm_certificate_validation` | [`modules/certificate/main.tf:34`](../../../modules/certificate/main.tf#L34) | `module.certificate` | - | - | - |
| `module.kms.aws_kms_alias.this` | `aws_kms_alias` | [`modules/kms/main.tf:10`](../../../modules/kms/main.tf#L10) | `module.kms` | - | - | - |
| `module.kms.aws_kms_key.this` | `aws_kms_key` | [`modules/kms/main.tf:1`](../../../modules/kms/main.tf#L1) | `module.kms` | - | - | - |
| `module.service.aws_iam_role.execution` | `aws_iam_role` | [`modules/service/main.tf:32`](../../../modules/service/main.tf#L32) | `module.service` | - | - | - |
| `module.service.aws_iam_role_policy.read_secrets` | `aws_iam_role_policy` | [`modules/service/main.tf:51`](../../../modules/service/main.tf#L51) | `module.service` | - | - | - |
| `module.service.aws_iam_role_policy_attachment.execution` | `aws_iam_role_policy_attachment` | [`modules/service/main.tf:39`](../../../modules/service/main.tf#L39) | `module.service` | - | - | - |

## Monitoring

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.service.aws_cloudwatch_log_group.this` | `aws_cloudwatch_log_group` | [`modules/service/main.tf:14`](../../../modules/service/main.tf#L14) | `module.service` | - | - | - |

## Other

| Address | Type | Declared in | Module | Account | Region | Owner |
| --- | --- | --- | --- | --- | --- | --- |
| `module.service.aws_appautoscaling_policy.cpu` | `aws_appautoscaling_policy` | [`modules/service/main.tf:220`](../../../modules/service/main.tf#L220) | `module.service` | - | - | - |
| `module.service.aws_appautoscaling_target.this` | `aws_appautoscaling_target` | [`modules/service/main.tf:212`](../../../modules/service/main.tf#L212) | `module.service` | - | - | - |

## Not brought into code

Nothing is recorded as left out of code.
