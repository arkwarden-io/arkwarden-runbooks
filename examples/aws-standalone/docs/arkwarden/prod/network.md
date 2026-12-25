# Network: `prod`

The network resources the code of `prod` declares, each with what refers to it in the code.

## Networks

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.network.aws_vpc.this` | `aws_vpc` | [`modules/network/main.tf:5`](../../../modules/network/main.tf#L5) | `module.database.aws_security_group.this`, `module.database.aws_vpc_security_group_ingress_rule.postgres`, `module.network.aws_internet_gateway.this`, `module.network.aws_route_table.private`, `module.network.aws_route_table.public` and 5 more |

## Subnets

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.network.aws_subnet.private` | `aws_subnet` | [`modules/network/main.tf:30`](../../../modules/network/main.tf#L30) | `module.database.aws_db_subnet_group.this`, `module.network.aws_route_table_association.private` and `module.service.aws_ecs_service.this` |
| `module.network.aws_subnet.public` | `aws_subnet` | [`modules/network/main.tf:19`](../../../modules/network/main.tf#L19) | `module.network.aws_nat_gateway.this`, `module.network.aws_route_table_association.public` and `module.service.aws_lb.this` |

## Routes

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.network.aws_route.private_nat` | `aws_route` | [`modules/network/main.tf:73`](../../../modules/network/main.tf#L73) | - |
| `module.network.aws_route.public_internet` | `aws_route` | [`modules/network/main.tf:61`](../../../modules/network/main.tf#L61) | - |
| `module.network.aws_route_table.private` | `aws_route_table` | [`modules/network/main.tf:67`](../../../modules/network/main.tf#L67) | `module.network.aws_route.private_nat` and `module.network.aws_route_table_association.private` |
| `module.network.aws_route_table.public` | `aws_route_table` | [`modules/network/main.tf:55`](../../../modules/network/main.tf#L55) | `module.network.aws_route.public_internet` and `module.network.aws_route_table_association.public` |

## Gateways

| Address | Type | Declared in | Referred to by |
| --- | --- | --- | --- |
| `module.network.aws_internet_gateway.this` | `aws_internet_gateway` | [`modules/network/main.tf:13`](../../../modules/network/main.tf#L13) | `module.network.aws_nat_gateway.this` and `module.network.aws_route.public_internet` |
| `module.network.aws_nat_gateway.this` | `aws_nat_gateway` | [`modules/network/main.tf:46`](../../../modules/network/main.tf#L46) | `module.network.aws_route.private_nat` |

## Address ranges and live settings

The documents hold no address range. These commands only read.

```sh
aws ec2 describe-vpcs --region <REGION> --query "Vpcs[].{id:VpcId,range:CidrBlock,name:Tags[?Key=='Name']|[0].Value}" --output table
aws ec2 describe-subnets --region <REGION> --query "Subnets[].{id:SubnetId,vpc:VpcId,zone:AvailabilityZone,range:CidrBlock}" --output table
aws ec2 describe-route-tables --region <REGION> --query "RouteTables[].{id:RouteTableId,vpc:VpcId,routes:Routes[].[DestinationCidrBlock,GatewayId,NatGatewayId]}" --output json
aws ec2 describe-nat-gateways --region <REGION> --query "NatGateways[].{id:NatGatewayId,subnet:SubnetId,state:State,public:NatGatewayAddresses[0].PublicIp}" --output table
```

## Values to fill in

| Placeholder | Meaning |
| --- | --- |
| `<REGION>` | Region of the resource; the model does not carry one for it. |
