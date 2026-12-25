// Copyright 2026 Gabriel Ignat
// SPDX-License-Identifier: AGPL-3.0-only

// What the handbook pages need beyond the estate: how each root module is run
// (engine, providers, state backend type, variables) and what refers to each
// resource. As for the estate, no value is kept: not a variable's default, not
// a backend's settings, not an attribute.

package input

import (
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
	hcljson "github.com/hashicorp/hcl/v2/json"
	"github.com/zclconf/go-cty/cty"
)

// Handbook is what the handbook pages are written from, beside the estate.
type Handbook struct {
	Roots     map[string]*Root // by directory
	Pipelines []Pipeline       // sorted by file
}

// Root is one root module directory.
type Root struct {
	Dir       string
	Engine    []Engine   // required_version constraints and version files
	Backend   string     // backend type, "cloud" for a cloud block, "" for none
	Providers []Provider // sorted by source
	LockFile  string     // the dependency lock file, "" if there is none
	Variables []Variable // the root's input variables, sorted by name
	VarFiles  []string   // *.tfvars files in the directory; never read
	// Referrers maps a resource address to the resources, and the calls of
	// modules outside the repository, whose configuration refers to it, also
	// through locals, data sources, module variables and module outputs.
	Referrers map[string][]string
	External  []string // calls of modules whose code is not in the repository
}

// Engine is a Terraform or OpenTofu version the root asks for.
type Engine struct {
	Value, File string
	Line        int
}

// Provider is one provider a root or its local modules require.
type Provider struct {
	Source      string
	Constraints []string
	Locked      string // the version in the lock file
}

// Variable is one input variable of a root. Its default is never kept.
type Variable struct {
	Name, Type, Description string
	Required, Sensitive     bool
	File                    string
	Line                    int
}

// ReadHandbook reads the root directories in roots, as estate.Environment.Roots
// names them, and the repository's pipeline files. Load has already refused
// configuration that matters and cannot be read.
func ReadHandbook(o Options, roots []string) (*Handbook, error) {
	if o.Repo == "" {
		o.Repo = "."
	}
	exclude, err := cleanExcludes(o.Exclude)
	if err != nil {
		return nil, err
	}
	repo, err := os.OpenRoot(o.Repo)
	if err != nil {
		return nil, err
	}
	defer repo.Close()
	h := &reader{repo: repo, exclude: exclude, dirs: map[string]*module{}}
	out := &Handbook{Roots: map[string]*Root{}, Pipelines: h.pipelines()}
	for _, dir := range roots {
		if dir == "" {
			dir = "."
		}
		out.Roots[dir] = h.root(dir)
	}
	return out, nil
}

// reader reads files of one repository, and nothing outside it.
type reader struct {
	repo    *os.Root
	exclude []string
	dirs    map[string]*module
}

// maxConfigBytes bounds the files read here that Load does not read.
const maxConfigBytes = 4 << 20

// file returns a regular file of the repository, or false.
func (h *reader) file(rel string, limit int64) ([]byte, bool) {
	st, err := h.repo.Lstat(filepath.FromSlash(rel))
	if err != nil || !st.Mode().IsRegular() || st.Size() > limit || excluded(rel, h.exclude) {
		return nil, false
	}
	b, err := h.repo.ReadFile(filepath.FromSlash(rel))
	return b, err == nil
}

// list returns the regular files of a directory as repository paths, sorted.
func (h *reader) list(dir string) []string {
	f, err := h.repo.Open(filepath.FromSlash(dir))
	if err != nil {
		return nil
	}
	defer f.Close()
	entries, err := f.ReadDir(-1)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		rel := path.Join(dir, e.Name())
		if e.Type().IsRegular() && validRelPath(rel) && !excluded(rel, h.exclude) {
			out = append(out, rel)
		}
	}
	sort.Strings(out)
	return out
}

// module is the parts of one directory's configuration.
type module struct {
	resources map[string][]string // "type.name" -> references
	data      map[string][]string // "data.type.name" -> references
	locals    map[string][]string
	outputs   map[string][]string
	calls     map[string]*call
	variables []Variable
	required  map[string]*requirement // by provider local name and source
	engine    []Engine
	backend   string
}

type call struct {
	source string
	args   map[string][]string
}

type requirement struct{ source, constraint string }

var moduleSchema = &hcl.BodySchema{Blocks: []hcl.BlockHeaderSchema{
	{Type: "resource", LabelNames: []string{"type", "name"}},
	{Type: "data", LabelNames: []string{"type", "name"}},
	{Type: "module", LabelNames: []string{"name"}},
	{Type: "output", LabelNames: []string{"name"}},
	{Type: "variable", LabelNames: []string{"name"}},
	{Type: "locals"},
	{Type: "terraform"},
}}

func (h *reader) module(dir string) *module {
	if m := h.dirs[dir]; m != nil {
		return m
	}
	m := &module{
		resources: map[string][]string{}, data: map[string][]string{}, locals: map[string][]string{},
		outputs: map[string][]string{}, calls: map[string]*call{}, required: map[string]*requirement{},
	}
	h.dirs[dir] = m
	var files []string
	for _, rel := range h.list(dir) {
		if isTerraformFile(path.Base(rel)) {
			files = append(files, rel)
		}
	}
	for _, rel := range overridden(files) {
		src, ok := h.file(rel, maxConfigBytes)
		if !ok {
			continue
		}
		var f *hcl.File
		var diags hcl.Diagnostics
		if strings.HasSuffix(rel, ".json") {
			f, diags = hcljson.Parse(src, rel)
		} else {
			f, diags = hclsyntax.ParseConfig(src, rel, hcl.InitialPos)
		}
		if diags.HasErrors() {
			continue
		}
		content, _, _ := f.Body.PartialContent(moduleSchema)
		for _, b := range content.Blocks {
			m.block(rel, b)
		}
	}
	sort.Slice(m.variables, func(i, j int) bool { return m.variables[i].Name < m.variables[j].Name })
	return m
}

func (m *module) block(rel string, b *hcl.Block) {
	for _, l := range b.Labels {
		if !validIdent(l) {
			return
		}
	}
	switch b.Type {
	case "resource":
		m.resources[b.Labels[0]+"."+b.Labels[1]] = allRefs(b.Body)
	case "data":
		m.data["data."+b.Labels[0]+"."+b.Labels[1]] = allRefs(b.Body)
	case "output":
		m.outputs[b.Labels[0]] = allRefs(b.Body)
	case "locals":
		attrs, _ := b.Body.JustAttributes()
		for name, a := range attrs {
			m.locals[name] = deepRefs(a.Expr)
		}
	case "module":
		attrs, _ := b.Body.JustAttributes()
		c := &call{source: literalExpr(attrs["source"]), args: map[string][]string{}}
		for name, a := range attrs {
			if name != "depends_on" && name != "providers" {
				c.args[name] = deepRefs(a.Expr)
			}
		}
		m.calls[b.Labels[0]] = c
	case "variable":
		m.variables = append(m.variables, variable(rel, b))
	case "terraform":
		m.terraform(rel, b.Body)
	}
}

var terraformSchema = &hcl.BodySchema{
	Attributes: []hcl.AttributeSchema{{Name: "required_version"}},
	Blocks: []hcl.BlockHeaderSchema{
		{Type: "required_providers"}, {Type: "backend", LabelNames: []string{"type"}}, {Type: "cloud"},
	},
}

func (m *module) terraform(rel string, body hcl.Body) {
	content, _, _ := body.PartialContent(terraformSchema)
	if a := content.Attributes["required_version"]; a != nil {
		if v := literalExpr(a); versionRE.MatchString(v) {
			m.engine = append(m.engine, Engine{Value: v, File: rel, Line: a.Range.Start.Line})
		}
	}
	for _, b := range content.Blocks {
		switch b.Type {
		case "backend":
			if validIdent(b.Labels[0]) {
				m.backend = b.Labels[0]
			}
		case "cloud":
			m.backend = "cloud"
		case "required_providers":
			attrs, _ := b.Body.JustAttributes()
			for name, a := range attrs {
				if !validIdent(name) {
					continue
				}
				r := providerRequirement(name, a.Expr)
				m.required[name+" "+r.source] = r
			}
		}
	}
}

// providerRequirement reads an entry of required_providers: an object with a
// source and a version, or the old form, a version alone. Only those two
// literals are read.
func providerRequirement(name string, e hcl.Expression) *requirement {
	r := &requirement{source: "hashicorp/" + name}
	pairs, diags := hcl.ExprMap(e)
	if diags.HasErrors() {
		r.constraint = literalValue(e)
	}
	for _, p := range pairs {
		key := hcl.ExprAsKeyword(p.Key)
		if key == "" {
			key = literalValue(p.Key)
		}
		switch v := literalValue(p.Value); {
		case key == "source" && sourceRE.MatchString(v):
			r.source = providerSource(v)
		case key == "version":
			r.constraint = v
		}
	}
	if !versionRE.MatchString(r.constraint) {
		r.constraint = ""
	}
	return r
}

// providerSource drops the default registry hosts, so a lock file and a
// requirement name the same provider the same way.
func providerSource(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimPrefix(s, "registry.terraform.io/")
	return strings.TrimPrefix(s, "registry.opentofu.org/")
}

func variable(rel string, b *hcl.Block) Variable {
	v := Variable{Name: b.Labels[0], File: rel, Line: b.DefRange.Start.Line, Type: "any"}
	attrs, _ := b.Body.JustAttributes()
	v.Required = attrs["default"] == nil
	if a := attrs["description"]; a != nil {
		v.Description = literalValue(a.Expr)
	}
	if a := attrs["sensitive"]; a != nil {
		if val, diags := a.Expr.Value(nil); !diags.HasErrors() && val.Type() == cty.Bool && val.IsKnown() && !val.IsNull() {
			v.Sensitive = val.True()
		}
	}
	a := attrs["type"]
	if a == nil {
		return v
	}
	expr := a.Expr
	if strings.HasSuffix(rel, ".json") { // the JSON syntax writes the type as a string
		parsed, diags := hclsyntax.ParseExpression([]byte(literalValue(expr)), rel, hcl.InitialPos)
		if diags.HasErrors() {
			v.Type = "(not shown)"
			return v
		}
		expr = parsed
	}
	v.Type = typeName(expr, 0)
	return v
}

// typeName writes a type constraint from its syntax tree, never from the source
// text, so the default inside optional(type, default) is left out.
func typeName(e hcl.Expression, depth int) string {
	const unknown = "(not shown)"
	if depth > 8 {
		return "..."
	}
	switch x := e.(type) {
	case *hclsyntax.ScopeTraversalExpr:
		if len(x.Traversal) == 1 && validIdent(x.Traversal.RootName()) {
			return x.Traversal.RootName()
		}
	case *hclsyntax.TemplateExpr: // the old quoted form, such as "string"
		if s := literalValue(x); validIdent(s) {
			return s
		}
	case *hclsyntax.FunctionCallExpr:
		args := x.Args
		if x.Name == "optional" && len(args) > 1 {
			args = args[:1]
		}
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = typeName(a, depth+1)
		}
		return x.Name + "(" + strings.Join(parts, ", ") + ")"
	case *hclsyntax.TupleConsExpr:
		parts := make([]string, len(x.Exprs))
		for i, a := range x.Exprs {
			parts[i] = typeName(a, depth+1)
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case *hclsyntax.ObjectConsExpr:
		var parts []string
		for _, item := range x.Items {
			key := hcl.ExprAsKeyword(item.KeyExpr)
			if key == "" {
				key = literalValue(item.KeyExpr)
			}
			if !validIdent(key) {
				return unknown
			}
			parts = append(parts, key+" = "+typeName(item.ValueExpr, depth+1))
		}
		return "{ " + strings.Join(parts, ", ") + " }"
	}
	return unknown
}

// allRefs are the references of every expression in a body.
func allRefs(b hcl.Body) []string {
	var refs []string
	if sb, ok := b.(*hclsyntax.Body); ok {
		for _, a := range sb.Attributes {
			refs = append(refs, deepRefs(a.Expr)...)
		}
		for _, nb := range sb.Blocks {
			refs = append(refs, allRefs(nb.Body)...)
		}
		return refs
	}
	attrs, _ := b.JustAttributes()
	for _, a := range attrs {
		refs = append(refs, deepRefs(a.Expr)...)
	}
	return refs
}

// deepRefs is exprRefs that keeps the output of a module reference and the
// name of a data source: "type.name", "data.type.name", "var.x", "local.x" and
// "module.m.output".
func deepRefs(e hcl.Expression) []string {
	var refs []string
	for _, tr := range e.Variables() {
		parts := []string{tr.RootName()}
		for _, step := range tr[1:] {
			if a, ok := step.(hcl.TraverseAttr); ok {
				parts = append(parts, a.Name)
			}
		}
		n := 2
		if parts[0] == "module" || parts[0] == "data" {
			n = 3
		}
		if len(parts) >= n {
			refs = append(refs, strings.Join(parts[:n], "."))
		}
	}
	return refs
}

// instance is one module as a root calls it.
type instance struct {
	prefix   string
	mod      *module
	parent   *instance
	name     string // the call's name in the parent
	children map[string]*instance
	memo     map[string][]string // reference -> resource addresses
}

// resolve returns the addresses of the resources a reference leads to. The memo
// is set before recursing, so a cycle of locals ends.
func (in *instance) resolve(ref string) []string {
	if out, ok := in.memo[ref]; ok {
		return out
	}
	in.memo[ref] = nil
	var out []string
	follow := func(at *instance, refs []string) {
		for _, r := range refs {
			out = append(out, at.resolve(r)...)
		}
	}
	kind, rest, _ := strings.Cut(ref, ".")
	switch kind {
	case "local":
		follow(in, in.mod.locals[rest])
	case "var":
		if in.parent != nil {
			follow(in.parent, in.parent.mod.calls[in.name].args[rest])
		}
	case "module":
		name, output, _ := strings.Cut(rest, ".")
		if c := in.children[name]; c != nil {
			follow(c, c.mod.outputs[output])
		}
	case "data":
		follow(in, in.mod.data[ref])
	default:
		if _, ok := in.mod.resources[ref]; ok {
			out = []string{in.prefix + ref}
		}
	}
	slices.Sort(out)
	out = slices.Compact(out)
	in.memo[ref] = out
	return out
}

var versionFileNames = []string{".terraform-version", ".opentofu-version"}

var exactVersionRE = regexp.MustCompile(`^[0-9][0-9A-Za-z.+-]{0,63}$`)

func (h *reader) root(dir string) *Root {
	top := h.module(dir)
	r := &Root{Dir: dir, Backend: top.backend, Variables: top.variables, Referrers: map[string][]string{}}
	r.Engine = append(r.Engine, top.engine...)
	for _, name := range versionFileNames {
		rel := path.Join(dir, name)
		b, ok := h.file(rel, 256)
		if !ok { // one at the top of the repository covers every root
			rel = name
			b, ok = h.file(rel, 256)
		}
		if v := strings.TrimSpace(string(b)); ok && exactVersionRE.MatchString(v) {
			r.Engine = append(r.Engine, Engine{Value: v, File: rel})
		}
	}
	for _, rel := range h.list(dir) {
		if strings.HasSuffix(rel, ".tfvars") || strings.HasSuffix(rel, ".tfvars.json") {
			r.VarFiles = append(r.VarFiles, rel)
		}
	}

	constraints := map[string][]string{} // by provider source
	seenDir := map[string]bool{}
	var instances []*instance
	count := 0
	var walk func(dir string, in *instance, stack []string)
	walk = func(dir string, in *instance, stack []string) {
		instances = append(instances, in)
		if !seenDir[dir] {
			seenDir[dir] = true
			for _, q := range in.mod.required {
				list := constraints[q.source]
				if q.constraint != "" && !slices.Contains(list, q.constraint) {
					list = append(list, q.constraint)
				}
				constraints[q.source] = list
			}
		}
		for _, name := range sortedNames(in.mod.calls) {
			c := in.mod.calls[name]
			if !isLocalSource(c.source) {
				r.External = append(r.External, in.prefix+"module."+name)
				continue
			}
			target := path.Join(dir, c.source)
			if count++; count > maxInstances || len(stack) >= maxModuleDepth || contains(stack, target) ||
				target == ".." || strings.HasPrefix(target, "../") {
				continue
			}
			child := &instance{
				prefix: in.prefix + "module." + name + ".", mod: h.module(target), parent: in, name: name,
				children: map[string]*instance{}, memo: map[string][]string{},
			}
			in.children[name] = child
			walk(target, child, append(stack[:len(stack):len(stack)], target))
		}
	}
	walk(dir, &instance{mod: top, children: map[string]*instance{}, memo: map[string][]string{}}, []string{dir})

	refer := func(from string, at *instance, refs []string) {
		for _, ref := range refs {
			for _, to := range at.resolve(ref) {
				if to != from && !slices.Contains(r.Referrers[to], from) {
					r.Referrers[to] = append(r.Referrers[to], from)
				}
			}
		}
	}
	for _, in := range instances {
		for _, name := range sortedNames(in.mod.resources) {
			refer(in.prefix+name, in, in.mod.resources[name])
		}
		for _, name := range sortedNames(in.mod.calls) {
			if c := in.mod.calls[name]; !isLocalSource(c.source) {
				for _, arg := range sortedNames(c.args) {
					refer(in.prefix+"module."+name, in, c.args[arg])
				}
			}
		}
	}
	for _, list := range r.Referrers {
		slices.Sort(list)
	}
	slices.Sort(r.External)
	h.providers(r, constraints)
	return r
}

// providers joins the requirements with the versions the lock file holds.
func (h *reader) providers(r *Root, constraints map[string][]string) {
	locked := map[string]string{}
	rel := path.Join(r.Dir, ".terraform.lock.hcl")
	if src, ok := h.file(rel, maxConfigBytes); ok {
		f, diags := hclsyntax.ParseConfig(src, rel, hcl.InitialPos)
		if !diags.HasErrors() {
			r.LockFile = rel
			content, _, _ := f.Body.PartialContent(&hcl.BodySchema{
				Blocks: []hcl.BlockHeaderSchema{{Type: "provider", LabelNames: []string{"source"}}},
			})
			for _, b := range content.Blocks {
				attrs, _ := b.Body.JustAttributes()
				v := literalExpr(attrs["version"])
				if sourceRE.MatchString(b.Labels[0]) && exactVersionRE.MatchString(v) {
					source := providerSource(b.Labels[0])
					locked[source] = v
					if _, ok := constraints[source]; !ok {
						constraints[source] = nil
					}
				}
			}
		}
	}
	for _, source := range sortedNames(constraints) {
		list := constraints[source]
		slices.Sort(list)
		r.Providers = append(r.Providers, Provider{Source: source, Constraints: list, Locked: locked[source]})
	}
}

func sortedNames[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}
