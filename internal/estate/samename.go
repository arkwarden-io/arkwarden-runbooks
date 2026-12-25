// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package estate

import "strings"

// SameName reports that two spellings name one resource: Azure's names are not
// case sensitive, and a DNS name may end in a dot.
func SameName(provider, a, b string) bool {
	if provider == "azurerm" {
		return strings.EqualFold(a, b)
	}
	return strings.TrimSuffix(a, ".") == strings.TrimSuffix(b, ".")
}
