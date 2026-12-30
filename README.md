<picture>
  <source media="(prefers-color-scheme: dark)" srcset="https://raw.githubusercontent.com/arkwarden-io/.github/main/brand/logo-white.svg">
  <img alt="ArkWarden" src="https://raw.githubusercontent.com/arkwarden-io/.github/main/brand/logo-black.svg" width="240">
</picture>

# ArkWarden Runbooks

ArkWarden Runbooks reads a Terraform or OpenTofu repository and writes the documents an on-call engineer needs into that repository, as Markdown:

- a **start page** per environment: what it is for, who owns it, who to call, and what nobody has written down yet;
- an **architecture overview** per environment, with a Mermaid diagram;
- a **resource catalogue** of every resource and module, with the file and line it is declared on;
- **runbooks** for the operations that go wrong at 3 a.m.: restore a database, another data store or objects in storage, rotate a secret or a key, renew a certificate, scale a service, fail over a region, recover Terraform state, diagnose and restart a failing service, change a DNS record, and decommission a resource;
- a **control mapping** from those runbooks to NIS2, DORA, the Cyber Resilience Act and ISO/IEC 27001;
- **handbook pages** per environment: how it is delivered (root modules, providers, variables, pipelines), its access register, monitoring, network and a maintenance calendar. A page is written only when the environment has something it is about.

Every command, Terraform address and file a document names is checked against the code before anything is written. Without a model, the output is deterministic, so the documents change in a pull request only when the estate does; `--prose key` and `--prose managed` add model-written text that can differ from run to run (see [usage](docs/usage.md#determinism-and-model-written-prose)). AWS, Azure and Google Cloud are covered.

```
docs/arkwarden/
├── manifest.json
├── production/
│   ├── index.md
│   ├── architecture.md
│   ├── catalogue.md
│   ├── delivery.md
│   ├── access.md
│   ├── monitoring.md
│   ├── network.md
│   ├── maintenance.md
│   ├── controls.md
│   └── runbooks/
│       ├── db-restore.md
│       └── storage-restore.md
└── development/
    └── …
```

See [examples/](examples/) for sample repositories and the documents generated from them.

## Use it on its own

ArkWarden Runbooks needs no account and no other ArkWarden product. Point it at any Terraform repository:

```sh
arkwarden-runbooks generate --repo . --runbooks --controls
arkwarden-runbooks verify   --repo .
```

Terraform is read for addresses, types, files, lines, module calls, references and `moved` blocks. The resource attribute printed is a resource's name in the cloud, and a name that looks like a secret is left out. Each module call's source and version are printed too, with credentials removed from the source. To work out a name it also reads locals, module arguments and the variable defaults of a called local module, so a name can come from any of them. For the handbook pages it is also read for the names, types and descriptions of the root modules' input variables, the engine and provider version constraints, the dependency lock file and the type of the state backend (the type is also what the state-recovery runbook follows). It never reads root module variable values, backend settings or the contents of `.tfvars` files. Pipeline files (GitHub Actions, GitLab CI, Azure Pipelines) are read for names, triggers, environments and the names of secrets, never a value. No secret ends up in the output. Nothing calls a cloud. By default the runbooks are written from templates with no model call (`--prose none`); `--prose key` adds model-written text to the steps using your own `ANTHROPIC_API_KEY`, after showing the estimated cost.

## Facts only your team knows

No scan finds owners, contacts, recovery targets, vendors or test dates. Write them in `arkwarden-runbooks.yaml` at the root of the repository:

```sh
arkwarden-runbooks init      # writes a first file with the answers empty; never overwrites one
```

The documents print each fact where it is needed, and say "Not recorded" where one is missing. Each runbook also lists the permissions its commands need, what running it does to the service and what each command should show. The file is optional. Its values are copied into the documents, so a value that looks like a credential is refused. See [the facts file](docs/usage.md#the-facts-file).

## Use it with ArkWarden

ArkWarden Runbooks is free on its own and open source, with no account. Using it with ArkWarden Cloud needs a paid plan, **Team or above**:

- `--prose managed` writes the step text through ArkWarden's managed model and bills it to your plan by use, so you need no model key of your own. On a lower plan the call is refused with a message that says so.

ArkWarden Cloud and the managed proxy check the plan; this code does not. Every other part of the tool works with no plan, including the files the other products export:

- `--inventory` and `--graph` read the `inventory/v1` and `graph/v1` files that [ArkWarden Import](https://github.com/arkwarden-io/arkwarden-import) exports, so the documents show the regions, accounts and dependencies that the Terraform alone does not. Nothing about them calls ArkWarden Cloud.

## GitHub Action

The repository root is a composite Action that installs a signed, pinned release, runs `generate` and `verify`, and can open a pull request with the documents:

```yaml
name: runbooks
on:
  push:
    branches: [main]
  workflow_dispatch:

permissions:
  contents: write       # push the pull request branch
  pull-requests: write  # open the pull request

jobs:
  runbooks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@<sha>
      - uses: arkwarden-io/arkwarden-runbooks@<sha>
        with:
          version: v0.1.5 # x-release-please-version
          runbooks: "true"
          controls: "true"
          pull-request: "true"
```

Pin both actions to a commit SHA. Run it on a push to the default branch or by hand, never on `pull_request` or on a fork's content: the job holds a token that can push and open pull requests, and Terraform from a fork should not run with it. With the default `prose: none` the run makes no model call and the documents change only when the estate does.

The Action refuses to run, before it does anything else, on an event that can carry a fork's code. It runs on `push`, `workflow_dispatch`, `schedule`, `release`, `merge_group` and `repository_dispatch`; on a pull request event (`pull_request`, `pull_request_target`, `pull_request_review`, `pull_request_review_comment`) only when the pull request comes from the same repository; on `workflow_run` only when the workflow that triggered it ran in the same repository; and on `issue_comment` only for a comment on an issue, not on a pull request. Any other event is refused, with a message that names it. A reusable workflow (`workflow_call`) is judged by its caller's event.

## Documentation

- [ArkWarden Runbooks on arkwarden.io](https://arkwarden.io/docs/runbooks?utm_source=github-readme&utm_campaign=runbooks): the guide, and the [product page](https://arkwarden.io/products/runbooks?utm_source=github-readme&utm_campaign=runbooks).
- [docs/usage.md](docs/usage.md): installing, every command and flag, the Action's inputs and outputs, and verifying a release.
- [docs/architecture.md](docs/architecture.md): how it works, package by package.
- [examples/](examples/): sample repositories and their generated documents.

## Status

Early: the command line and the documents it writes may still change before 1.0. Releases are on the [releases page](https://github.com/arkwarden-io/arkwarden-runbooks/releases).

## Contributing

See the organisation's [contributing guide](https://github.com/arkwarden-io/.github/blob/main/CONTRIBUTING.md). Contributions need a signed [CLA](CLA.md). Report vulnerabilities privately, as [SECURITY.md](SECURITY.md) says.

## Licence

GNU Affero General Public License v3.0 only. See [LICENSE](LICENSE).

## Trade marks

ArkWarden™ is a trade mark of ArkWarden Ltd. Terraform is a trademark of HashiCorp, Inc. OpenTofu is a trademark of The Linux Foundation. AWS is a trademark of Amazon.com, Inc. or its affiliates. Azure is a trademark of Microsoft Corporation. Google Cloud is a trademark of Google LLC. GitHub is a trademark of GitHub, Inc. Other names are trademarks of their owners. ArkWarden is not affiliated with, endorsed by or sponsored by any of them; their names are used only to say what the software works with.
