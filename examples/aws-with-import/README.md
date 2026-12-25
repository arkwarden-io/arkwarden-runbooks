# aws-with-import

The same kind of AWS estate, with the two files ArkWarden Import exports next to
the Terraform: `inventory.json` (`arkwarden-import/inventory/v1`) and
`graph.json` (`arkwarden-import/graph/v1`). The graph gives each resource its
account, region and environment, so the commands name them and no `<REGION>`
is left. The inventory adds the owner tags it keeps and the resources Import
found and left out of code (a CloudFormation queue, a Lambda function, a
bastion, a legacy bucket). It also marks one role as the `platform` team's and
one as having no owner decided, and `prod` renames its log group's address with
a `moved` block, so the catalogue shows all three.

`envs/staging` and `envs/prod` are the roots. Import names their environments
`staging` and `production`, so the documents are under those names. `prod` also
has a read replica and a replicated assets bucket in a second region, which is
what makes `region-failover` appear.

`arkwarden-runbooks.yaml` is the facts file: what the team knows and no scan
can find. It answers most questions for `production` and none for `staging`, so
the two `index.md` pages show both. The other examples have no facts file.

The two JSON files are examples: they carry made-up account numbers, IDs and run
ids, not the output of a real run.

`docs/arkwarden` was generated with, from this directory:

```sh
arkwarden-runbooks generate --inventory inventory.json --graph graph.json --runbooks --controls --prose none
```

Then check it with `arkwarden-runbooks verify --inventory inventory.json --graph graph.json`.
The end-to-end test in `cmd/arkwarden-runbooks/examples_test.go` regenerates it
and fails when the committed copy differs; `make golden` rewrites it.
