// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// Command arkwarden-runbooks writes an estate's architecture overview, resource
// catalogue, runbooks and control mapping as Markdown, from the Terraform in the
// repository and the inventory/v1 and graph/v1 files Arkwarden Import exports.
// See docs/architecture.md.
package main

import (
	"fmt"
	"os"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "version" || os.Args[1] == "--version") {
		fmt.Println("arkwarden-runbooks", version)
		return
	}
	fmt.Fprintln(os.Stderr, "usage: arkwarden-runbooks <generate|estimate|verify|version> [flags]")
	os.Exit(2)
}
