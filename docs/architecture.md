# Architecture

ArkWarden Runbooks writes the documents a team needs to run an estate, from the
Terraform in its repository and, when present, the `inventory/v1` and
`graph/v1` files ArkWarden Import exports:

| Document | File | Written by | Needs a model |
| --- | --- | --- | --- |
| Architecture overview | `<out>/<env>/architecture.md` | `internal/render` | no |
| Resource catalogue | `<out>/<env>/catalogue.md` | `internal/render` | no |
| Runbooks | `<out>/<env>/runbooks/<id>.md` | `internal/runbook` | optional (prose) |
| Control mapping | `<out>/<env>/controls.md` | `internal/controls` | no |
| Manifest | `<out>/manifest.json`: tool version and the SHA-256 of every file | `cmd/arkwarden-runbooks` | no |

`<out>` is `docs/arkwarden` by default. Every document is written with no account. Linking to ArkWarden Cloud is on every plan;
managed prose needs the Team plan or above, which ArkWarden Cloud and the
managed proxy check, not this code.

## Rules

- **No secrets, no attribute values.** The model (`internal/estate`) carries only
  what `graph/v1` and `inventory/v1` already carry. Terraform is read for
  addresses, types, files, lines, module calls and references, never for
  attribute values.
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
arkwarden-runbooks generate [--repo .] [--inventory FILE] [--graph FILE] [--exclude GLOB]... [--out docs/arkwarden]
                            [--runbooks] [--controls] [--prose managed|key|none] [--yes]
                            [--max-calls N] [--max-tokens N]
arkwarden-runbooks estimate [same flags, no --yes]   # tokens and cost of the prose, no calls
arkwarden-runbooks verify   [--repo .] [--out docs/arkwarden] [--inventory FILE] [--graph FILE] [--exclude GLOB]...
arkwarden-runbooks version
```

Without `--runbooks` only the overview and catalogue are written. `--prose none` (the
default) writes runbooks from their templates alone, with no model call.

## Packages and the contracts between them

- `internal/estate`: the model. Changing it changes every package: do it in its
  own pull request.
- `internal/input`: `Load(Options) (*estate.Estate, error)`, with
  `Options{Repo, Inventory, Graph string}`. Reads `*.tf` with
  `github.com/hashicorp/hcl/v2` (syntax only, no evaluation), and validates the
  JSON files against the schemas vendored under `internal/input/schemas/`
  (copied from `arkwarden-io/arkwarden-import/schemas/`). Environments come from
  `graph/v1` node `environment`, else from root directories
  (`envs/<name>`, `environments/<name>`, `vars/<name>`), else `default`.
- `internal/render`: `Overview(w io.Writer, e *estate.Estate, env estate.Environment) error`
  and `Catalogue(...)` with the same signature. Golden tests under `testdata/`.
- `internal/runbook`: `Plan(env estate.Environment) []Runbook` and
  `Render(w io.Writer, rb Runbook, prose Prose) error` (and `RenderContext`, which takes the context the model calls use), where
  `type Prose interface { Expand(ctx context.Context, rb Runbook) (map[int]string, error) }`
  returns extra text per step index; a nil `Prose` means templates only.
  `Runbook{ID, Title string; Resources []string; Steps []Step}`,
  `Step{Text, Address, Command string}`.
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
| `region-failover` | a resource type that another runbook covers and that has resources in two or more regions |
| `finding-respond` | always, when Refactor findings are given (later) |
