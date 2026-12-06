# Copyright 2026 Gabriel Ignat
# SPDX-License-Identifier: AGPL-3.0-only

# Run `make help` for the targets. PKG narrows go test, go vet and the linter.
PKG ?= ./...
GOLANGCI_LINT_VERSION := v2.15.0

.PHONY: help build test vet lint fmt fast golden notices notices-check
.DEFAULT_GOAL := help

help: ## List the targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-13s %s\n", $$1, $$2}'

build: ## Build the command into ./arkwarden-runbooks
	go build -o arkwarden-runbooks ./cmd/arkwarden-runbooks

test: ## go test on PKG
	go test $(PKG)

vet: ## go vet on PKG
	go vet $(PKG)

lint: ## golangci-lint on PKG (CI runs $(GOLANGCI_LINT_VERSION))
	golangci-lint run --config .golangci.json $(PKG)

fmt: ## Format the Go code
	gofmt -s -w .

fast: ## gofmt and vet
	@test -z "$$(gofmt -s -l .)" || { echo "gofmt: run make fmt"; gofmt -s -l .; exit 1; }
	go vet ./...

GOLDEN_PKGS = $(shell grep -rl --include='*_test.go' '"update", false' . | xargs -r -n1 dirname | sort -u)

golden: ## Rewrite the golden files (go test -update, only where a package defines it), then review the diff
	go test -count=1 $(GOLDEN_PKGS) -update
	@git status --short -- '*/testdata/*'

notices: ## Rewrite THIRD_PARTY_NOTICES from the module cache
	scripts/third-party-notices.sh

notices-check: ## Fail if a dependency's licence is missing or THIRD_PARTY_NOTICES is stale
	scripts/third-party-notices.sh --check
