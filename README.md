# Arkwarden Runbooks

Arkwarden Runbooks reads a Terraform or OpenTofu repository and writes the documents an on-call engineer needs into that repository, as Markdown:

- an **architecture overview** per environment, with a Mermaid diagram;
- a **resource catalogue** of every resource and module, with the file and line it is declared on;
- **runbooks** for the operations that go wrong at 3 a.m.: restore a database, restore objects in storage, rotate a secret or a key, renew a certificate, scale a service, fail over a region, respond to a finding;
- a **control mapping** from those runbooks to NIS2, DORA, the Cyber Resilience Act and ISO/IEC 27001.

Every command, Terraform address and file a document names is checked against the code before anything is written. The output is deterministic, so the documents change in a pull request only when the estate does. AWS, Azure and Google Cloud are covered.

```
docs/arkwarden/
├── manifest.json
├── production/
│   ├── architecture.md
│   ├── catalogue.md
│   ├── controls.md
│   └── runbooks/
│       ├── db-restore.md
│       └── storage-restore.md
└── development/
    └── …
```

See [examples/](examples/) for sample repositories and the documents generated from them.

## Use it on its own

Arkwarden Runbooks needs no account and no other Arkwarden product. Point it at any Terraform repository:

```sh
arkwarden-runbooks generate --repo . --runbooks --controls
arkwarden-runbooks verify   --repo .
```

Terraform is read for addresses, types, files, lines, module calls and references, never for attribute values, and no secret ends up in the output. Nothing calls a cloud. By default the runbooks are written from templates with no model call (`--prose none`); `--prose key` adds model-written text to the steps using your own `ANTHROPIC_API_KEY`, after showing the estimated cost.

## Use it with Arkwarden

Arkwarden Runbooks also works with the other Arkwarden products. Using it through Arkwarden needs the **Team plan or above**:

- `--inventory` and `--graph` read the `inventory/v1` and `graph/v1` files that [Arkwarden Import](https://github.com/arkwarden-io/arkwarden-import) exports, so the documents show the regions, accounts and dependencies that the Terraform alone does not;
- `--prose managed` writes the step text through Arkwarden's managed model and bills it to your plan, so you need no model key of your own.

Arkwarden Cloud and the managed proxy check the plan; this code does not. On a lower plan the managed calls are refused with a message that says so, and every other part of the tool keeps working.

## GitHub Action

The repository root is a composite Action that installs a signed, pinned release, runs `generate` and `verify`, and can open a pull request with the documents:

```yaml
- uses: actions/checkout@<sha>
- uses: arkwarden-io/arkwarden-runbooks@<sha>
  with:
    version: v0.1.0
    runbooks: "true"
    controls: "true"
    pull-request: "true"
```

## Documentation

- [docs/usage.md](docs/usage.md): installing, every command and flag, the Action's inputs and outputs, and verifying a release.
- [docs/architecture.md](docs/architecture.md): how it works, package by package.
- [examples/](examples/): sample repositories and their generated documents.

## Status

In development; the repository is private until the first release.

## Licence

GNU Affero General Public License v3.0 only. See [LICENSE](LICENSE).
