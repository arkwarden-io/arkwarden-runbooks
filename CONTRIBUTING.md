# Contributing

Thank you for helping. [docs/architecture.md](docs/architecture.md) describes how the packages fit together: read it before your first change.

## Workflow

- Branch from `main` and open the pull request against it. Keep it to one logical change; a bug fix includes a test that fails without the fix.
- Pull requests are squash-merged and releases are made from the history by release-please, so the title becomes the commit on `main`: write it as a [Conventional Commit](https://www.conventionalcommits.org/), such as `fix(render): list every restore step of a database`.
- A pull request merges once its checks are green, the CLA check included.

## Contributor License Agreement

Contributions are accepted under the [Contributor License Agreement](CLA.md). On your first pull request the `cla` workflow asks you to comment

> I have read the CLA Document and I hereby sign the CLA

once; it covers all your later pull requests.

## Checking a change

You need Go (the version in `go.mod`). `make help` lists the targets:

```sh
make test PKG=./internal/render/...   # go test; PKG defaults to ./...
make vet
make lint                             # golangci-lint, at the version CI uses
make fmt
```

Output is deterministic and must read as written by an engineer for the estate it describes, with no secret and no resource attribute value other than names. Golden files under `testdata/` pin it: rewrite them with `make golden`, then review the diff before committing it. Never edit a golden file by hand.

The guards in `internal/runbook/guards_test.go` read every runbook the recipes can generate. A new or changed command also needs `scripts/cli-grammar.sh` (Docker and the AWS CLI), which rewrites the list of subcommands and flags the real `aws`, `az`, `gcloud` and `bq` accept.

## Licence

ArkWarden Runbooks is AGPL-3.0-only (see [LICENSE](LICENSE)). Every Go file starts with a two-line licence header:

<!-- REUSE-IgnoreStart -->
```go
// Copyright 2026 <your name>
// SPDX-License-Identifier: AGPL-3.0-only
```
<!-- REUSE-IgnoreEnd -->

Shell scripts and workflows carry the same two lines as `#` comments. By contributing you agree your contribution is licensed that way, and the [CLA](CLA.md) you sign also grants the project owner the right to relicense it.
