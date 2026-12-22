// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package llm

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
)

func TestManagedRefusesATokenOfAnotherProduct(t *testing.T) {
	mint := func(claims string) string {
		return "tmpx_" + base64.RawURLEncoding.EncodeToString([]byte(claims)) + ".signature"
	}
	for _, tc := range []struct {
		name, token string
		refused     bool
	}{
		{"minted for Runbooks", mint(`{"product":"runbooks"}`), false},
		{"minted with no product asked for", mint(`{"product":"arkwarden"}`), true},
		{"no product claim", mint(`{"scope":"x"}`), true},
		{"not readable: the proxy decides", "tmpx_canary", false},
		{"not base64: the proxy decides", "tmpx_a+b.c", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := NewManaged(Config{BaseURL: "http://127.0.0.1:9", Token: tc.token})
			if got := errors.Is(err, ErrManagedProduct); got != tc.refused {
				t.Fatalf("refused = %v (%v), want %v", got, err, tc.refused)
			}
			if err != nil && strings.Contains(err.Error(), tc.token) {
				t.Error("the error holds the token")
			}
		})
	}
}
