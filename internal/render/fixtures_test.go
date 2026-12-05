// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package render

import (
	"fmt"

	"github.com/arkwarden-io/arkwarden-runbooks/internal/estate"
)

func awsEstate() *estate.Estate {
	const acct = "111122223333"
	res := func(addr, typ, mod string, line int, region string, tags map[string]string) estate.Resource {
		file := "envs/prod/main.tf"
		if mod != "" {
			file = "modules/" + mod[len("module."):] + "/main.tf"
		}
		return estate.Resource{
			Address: addr, Type: typ, Provider: "aws", File: file, Line: line, Module: mod,
			Root: "envs/prod", Account: acct, Region: region, Tags: tags,
		}
	}
	owner := map[string]string{"owner": "payments-team", "env": "prod", "cost_center": "1234"}
	return &estate.Estate{
		Cloud: "aws", Repo: ".", Commit: "abc1234",
		Environments: []estate.Environment{{
			Name:  "prod",
			Roots: []string{"envs/prod"},
			Modules: []estate.Module{
				{Address: "module.network", Source: "terraform-aws-modules/vpc/aws", Version: "5.8.1", File: "envs/prod/main.tf", Line: 4, Root: "envs/prod"},
				{Address: "module.db", Source: "./modules/db", File: "envs/prod/main.tf", Line: 16, Root: "envs/prod"},
				{Address: "module.app", Source: "git::https://example.com/org/app.git?ref=v2.3.0", File: "envs/prod/main.tf", Line: 24, Root: "envs/prod"},
			},
			Resources: []estate.Resource{
				res("module.network.aws_vpc.this", "aws_vpc", "module.network", 12, "eu-west-1", nil),
				res("module.network.aws_subnet.private[0]", "aws_subnet", "module.network", 30, "eu-west-1", nil),
				res("module.network.aws_security_group.db", "aws_security_group", "module.network", 48, "eu-west-1", nil),
				res("module.db.aws_db_instance.main", "aws_db_instance", "module.db", 5, "eu-west-1", owner),
				res("module.db.aws_db_subnet_group.main", "aws_db_subnet_group", "module.db", 40, "eu-west-1", nil),
				res("module.app.aws_ecs_service.api", "aws_ecs_service", "module.app", 22, "eu-west-1", owner),
				res("module.app.aws_ecs_cluster.main", "aws_ecs_cluster", "module.app", 9, "eu-west-1", nil),
				res("aws_s3_bucket.assets", "aws_s3_bucket", "", 18, "eu-west-1", map[string]string{"Owner": "web|team", "note": "x"}),
				res("aws_s3_bucket_versioning.assets", "aws_s3_bucket_versioning", "", 27, "eu-west-1", nil),
				res("aws_kms_key.data", "aws_kms_key", "", 40, "eu-west-1", owner),
				res("aws_iam_role.deploy", "aws_iam_role", "", 52, "", nil),
				res("aws_route53_zone.main", "aws_route53_zone", "", 61, "", nil),
				res("aws_cloudwatch_log_group.api", "aws_cloudwatch_log_group", "", 70, "eu-west-1", nil),
				res("aws_sqs_queue.jobs", "aws_sqs_queue", "", 80, "eu-west-1", nil),
				res("aws_example_thing.odd", "aws_example_thing", "", 90, "eu-west-1", nil),
			},
			Edges: []estate.Edge{
				{From: "module.app", To: "module.db"},
				{From: "module.app", To: "module.network"},
				{From: "module.db", To: "module.network"},
				{From: "aws_s3_bucket_versioning.assets", To: "aws_s3_bucket.assets"},
				{From: "aws_kms_key.data", To: "aws_iam_role.deploy"},
				{From: "aws_sqs_queue.jobs", To: "aws_kms_key.data"},
				{From: "module.app", To: "aws_sqs_queue.jobs"},
				{From: "module.app.aws_ecs_service.api", To: "module.network.aws_subnet.private[0]"},
				{From: "aws_cloudwatch_log_group.api", To: "aws_kms_key.data"},
			},
			Omitted: []estate.Omission{
				{Type: "aws_lambda_function", ID: "report-builder", Reason: "managed by a SAM stack", Account: acct},
				{Type: "aws_instance", ID: "i-0abc", Reason: "no Terraform provider support for the launch template | skipped", Account: acct},
				{Type: "aws_instance", ID: "i-0abd", Reason: "created by an autoscaling group", Account: "999988887777"},
			},
		}},
	}
}

func azureEstate() *estate.Estate {
	const sub = "00000000-1111-2222-3333-444444444444"
	r := func(addr, typ string, line int, region string, tags map[string]string) estate.Resource {
		return estate.Resource{
			Address: addr, Type: typ, Provider: "azurerm", File: "terraform/main.tf", Line: line,
			Root: "terraform", Account: sub, Region: region, Tags: tags,
		}
	}
	return &estate.Estate{
		Cloud: "azure", Repo: ".",
		Environments: []estate.Environment{{
			Name:  "shared",
			Roots: []string{"terraform"},
			Resources: []estate.Resource{
				r("azurerm_resource_group.main", "azurerm_resource_group", 3, "uksouth", map[string]string{"owner": "platform"}),
				r("azurerm_virtual_network.hub", "azurerm_virtual_network", 12, "uksouth", nil),
				r("azurerm_subnet.apps", "azurerm_subnet", 24, "uksouth", nil),
				r("azurerm_linux_web_app.portal", "azurerm_linux_web_app", 40, "uksouth", map[string]string{"owner": "web"}),
				r("azurerm_service_plan.portal", "azurerm_service_plan", 33, "uksouth", nil),
				r("azurerm_mssql_server.core", "azurerm_mssql_server", 55, "uksouth", nil),
				r("azurerm_mssql_database.core", "azurerm_mssql_database", 63, "uksouth", nil),
				r("azurerm_key_vault.main", "azurerm_key_vault", 72, "uksouth", nil),
				r("azurerm_storage_account.logs", "azurerm_storage_account", 80, "ukwest", nil),
			},
			Edges: []estate.Edge{
				{From: "azurerm_subnet.apps", To: "azurerm_virtual_network.hub"},
				{From: "azurerm_linux_web_app.portal", To: "azurerm_service_plan.portal"},
				{From: "azurerm_linux_web_app.portal", To: "azurerm_key_vault.main"},
				{From: "azurerm_mssql_database.core", To: "azurerm_mssql_server.core"},
			},
		}},
	}
}

func emptyEstate() *estate.Estate {
	return &estate.Estate{
		Cloud: "google", Repo: ".",
		Environments: []estate.Environment{{Name: "staging", Roots: []string{"envs/staging"}}},
	}
}

// manyGroupsEstate has more module calls than the diagram has boxes.
func manyGroupsEstate(n int) *estate.Estate {
	env := estate.Environment{Name: "wide", Roots: []string{"."}}
	for i := 0; i < n; i++ {
		addr := fmt.Sprintf("module.m%02d", i)
		env.Modules = append(env.Modules, estate.Module{Address: addr, Source: "./m", File: "main.tf", Line: 3 + 5*i, Root: "."})
		for j := 0; j <= i%3; j++ {
			env.Resources = append(env.Resources, estate.Resource{
				Address: fmt.Sprintf("%s.aws_sqs_queue.q%d", addr, j), Type: "aws_sqs_queue",
				File: "m/main.tf", Line: 1 + j, Module: addr, Root: ".",
			})
		}
		if i > 0 {
			env.Edges = append(env.Edges, estate.Edge{From: addr, To: "module.m00"})
		}
	}
	return &estate.Estate{Cloud: "aws", Environments: []estate.Environment{env}}
}
