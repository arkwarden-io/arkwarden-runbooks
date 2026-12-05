# aws-standalone

A small AWS service written the way a team would write it: two environment roots
(`envs/dev`, `envs/prod`) that call local modules for the network, an RDS
PostgreSQL database (instance, subnet group, parameter group, security group),
an S3 bucket, a KMS key, a Secrets Manager secret, an ACM certificate and an ECS
service behind a load balancer. It is Terraform only: no `inventory.json` and no
`graph.json`, so the documents carry no account and no region, and the commands
keep `<REGION>` for you to fill in.

`docs/arkwarden` was generated with, from this directory:

```sh
arkwarden-runbooks generate --runbooks --controls --prose none
```

Then check it with `arkwarden-runbooks verify`. The end-to-end test in
`cmd/arkwarden-runbooks/examples_test.go` regenerates it and fails when the
committed copy differs; `make golden` rewrites it.
