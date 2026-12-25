// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// Only the type of a root module's state backend is read: the backend block's
// attributes (bucket, key, account) are never looked at.

// backends is the backend type of each root that configures one, or nil.
func backends(cfgs map[string]*dirConfig, roots []string) map[string]string {
	var out map[string]string
	for _, r := range roots {
		if b := cfgs[r].Backend; b != "" {
			if out == nil {
				out = map[string]string{}
			}
			out[r] = b
		}
	}
	return out
}

// backendOf is the backend type a terraform block configures: the label of its
// backend block, "cloud" for a cloud block, or "".
func backendOf(b *hclsyntax.Block) string {
	for _, nb := range b.Body.Blocks {
		switch {
		case nb.Type == "cloud":
			return "cloud"
		case nb.Type == "backend" && len(nb.Labels) == 1 && validIdent(nb.Labels[0]):
			return nb.Labels[0]
		}
	}
	return ""
}

// jsonBackendOf is backendOf for the JSON syntax.
func jsonBackendOf(body hcl.Body) string {
	content, _, _ := body.PartialContent(&hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{
		{Type: "cloud"}, {Type: "backend", LabelNames: []string{"type"}},
	}})
	if content == nil {
		return ""
	}
	for _, b := range content.Blocks {
		switch {
		case b.Type == "cloud":
			return "cloud"
		case validIdent(b.Labels[0]):
			return b.Labels[0]
		}
	}
	return ""
}
