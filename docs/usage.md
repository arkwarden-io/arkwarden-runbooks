# Usage

ArkWarden Runbooks reads the Terraform in a repository, and the `inventory/v1` and `graph/v1` files [ArkWarden Import](https://github.com/arkwarden-io/arkwarden-import) exports when you have them, and writes Markdown documents under `docs/arkwarden`: an architecture overview and a resource catalogue per environment, and, when you ask for them, runbooks and a control mapping. It then checks that every Terraform address and file the documents name exists at that commit. The design is in [architecture.md](architecture.md).

## Install

Download the archive for your platform from the [releases page](https://github.com/arkwarden-io/arkwarden-runbooks/releases): `arkwarden-runbooks_<version>_<os>_<arch>.tar.gz` (`.zip` on Windows), for Linux, macOS and Windows on amd64 and arm64. Check it, unpack it and put `arkwarden-runbooks` on your path. The binary is pure Go and needs nothing installed.

Each release holds the archives, a checksums file `arkwarden-runbooks_<version>_SHA256SUMS` and its signature `arkwarden-runbooks_<version>_SHA256SUMS.sigstore.json`. The release workflow signs the checksums with [cosign](https://github.com/sigstore/cosign) keylessly: GitHub gives the workflow a short-lived identity token, Sigstore issues a certificate for that identity, and the signature is logged in a public transparency log. The archives also have a GitHub artifact attestation of their build provenance. For `v1.2.3` (cosign 2 or later):

```sh
cosign verify-blob \
  --bundle arkwarden-runbooks_1.2.3_SHA256SUMS.sigstore.json \
  --certificate-identity https://github.com/arkwarden-io/arkwarden-runbooks/.github/workflows/release.yml@refs/tags/v1.2.3 \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  arkwarden-runbooks_1.2.3_SHA256SUMS
sha256sum --ignore-missing --check arkwarden-runbooks_1.2.3_SHA256SUMS
gh attestation verify arkwarden-runbooks_1.2.3_linux_amd64.tar.gz --repo arkwarden-io/arkwarden-runbooks
```

The identity names the workflow file and the tag it ran for, so a checksums file signed by anything else, or for another tag, fails. Then run `arkwarden-runbooks version`.

## Commands

```
arkwarden-runbooks generate [--repo .] [--inventory FILE] [--graph FILE] [--exclude GLOB]... [--out docs/arkwarden]
                            [--runbooks] [--controls] [--prose managed|key|none] [--yes]
                            [--max-calls N] [--max-tokens N]
arkwarden-runbooks estimate [same flags, no --yes]   # tokens and cost of the prose, no calls
arkwarden-runbooks verify   [--repo .] [--out docs/arkwarden] [--inventory FILE] [--graph FILE] [--exclude GLOB]...
arkwarden-runbooks version
```

| Flag | Meaning |
| --- | --- |
| `--repo` | The Terraform repository to read. Default `.`. Terraform is read for addresses, types, files, lines, module calls and references, never for attribute values. It reads `*.tf`, `*.tofu` and the JSON forms `*.tf.json` and `*.tofu.json` (a `.tofu` file replaces the `.tf` file of the same name), and skips hidden and `node_modules` directories. A file whose path or syntax it cannot read is skipped with a warning on stderr, unless it is in a root module or a module a root calls, or nothing else could be read: then the run fails. Local modules may nest 32 levels deep and a root may expand to 50,000 resources and module calls. |
| `--inventory` | An `inventory/v1` file from ArkWarden Import. |
| `--graph` | A `graph/v1` file from ArkWarden Import. Its environments are used when present; otherwise environments come from the root directories (`envs/<name>`, `environments/<name>`, `vars/<name>`), else `default`. |
| `--exclude` | A path or glob, relative to `--repo`, whose Terraform is not read, such as `templates` or `*/fixtures`; a directory excludes everything under it. Repeat the flag for more. `verify` rebuilds the estate to check the documents, so give it the same `--exclude` flags `generate` was given. |
| `--out` | Where the documents go, inside `--repo`: a relative path is read from `--repo`, wherever the command runs from. Default `docs/arkwarden`. Documents from an earlier run that this run no longer writes are removed; only files listed in the previous `manifest.json` are ever removed, and only while they still hold what it recorded: a file you edited is kept and named on stderr. Everything under `--out` is read, written and removed through that directory alone: a path in `manifest.json` that is absolute, uses `\` or has a `..` element is refused, and a symbolic link that leads out of it is never followed. |
| `--runbooks` | Also write the runbooks, `<out>/<env>/runbooks/<id>.md`. Without it only the overview and the catalogue are written. |
| `--controls` | Also write the control mapping, `<out>/<env>/controls.md` (NIS2, DORA, CRA and ISO 27001 references). It links to the runbooks, so it writes them too. It also lists the resource types that have runbooks, and the resources of the environment that hold data or state (DynamoDB tables, EFS file systems, Redis caches and the like) but have none, so the mapping is not read as covering the whole estate. |
| `--prose` | Where extra text for the runbook steps comes from: `none` (the default) writes them from templates alone with no model call, `managed` uses ArkWarden's proxy, `key` uses your own model key from the environment. `managed` and `key` need `--runbooks` or `--controls`, because the text is added to the runbooks. Each note the model wrote sits under its step after a `*Model-written note:*` line, so a reader can tell it from the template text. |
| `--max-calls`, `--max-tokens` | The most model calls (100 by default) and input plus output tokens (2,000,000) a run may use. A runbook of more than 40 steps goes in several calls, so each reply fits the output limit. `generate` refuses an estimate above either ceiling even with `--yes` or `CI=true`, and a run stops calling when it reaches one. A call that fails because the model is overloaded or rate limited (HTTP 429, 5xx, 529) or times out is repeated twice with a pause. A call that still fails, a reply cut off at the output limit or a spent ceiling or budget leaves that runbook's steps without notes and prints a warning; the run goes on and writes every document. A refused token, plan or key stops the run. |
| `--yes` | `generate` only. With `--prose managed` or `key` it prints the estimate first and makes the calls only with `--yes`, or when `CI=true` is set. |

The credentials come from the environment: `ARKWARDEN_PROXY_URL` and `ARKWARDEN_PROXY_TOKEN` for `managed`, `ANTHROPIC_API_KEY` for `key`. `managed` sends `POST {ARKWARDEN_PROXY_URL}/v1/messages` in the Anthropic Messages format with `Authorization: Bearer $ARKWARDEN_PROXY_TOKEN`, the short-lived `tmpx_` token the ArkWarden Cloud mints (it lives at most an hour). It names no model: the proxy chooses it. When the proxy refuses, the error says why and never prints the token or the response: a 401 means the token is missing, invalid or expired, and a 402 means the plan covers managed prose but its budget or balance is used up (top it up in ArkWarden Cloud), and a 403 means managed prose needs an ArkWarden Cloud plan of Team or above (use `--prose none` or `--prose key` to run without ArkWarden). `generate` writes nothing when the check of its own output fails; it exits 1 and lists each problem as `file:line: message`. It also writes `<out>/manifest.json`: the tool version and the SHA-256 of every file, sorted by path. It holds nothing that differs from run to run, no commit and no time, so with `--prose none` it changes only when a document does, or when you upgrade the tool.

`estimate` takes the same flags as `generate` except `--yes`, and prints the tokens and cost the prose would use, without calling anything; with `--prose none` there is nothing to estimate and it says so. Every command exits 0 on success, 1 when the run fails or a document does not check out, and 2 when the command line cannot be used. `verify` also fails when a file differs from `manifest.json` (line ends are compared as LF, so a CRLF checkout passes) or when a Markdown file under `--out` is not listed in it; every Markdown file is checked whether or not the manifest lists it. A fenced block in a block quote or list item, a fence in any language but hcl, json, yaml, text or mermaid, and an indented code block are checked or refused like a plain `sh` fence. `--out` must be a directory of its own below `--repo`: the repository itself and a path through a symbolic link are refused. Give it the `--inventory` and `--graph` that `generate` was given when the graph names environments that the directories do not. `verify` fails when a document names a Terraform address or file that does not exist at that commit, or a command the runbook package cannot emit. It does not find a resource a document leaves out: to see whether the documents are out of date, run `generate` and look at what changes, as the Action does. A passing `verify` says so in a `note:` line on stdout, and says which of `--inventory` and `--graph` it was not given; the exit code is 0 either way. With `--prose none` the output is deterministic: the same inputs give byte-identical files, with no timestamps in the documents or the manifest. See [Determinism and model-written prose](#determinism-and-model-written-prose) for `--prose key` and `managed`.

### Determinism and model-written prose

With `--prose none` (the default) a run is a pure function of the Terraform and of the `--inventory` and `--graph` files: an unchanged estate gives byte-identical documents and manifest, so a regenerated copy differs from the committed one only when the estate does.

`--prose key` and `--prose managed` are not deterministic. The runbooks' step text comes from a model call, the answers are not cached, and the model words each note a little differently every run. The documents and the manifest's hashes then change on a run with no change to the estate, and each run is a paid model call. `verify` still passes, because it checks the documents against the manifest `generate` wrote, but a committed copy will not match a fresh run.

In the Action this decides how you schedule it. With `prose: none` a scheduled or push-triggered run opens or updates a pull request only when the estate changed. With `prose: key` or `managed` and `pull-request: "true"` the pull request is updated on every run, and `CI=true` on a runner makes the calls without `--yes`. Run model-written prose when the estate changes (a push that touches the Terraform, or `workflow_dispatch`), not on a timer, or keep the scheduled run on `prose: none`.

## GitHub Action

The repository root is a composite Action. It installs a pinned release, verifies the checksums file's keyless signature (it must come from this repository's `release.yml` at that tag) and the archive's checksum, runs `generate` and then `verify` on the checked-out repository, and lists the files that changed (`manifest.json` alone does not count: an upgrade of the tool changes it without changing a document). With `pull-request` it opens or updates a pull request with them. It never calls a cloud provider; only `prose: managed` calls ArkWarden Cloud, to get a proxy token (see [Managed prose](#managed-prose)).

| Input | Default | Meaning |
| --- | --- | --- |
| `version` | | The release to install, such as `v0.1.0`. Required unless `binary` is set. |
| `binary` | | A binary to run instead of installing a release. |
| `token` | `github.token` | Token the release is downloaded with. It needs read access to this repository. |
| `repo` | `.` | The Terraform repository to read, relative to the workspace. |
| `inventory` | | Path of an `inventory/v1` file. |
| `graph` | | Path of a `graph/v1` file. |
| `exclude` | | Paths or globs, relative to `repo`, whose Terraform is not read, one per line. Passed to both `generate` and `verify`. |
| `out` | `docs/arkwarden` | Where the documents go, relative to the workspace. It must be inside `repo`, so set it too when `repo` is not `.`. |
| `runbooks` | `false` | Write the runbooks. |
| `controls` | `false` | Write the control mapping. |
| `prose` | `none` | `none`, `managed` or `key`. Credentials for the last two come from the environment of the step, never from an input. They also need `runbooks` or `controls` to be `true`. |
| `max-calls` | | The most model calls a run may make; empty keeps the tool's default of 100. Passed as `--max-calls`. |
| `max-tokens` | | The most input plus output tokens a run may use; empty keeps the default of 2,000,000. Passed as `--max-tokens`. |
| `cloud-url` | `https://arkwarden.io` | ArkWarden Cloud, used only with `prose: managed` to get a proxy token. The host must be `arkwarden.io` or a subdomain. |
| `verify` | `true` | Run `verify` after `generate`. |
| `pull-request` | `false` | Open or update a pull request when the documents changed. |
| `pull-request-token` | `github.token` | Token the branch is pushed and the pull request opened with. |
| `pull-request-branch` | `arkwarden-runbooks/docs` | The pull request's branch; a later run updates it. |

| Output | Meaning |
| --- | --- |
| `changed` | `true` when the run added, changed or removed a file under `out`. |
| `changed-files` | Those files, one path per line. |
| `pull-request-url` | The pull request that was opened or updated; empty when none was. |

A pull request made with the default `github.token` starts no workflows, so its checks do not run. Pass a GitHub App token (`actions/create-github-app-token`) or a fine-grained personal access token as `pull-request-token` for them to run.

### Example

Regenerate on every push to main, and on demand, and open a pull request when the documents change:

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
          version: v0.1.3 # x-release-please-version
          inventory: inventory.json
          graph: graph.json
          pull-request: "true"
```

Pin the action to a commit SHA, as for any third-party action. Run it on the default branch, not on a pull request's content: the job can push branches and open pull requests, so it must not run with Terraform from a fork.

The Action refuses to run, before it does anything else, on an event that can carry a fork's code. It runs on `push`, `workflow_dispatch`, `schedule`, `release`, `merge_group` and `repository_dispatch`; on a pull request event (`pull_request`, `pull_request_target`, `pull_request_review`, `pull_request_review_comment`) only when the pull request comes from the same repository; on `workflow_run` only when the workflow that triggered it ran in the same repository; and on `issue_comment` only for a comment on an issue, not on a pull request. Any other event is refused, with a message that names it. A reusable workflow (`workflow_call`) is judged by its caller's event.

Add `runbooks: "true"` and `controls: "true"` for the runbooks and the control mapping.

### Managed prose

With `prose: managed` and no `ARKWARDEN_PROXY_TOKEN` in the environment of the step, the Action mints one before `generate`. It asks GitHub for an OIDC token with the audience `arkwarden-api`, sends it as `Authorization: Bearer` in `POST {cloud-url}/api/proxy-token` with the body `{"product":"runbooks"}`, and exports the `token` it gets back as `ARKWARDEN_PROXY_TOKEN` (masked in the log before anything else) and the `endpoint` as `ARKWARDEN_PROXY_URL`. The token lives at most an hour. The job needs `id-token: write`:

```yaml
permissions:
  contents: write
  pull-requests: write
  id-token: write       # get a managed proxy token from ArkWarden Cloud
```

The step never prints the token or the response. A 403 `runbooks_requires_team` fails the run with "managed prose needs the ArkWarden Team plan or above; set prose: none or key", and any other refusal, such as a 402, fails it with the HTTP status and the error code alone. Set `ARKWARDEN_PROXY_TOKEN` (and `ARKWARDEN_PROXY_URL`) yourself to skip the exchange (the token has to be minted with `{"product":"runbooks"}`: one minted for another product is refused before anything is sent), or use `prose: none` or `prose: key` to run without ArkWarden Cloud, which needs no `id-token` permission. The OIDC token goes only to `cloud-url`, so its host must be `arkwarden.io` or a subdomain (https; `http` only for localhost).

## On its own, or with ArkWarden

The tool works on its own with no account. Everything it writes (overview, catalogue, runbooks, control mapping) and `verify` run against any Terraform repository, with `--prose none` or with your own model key (`--prose key`).

Linked to ArkWarden Cloud, it is on every plan: `--inventory` and `--graph` read the `inventory/v1` and `graph/v1` files from ArkWarden Import and need no plan. Only the managed prose (`--prose managed`) needs the Team plan or above, and it is billed by use. ArkWarden Cloud checks the plan when it mints the managed proxy's token, and the proxy checks the token's product. This code does not check the plan. On a plan below Team the managed call is refused, `generate` exits 1 with a message naming the plan it needs, and writes nothing. Rerun with `--prose none` or `--prose key`.
