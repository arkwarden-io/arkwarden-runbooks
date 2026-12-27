// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schemas/*.json
var schemaFS embed.FS

// graphDoc is the part of graph/v1 the estate uses.
type graphDoc struct {
	Cloud string      `json:"cloud"`
	Nodes []graphNode `json:"nodes"`
	Redac struct {
		Addresses string `json:"addresses"`
	} `json:"redaction"`
}

type graphNode struct {
	Kind        string `json:"kind"`
	Type        string `json:"type"`
	ID          string `json:"id"`
	Account     string `json:"account"`
	Region      string `json:"region"`
	Environment string `json:"environment"`
	Address     string `json:"address"`
	Root        string `json:"root"`
}

// inventoryDoc is the part of inventory/v1 the estate uses.
type inventoryDoc struct {
	Cloud     string              `json:"cloud"`
	Resources []inventoryResource `json:"resources"`
}

type inventoryResource struct {
	Type     string            `json:"type"`
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Account  string            `json:"account"`
	Region   string            `json:"region"`
	Status   string            `json:"status"`
	Owner    string            `json:"owner"`
	Team     string            `json:"team"`
	TeamHint string            `json:"team_hint"`
	Tags     map[string]string `json:"tags"`
}

// readValidated reads a JSON file, validates it against the vendored schema
// (schemas/<name>-v1.schema.json) and decodes it into v.
func readValidated(file, name string, v any) error {
	raw, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	if err := validate(raw, name); err != nil {
		return fmt.Errorf("%s is not valid %s/v1: %w", file, name, err)
	}
	return json.Unmarshal(raw, v)
}

func validate(raw []byte, name string) error {
	schemaSrc, err := schemaFS.ReadFile("schemas/" + name + "-v1.schema.json")
	if err != nil {
		return err
	}
	schemaDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemaSrc))
	if err != nil {
		return err
	}
	allowNewFields(schemaDoc)
	m, _ := schemaDoc.(map[string]any)
	url, _ := m["$id"].(string)
	c := jsonschema.NewCompiler()
	if err := c.AddResource(url, schemaDoc); err != nil {
		return err
	}
	sch, err := c.Compile(url)
	if err != nil {
		return err
	}
	inst, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
	if err != nil {
		return err
	}
	return sch.Validate(inst)
}

// allowNewFields opens the closed objects of a schema to fields it does not
// name. Import's schemas are closed for the side that writes, and a later
// Import may add a field to v1. The estate reads only the fields it knows, so
// one it does not know is ignored, not an error: otherwise each new field would
// stop the released Runbooks from reading the released Import's files. What it
// does read is still checked, by the rest of the schema and by validate.go.
//
// A name that differs from a known one in case alone is still refused:
// encoding/json would decode "Cloud" into the field for "cloud", past the
// checks the schema makes on "cloud".
func allowNewFields(v any) {
	switch v := v.(type) {
	case map[string]any:
		closed, ok := v["additionalProperties"].(bool)
		if props, has := v["properties"].(map[string]any); ok && !closed && has {
			delete(v, "additionalProperties")
			var names []any
			var quoted []string
			for name := range props {
				names = append(names, name)
				quoted = append(quoted, regexp.QuoteMeta(name))
			}
			v["propertyNames"] = map[string]any{"anyOf": []any{
				map[string]any{"enum": names},
				map[string]any{"not": map[string]any{"pattern": "^(?i:" + strings.Join(quoted, "|") + ")$"}},
			}}
		}
		for _, x := range v {
			allowNewFields(x)
		}
	case []any:
		for _, x := range v {
			allowNewFields(x)
		}
	}
}
