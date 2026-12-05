# azure-gcp-standalone

One repository, two clouds, no Arkwarden Import files.

- `envs/azure-prod` (azurerm): resource group, network, Key Vault with a secret
  and a key, and local modules for a PostgreSQL flexible server, a storage
  account and an AKS cluster with a workload node pool.
- `envs/gcp-prod` (google): KMS key ring and key, Secret Manager secret, and
  local modules for a Cloud SQL instance, a storage bucket and a Cloud Run
  service.

`docs/arkwarden` was generated with, from this directory:

```sh
arkwarden-runbooks generate --runbooks --controls --prose none
```

Then check it with `arkwarden-runbooks verify`. The end-to-end test in
`cmd/arkwarden-runbooks/examples_test.go` regenerates it and fails when the
committed copy differs; `make golden` rewrites it.
