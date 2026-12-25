// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"os"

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
