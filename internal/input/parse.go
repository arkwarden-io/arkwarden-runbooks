// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

package input

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	"github.com/zclconf/go-cty/cty"
)

// resourceDecl is one resource block. Refs are the things its expressions
// mention ("aws_x.y", "module.m", "local.l"); values are never kept.
type resourceDecl struct {
	Type, Name, File string
	Line             int
	Refs             []string
}

// moduleDecl is one module call.
type moduleDecl struct {
	Name, Source, Version, File string
	Line                        int
	Refs                        []string
}

// dirConfig is the syntax of the *.tf files of one directory.
type dirConfig struct {
	Dir       string // slash-separated, relative to the repository, "." for the root
	Resources []resourceDecl
	Modules   []moduleDecl
	Locals    map[string][]string // local name -> refs of its expression
}

// scan parses every *.tf under repo, skipping .terraform and hidden
// directories, and returns one dirConfig per directory that has any.
func scan(repo string) (map[string]*dirConfig, error) {
	files := map[string][]string{}
	err := filepath.WalkDir(repo, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != repo && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() || !strings.HasSuffix(d.Name(), ".tf") {
			return nil
		}
		rel, err := filepath.Rel(repo, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !validRelPath(rel) {
			return fmt.Errorf("%q is not a path the tool can name: use letters, digits and . _ - @ %% + = : , ~ in file and directory names", rel)
		}
		dir := path.Dir(rel)
		files[dir] = append(files[dir], rel)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read terraform under %s: %w", repo, err)
	}
	out := map[string]*dirConfig{}
	for dir, list := range files {
		sort.Strings(list)
		cfg := &dirConfig{Dir: dir, Locals: map[string][]string{}}
		for _, rel := range list {
			src, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(rel)))
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", rel, err)
			}
			if err := cfg.parse(rel, src); err != nil {
				return nil, err
			}
		}
		if len(cfg.Resources) > 0 || len(cfg.Modules) > 0 {
			out[dir] = cfg
		}
	}
	return out, nil
}

func (c *dirConfig) parse(rel string, src []byte) error {
	f, diags := hclsyntax.ParseConfig(src, rel, hcl.InitialPos)
	if diags.HasErrors() {
		return fmt.Errorf("parse %s: %s", rel, diags.Error())
	}
	body, ok := f.Body.(*hclsyntax.Body)
	if !ok {
		return nil
	}
	for _, b := range body.Blocks {
		switch b.Type {
		case "resource", "data":
			if len(b.Labels) != 2 {
				continue
			}
			if err := checkLabels(rel, b); err != nil {
				return err
			}
			if b.Type == "data" {
				continue
			}
			c.Resources = append(c.Resources, resourceDecl{
				Type: b.Labels[0], Name: b.Labels[1], File: rel,
				Line: b.TypeRange.Start.Line, Refs: bodyRefs(b.Body),
			})
		case "module":
			if len(b.Labels) != 1 {
				continue
			}
			if err := checkLabels(rel, b); err != nil {
				return err
			}
			if err := checkModuleCall(rel, b); err != nil {
				return err
			}
			c.Modules = append(c.Modules, moduleDecl{
				Name: b.Labels[0], File: rel,
				Line:    b.TypeRange.Start.Line,
				Source:  literal(b.Body.Attributes["source"]),
				Version: literal(b.Body.Attributes["version"]),
				Refs:    bodyRefs(b.Body),
			})
		case "locals":
			for name, a := range b.Body.Attributes {
				c.Locals[name] = exprRefs(a.Expr)
			}
		}
	}
	return nil
}

// checkLabels fails for a resource type or name, data source or module name
// that is not a Terraform identifier.
func checkLabels(rel string, b *hclsyntax.Block) error {
	kind := []string{"type", "name"}
	if b.Type == "module" {
		kind = []string{"name"}
	}
	for i, l := range b.Labels {
		if !validIdent(l) {
			return fmt.Errorf("%s:%d: %s %s %q is not a Terraform identifier", rel, b.TypeRange.Start.Line, b.Type, kind[i], l)
		}
	}
	return nil
}

// checkModuleCall fails for a module source or version that holds characters
// no source or version has.
func checkModuleCall(rel string, b *hclsyntax.Block) error {
	line := b.TypeRange.Start.Line
	if s := literal(b.Body.Attributes["source"]); s != "" && !sourceRE.MatchString(s) {
		return fmt.Errorf("%s:%d: module %q source %q is not a path, registry address or URL", rel, line, b.Labels[0], s)
	}
	if v := literal(b.Body.Attributes["version"]); v != "" && !versionRE.MatchString(v) {
		return fmt.Errorf("%s:%d: module %q version %q is not a version constraint", rel, line, b.Labels[0], v)
	}
	return nil
}

// literal returns an attribute's value only when it is a plain string
// literal (module source and version); anything computed gives "".
func literal(a *hclsyntax.Attribute) string {
	if a == nil {
		return ""
	}
	v, diags := a.Expr.Value(nil)
	if diags.HasErrors() || v.IsNull() || !v.IsKnown() || v.Type() != cty.String {
		return ""
	}
	return v.AsString()
}

func bodyRefs(b *hclsyntax.Body) []string {
	var refs []string
	for _, a := range b.Attributes {
		refs = append(refs, exprRefs(a.Expr)...)
	}
	for _, nb := range b.Blocks {
		refs = append(refs, bodyRefs(nb.Body)...)
	}
	return refs
}

// exprRefs returns the references an expression makes, as "type.name",
// "module.name" or "local.name".
func exprRefs(e hclsyntax.Expression) []string {
	var refs []string
	for _, tr := range e.Variables() {
		if len(tr) < 2 {
			continue
		}
		attr, ok := tr[1].(hcl.TraverseAttr)
		if !ok {
			continue
		}
		root := tr.RootName()
		switch {
		case root == "module" || root == "local":
			refs = append(refs, root+"."+attr.Name)
		case strings.Contains(root, "_"):
			refs = append(refs, root+"."+attr.Name)
		}
	}
	return refs
}

// isLocalSource reports whether a module source is a path inside the repository.
func isLocalSource(s string) bool {
	return s == "." || s == ".." || strings.HasPrefix(s, "./") || strings.HasPrefix(s, "../")
}
