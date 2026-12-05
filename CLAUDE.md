# arkwarden-runbooks

Go CLI that writes an estate's architecture overview, resource catalogue, runbooks
and control mapping as Markdown. AGPL-3.0-only; keep the per-file SPDX headers.
Design and package contracts: docs/architecture.md. Keep to them; change
`internal/estate` only in its own pull request.

- `make test PKG=./internal/render/...`, `make vet`, `make lint`, `make fmt`, `make golden`.
- Plain Conventional Commits, no attribution lines. Branch, push, open a draft PR.
- Output must read as written by a senior engineer for this estate; no secrets,
  no attribute values; deterministic.
