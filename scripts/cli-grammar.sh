#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
# Rewrites internal/runbook/testdata/cli-grammar.json from the real CLIs: the
# local aws CLI v2, and az, gcloud and bq in their vendors' images, with no
# network and no credentials. Also parses every command with them.
set -eu
cd "$(dirname "$0")/.."
az=cli-grammar-az-$$
gc=cli-grammar-gcloud-$$
trap 'docker rm -f "$az" "$gc" >/dev/null 2>&1 || true' EXIT
docker run -d --rm --network none --name "$az" mcr.microsoft.com/azure-cli:latest sleep 3600 >/dev/null
docker run -d --rm --network none --name "$gc" gcr.io/google.com/cloudsdktool/google-cloud-cli:stable sleep 3600 >/dev/null
export RUNBOOKS_CLI_AWS=aws
export RUNBOOKS_CLI_AZ="docker exec $az sh -c"
export RUNBOOKS_CLI_GCLOUD="docker exec $gc sh -c"
go test -count=1 -run 'Grammar' ./internal/runbook/ -update-grammar
go test -count=1 -run 'RealCLI|CatchesAnInvalidFlag' ./internal/runbook/
