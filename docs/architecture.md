# Architecture

ArkWarden Runbooks writes the documents a team needs to run an estate, from the
Terraform in its repository and, when present, the `inventory/v1` and
`graph/v1` files ArkWarden Import exports:

| Document | File | Written by | Needs a model |
| --- | --- | --- | --- |
| Start page | `<out>/<env>/index.md` | `internal/render` | no |
| Architecture overview | `<out>/<env>/architecture.md` | `internal/render` | no |
| Resource catalogue | `<out>/<env>/catalogue.md` | `internal/render` | no |
| Handbook pages: delivery, access, monitoring, network, maintenance | `<out>/<env>/<page>.md`, only when it has something to say | `internal/render` | no |
| Runbooks | `<out>/<env>/runbooks/<id>.md` | `internal/runbook` | optional (prose) |
| Control mapping | `<out>/<env>/controls.md` | `internal/controls` | no |
| Manifest | `<out>/manifest.json`: tool version and the SHA-256 of every file | `cmd/arkwarden-runbooks` | no |

`<out>` is `docs/arkwarden` by default. Every document is written with no account. Using ArkWarden Cloud (managed
prose) needs the Team plan or above, which ArkWarden Cloud and the managed
proxy check, not this code.

## Rules

- **No secrets; names are the one resource attribute.** Terraform is read for
  addresses, types, files, lines, module calls, references, `moved` blocks and
  each resource's naming argument. Module sources (without credentials) and
  versions are printed too. A name may be worked out from locals, module
  arguments or the variable defaults of a called local module. Everything else the model (`internal/estate`)
  carries is what `graph/v1` and `inventory/v1` already carry, plus the team's
  own facts. A name that looks
  like a secret, an address or a command is left out.
  The handbook pages also read variable names, types and descriptions (never a
  default), version constraints, lock files, the backend type (never its
  settings) and pipeline files (names only).
- **A name is printed only when it is certain.** The inventory's name, else a
  literal in the type's naming argument, resolved through locals and a called
  module's variables. A root module's variables are never resolved (a tfvars
  file, `-var` or `TF_VAR_` can set them), nor is a sensitive variable; the
  catalogue says what sets the name instead.
- **Renames are not guessed.** `moved` blocks give a resource its earlier
  addresses, chains and module moves included. `verify` accepts one only in the
  catalogue's "Renamed or moved" section, never elsewhere and never in a
  command. When the code and the inventory give different names, the catalogue
  says it cannot tell which is older. Replacement is warned of only for types
  where the provider is certain to replace.
- **Other teams' resources are never targets.** An inventory owner of `team` or
  `unclear` puts a resource in "Managed by other teams" or "No owner decided".
  `estate.Environment.Targets` is what a procedure may act on. Without a graph,
  a resource in code is matched to such an entry by its type and name.
- **Deterministic.** With `--prose none` the same inputs give byte-identical
  output: sorted everything, no timestamps and no commit ids in the documents or
  the manifest. `manifest.json` changes only when a document does (or when the
  tool is upgraded), so a run on an unchanged estate leaves the repository
  untouched. Model-written prose (`--prose key|managed`) is the exception: the
  model's wording is not cached and differs from run to run.
- **Written for this estate.** No generic advice: a procedure appears only when a
  resource it applies to is present, and names that resource.
- **Checked against the code.** `internal/verify` fails the run if a document
  names a Terraform address or file that does not exist at that commit, or a
  command the runbook package cannot emit, or a command whose root module
  directory, region or account is not the environment's. Give `verify` the
  same `--inventory` and `--graph` as `generate`.
- **Confined to `--out`.** `manifest.json` lives in the customer's repository, so a
  pull request can edit it. Every read, write and removal under `--out` goes
  through an `os.Root`; manifest paths must be clean, relative, forward-slash
  paths; a stale file is removed only while its SHA-256 still matches the
  manifest.
- **Works without us.** Output is Markdown in the customer's repository.

## Commands

```
arkwarden-runbooks init     [--repo .] [--inventory FILE] [--graph FILE] [--exclude GLOB]...
arkwarden-runbooks generate [--repo .] [--inventory FILE] [--graph FILE] [--exclude GLOB]... [--out docs/arkwarden]
                            [--runbooks] [--controls] [--prose managed|key|none] [--yes]
                            [--max-calls N] [--max-tokens N]
arkwarden-runbooks estimate [same flags, no --yes]   # tokens and cost of the prose, no calls
arkwarden-runbooks verify   [--repo .] [--out docs/arkwarden] [--inventory FILE] [--graph FILE] [--exclude GLOB]...
arkwarden-runbooks version
```

Without `--runbooks` only the start page, overview and catalogue are written. `--prose none` (the
default) writes runbooks from their templates alone, with no model call.

## Packages and the contracts between them

- `internal/estate`: the model. Changing it changes every package: do it in its
  own pull request.
- `internal/input`: `Load(Options) (*estate.Estate, error)`, with
  `Options{Repo, Inventory, Graph string}`. Reads `*.tf` with
  `github.com/hashicorp/hcl/v2` (syntax only, no evaluation), and validates the
  JSON files against the schemas vendored under `internal/input/schemas/`
  (copied from `arkwarden-io/arkwarden-import/schemas/`). A field the copy does
  not know is ignored, so a newer Import's files still load; the "Import
  contract" workflow reads the documents of Import's `main` every week.
  Environments come from
  `graph/v1` node `environment`, else from root directories
  (`envs/<name>`, `environments/<name>`, `vars/<name>`), else `default`.
- `input.ReadHandbook(Options, roots) (*input.Handbook, error)` reads what the
  handbook pages need beside the estate: per root its engine, providers, backend
  type, variables and which addresses refer to which (through locals, data
  sources, module variables and outputs), and the repository's pipelines.
  Pipeline files are untrusted: size limited, decoded to a node tree and walked
  with a node budget, so aliases cannot expand without end.
- `render.Handbook(env, handbook, HandbookOptions) map[string][]byte` returns the
  pages that have something to say. Their commands are
  `runbook.HandbookTemplates`, part of `CommandTemplates`, so `verify` checks
  them like any other.
- `internal/facts`: `Load(repo) (*File, error)` and `Parse` for
  `arkwarden-runbooks.yaml`: a closed schema, errors by line, values that look
  like credentials refused. It imports no other internal package. `cmd` puts
  each environment's part in `estate.Environment.Facts` (nil without a file);
  `Review.Due(today)` is called by `verify` alone. `verify.Facts(estate, file)`
  checks the environments, addresses and procedure ids the file names.
- `internal/render`: `Index(w, env, IndexInput)` writes the start page; it is
  rendered last and links whatever else the run writes for the environment.
- `internal/render`: `Overview(w io.Writer, e *estate.Estate, env estate.Environment) error`
  and `Catalogue(...)` with the same signature. Golden tests under `testdata/`.
- `internal/runbook`: `Plan(env estate.Environment) []Runbook` and
  `Render(w io.Writer, rb Runbook, prose Prose) error` (and `RenderContext`, which takes the context the model calls use), where
  `type Prose interface { Expand(ctx context.Context, rb Runbook) (map[int]string, error) }`
  returns extra text per step index; a nil `Prose` means templates only.
  `Runbook{ID, Title string; Resources []string; Steps []Step}`,
  `Environment.Backends` (the type of each root's state backend),
  `Step{Text, Address, Command string}`.
  `Runbook.Facts` carries the team's facts into "Before you start". Every
  template in `CommandTemplates` has an entry in `permissions` and in
  `expected`, and every procedure one in `impacts`; a test holds that.
- `internal/verify`: `Check(repo string, env estate.Environment, files map[string][]byte) []Problem`.
- `internal/controls`: `RenderCoverage(w io.Writer, env estate.Environment, coverage map[string][]string) error`,
  where `coverage` is each procedure id's `Runbook.Resources` from `runbook.Plan`:
  the runbook package alone decides what is covered, and `runbook.CoveredTypes`
  and `runbook.UncoveredIn` give the types that have recipes and the stateful
  resources that have none, which controls.md states. Frameworks `NIS2`, `DORA`, `CRA`,
  `ISO27001`. Control ids are the article or annex reference, never invented.
- `internal/llm`: implements `runbook.Prose` for the managed proxy and for a
  customer key, plus `Estimate(runbooks, model) Cost` with no network call. Both
  backends send the same Anthropic Messages request (`POST /v1/messages`) and
  differ only in the credential header and the model: `key` sends its model
  and `x-api-key`; `managed` sends `Authorization: Bearer` with the Cloud's
  `tmpx_` token and no model, so the proxy chooses. The proxy's 401 maps to
  `ErrManagedToken` and its 402 and 403 to `ErrManagedPlan`; no token or
  response body appears in an error.

## Procedure ids

Stable ids, shared by `runbook` and `controls`:

| Id | Applies to |
| --- | --- |
| `db-restore` | managed databases (RDS, Aurora, Azure SQL/PostgreSQL/MySQL, Cloud SQL); for RDS and Aurora, steps that read the subnet, security and parameter group from the state of the groups the code declares beside the database |
| `storage-restore` | object storage with versioning or backups (S3, Blob, GCS) |
| `secret-rotate` | secrets stores (Secrets Manager, Key Vault secrets, Secret Manager) |
| `key-rotate` | KMS keys (KMS, Key Vault keys, Cloud KMS) |
| `cert-renew` | managed certificates (ACM, App Service certs, Certificate Manager) |
| `service-scale` | compute that scales (ASG, ECS, AKS, App Service, GKE, Cloud Run) |
| `region-failover` | a resource type that `db-restore`, `storage-restore`, `secret-rotate`, `key-rotate`, `cert-renew` or `service-scale` covers, or `google_alloydb_cluster`, and that has resources in two or more regions; or an `azurerm_mssql_failover_group` |
| `data-restore` | other data stores: tables, caches, search, warehouses, disks and file systems |
| `state-recover` | every root module that declares a resource, by its backend type |
| `service-diagnose` | compute, clusters and load balancers |
| `service-restart` | compute that can be restarted |
| `dns-change` | DNS zones and records |
| `resource-decommission` | databases, object storage, data stores and compute |
| `finding-respond` | always, when Refactor findings are given (later) |
