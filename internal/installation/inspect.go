package installation

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

type source struct {
	name string
	data []byte
	file *ast.File
	fset *token.FileSet
	mode fs.FileMode
}

type location struct {
	source    source
	helper    string
	inline    bool
	legacy    bool
	list      *ast.CompositeLit
	choices   []registration
	selected  int
	embedding providerEmbedding
}

type registration struct {
	path     string
	alias    string
	typeName string
	present  bool
}

func (r registration) expression() string { return "&" + r.alias + "." + r.typeName + "{}" }
func (r registration) importSpec() string { return r.alias + " " + r.path }

type plan struct {
	modern     bool
	provider   location
	migrations []location
	files      []source
}

func (h Host) inspect(withMigrations, uninstall bool) (plan, error) {
	var p plan
	if h.root == "" || h.Module == "" {
		return p, fmt.Errorf("cannot determine the consuming application; run package:install from its source root")
	}
	if err := h.validateResources(); err != nil {
		return p, err
	}
	paths := []string{h.ConfigFile, h.ProviderFile, h.StubDirectory, h.bootstrap, h.legacy, filepath.Join(h.root, "go.mod")}
	for _, migration := range h.Migrations {
		paths = append(paths, migration.File)
	}
	for _, name := range paths {
		if err := h.checkPath(name); err != nil {
			return p, err
		}
	}
	data, err := os.ReadFile(filepath.Join(h.root, "go.mod"))
	if err != nil {
		return p, fmt.Errorf("read application go.mod (run from the application source root): %w", err)
	}
	module, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return p, fmt.Errorf("parse application go.mod: %w", err)
	}
	if module.Module == nil || module.Module.Mod.Path != h.Module {
		return p, fmt.Errorf("application go.mod must declare module %q; check --main-path and the current directory", h.Module)
	}

	app, err := readSource(filepath.Join(h.bootstrap, "app.go"))
	if err != nil {
		return p, err
	}
	providers, err := readSource(filepath.Join(h.bootstrap, "providers.go"))
	if err != nil {
		return p, err
	}
	migrations, err := readSource(filepath.Join(h.bootstrap, "migrations.go"))
	if err != nil {
		return p, err
	}
	legacy, err := readSource(h.legacy)
	if err != nil {
		return p, err
	}
	if _, err := readSource(h.ConfigFile); err != nil {
		return p, err
	}
	publishedProvider, err := publishedType(h.ProviderFile, "providers", metadata.Provider)
	if err != nil {
		return p, err
	}
	publishedMigrations := make([]bool, len(h.Migrations))
	anyPublished := false
	for i, migration := range h.Migrations {
		publishedMigrations[i], err = publishedType(migration.File, "migrations", migration.Type)
		if err != nil {
			return p, err
		}
		anyPublished = anyPublished || publishedMigrations[i]
	}
	var migrationLocation location

	p.modern = hasSetup(app.file)
	if p.modern {
		if importName(app.file, "github.com/goravel/framework/foundation") != "foundation" {
			return p, fmt.Errorf("%s: native setup requires the framework foundation import named foundation", app.name)
		}
		p.provider, err = modernLocation(app, providers, "Providers")
		if err != nil {
			return p, err
		}
		migrationLocation, err = modernLocation(app, migrations, "Migrations")
		if err != nil {
			return p, err
		}
		p.files = []source{app, providers, migrations}
	} else {
		if legacy.file == nil {
			return p, fmt.Errorf("unsupported Goravel layout: expected native foundation.Setup() in %s or a provider list in %s", app.name, legacy.name)
		}
		list := legacyProviders(legacy.file)
		if list == nil {
			return p, fmt.Errorf("%s: expected config.Add(\"app\", ...) with a providers slice; native legacy registration cannot find it", legacy.name)
		}
		p.provider = location{source: legacy, legacy: true, list: list}
		p.files = []source{legacy}
		if !uninstall && (withMigrations && len(h.Migrations) > 0 || anyPublished) {
			return p, fmt.Errorf("migration registration requires modern Goravel foundation.Setup() bootstrap wiring")
		}
	}
	selectedProvider := 0
	if publishedProvider {
		selectedProvider = 1
	}
	p.provider.choices = []registration{
		{path: metadata.Module, alias: metadata.Name, typeName: "ServiceProvider"},
		{path: h.providerImport, alias: metadata.Name + "providers", typeName: metadata.Provider},
	}
	p.provider.selected = selectedProvider
	if publishedProvider {
		p.provider.embedding, err = inspectProviderEmbedding(h.ProviderFile)
		if err != nil {
			return p, err
		}
	}
	if err := resolveAliases(&p.provider); err != nil {
		return p, err
	}
	if p.modern {
		for i, migration := range h.Migrations {
			loc := migrationLocation
			loc.choices = []registration{
				{path: metadata.Module + "/database/migrations", alias: metadata.Name + "migrations", typeName: migration.Type},
				{path: h.migrationImport, alias: metadata.Name + "hostmigrations", typeName: migration.Type},
			}
			loc.selected = -1
			if withMigrations {
				loc.selected = 0
			}
			if publishedMigrations[i] {
				loc.selected = 1
			}
			if err := resolveAliases(&loc); err != nil {
				return p, err
			}
			p.migrations = append(p.migrations, loc)
		}
	}
	return p, nil
}

func (h Host) checkPath(name string) error {
	rel, err := filepath.Rel(h.root, name)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("publication and setup paths must remain inside the application source root: %s", name)
	}
	current := h.root
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("inspect application path %s: %w", current, err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("setup cannot write through a symbolic link: %s", current)
		}
	}
	return nil
}

func readSource(name string) (source, error) {
	s := source{name: name, mode: 0o644}
	info, err := os.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, fmt.Errorf("inspect %s: %w", name, err)
	}
	if !info.Mode().IsRegular() {
		return s, fmt.Errorf("expected a regular source file: %s", name)
	}
	s.mode = info.Mode().Perm()
	s.data, err = os.ReadFile(name)
	if err != nil {
		return s, fmt.Errorf("read %s: %w", name, err)
	}
	s.fset = token.NewFileSet()
	s.file, err = parser.ParseFile(s.fset, name, s.data, parser.AllErrors|parser.ParseComments)
	if err != nil {
		return s, fmt.Errorf("parse %s: %w", name, err)
	}
	return s, nil
}

func publishedType(name, packageName, typeName string) (bool, error) {
	s, err := readSource(name)
	if err != nil || s.file == nil {
		return false, err
	}
	if s.file.Name.Name != packageName {
		return false, fmt.Errorf("%s must declare package %s", name, packageName)
	}
	for _, decl := range s.file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if typ, ok := spec.(*ast.TypeSpec); ok && typ.Name.Name == typeName {
				return true, nil
			}
		}
	}
	return false, fmt.Errorf("%s must declare the exported Go type %s", name, typeName)
}

func hasSetup(file *ast.File) bool {
	return bootChain(file) != nil
}

func bootChain(file *ast.File) *ast.CallExpr {
	if file == nil {
		return nil
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Boot" || fn.Recv != nil || fn.Body == nil {
			continue
		}
		for _, stmt := range fn.Body.List {
			var expression ast.Expr
			switch stmt := stmt.(type) {
			case *ast.ExprStmt:
				expression = stmt.X
			case *ast.ReturnStmt:
				if len(stmt.Results) == 1 {
					expression = stmt.Results[0]
				}
			}
			call, ok := expression.(*ast.CallExpr)
			if !ok {
				continue
			}
			for current := call; current != nil; {
				selector, ok := current.Fun.(*ast.SelectorExpr)
				if !ok {
					break
				}
				if ident, ok := selector.X.(*ast.Ident); ok && ident.Name == "foundation" && selector.Sel.Name == "Setup" {
					return call
				}
				current, _ = selector.X.(*ast.CallExpr)
			}
		}
	}
	return nil
}

func modernLocation(app, helper source, name string) (location, error) {
	result := location{source: helper, helper: name, selected: -1}
	var calls []*ast.CallExpr
	for call := bootChain(app.file); call != nil; {
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			break
		}
		if selector.Sel.Name == "With"+name {
			calls = append(calls, call)
		}
		call, _ = selector.X.(*ast.CallExpr)
	}
	if len(calls) == 0 && helper.file == nil {
		return result, nil
	}
	if len(calls) != 1 || len(calls[0].Args) != 1 {
		return result, fmt.Errorf("%s: expected one native With%s call matching its helper file", app.name, name)
	}
	if helper.file != nil {
		arg, ok := calls[0].Args[0].(*ast.Ident)
		if !ok || arg.Name != name {
			return result, fmt.Errorf("%s: With%s must reference %s when %s exists", app.name, name, name, helper.name)
		}
		for _, decl := range helper.file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == name {
				result.list = returnedSlice(fn.Body)
			}
		}
	} else {
		fn, ok := calls[0].Args[0].(*ast.FuncLit)
		if !ok {
			return result, fmt.Errorf("%s: With%s needs its standard helper or an inline function returning a slice literal", app.name, name)
		}
		result.source, result.inline = app, true
		result.list = returnedSlice(fn.Body)
	}
	if result.list == nil {
		return result, fmt.Errorf("%s: %s must directly return a slice literal for native registration", result.source.name, name)
	}
	return result, nil
}

func returnedSlice(body *ast.BlockStmt) *ast.CompositeLit {
	if body == nil {
		return nil
	}
	for _, stmt := range body.List {
		if ret, ok := stmt.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
			if list, ok := ret.Results[0].(*ast.CompositeLit); ok {
				if _, ok := list.Type.(*ast.ArrayType); ok {
					return list
				}
			}
		}
	}
	return nil
}

func legacyProviders(file *ast.File) *ast.CompositeLit {
	var found *ast.CompositeLit
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 2 {
			return true
		}
		selector, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || selector.Sel.Name != "Add" {
			return true
		}
		ident, ok := selector.X.(*ast.Ident)
		if !ok || ident.Name != "config" {
			return true
		}
		name, ok := call.Args[0].(*ast.BasicLit)
		if !ok || name.Value != `"app"` {
			return true
		}
		object, ok := call.Args[1].(*ast.CompositeLit)
		if !ok {
			return true
		}
		for _, elt := range object.Elts {
			pair, ok := elt.(*ast.KeyValueExpr)
			if !ok {
				continue
			}
			key, ok := pair.Key.(*ast.BasicLit)
			if !ok || key.Value != `"providers"` {
				continue
			}
			found, _ = pair.Value.(*ast.CompositeLit)
		}
		return true
	})
	return found
}

func importName(file *ast.File, importPath string) string {
	if file == nil {
		return ""
	}
	for _, spec := range file.Imports {
		name, _ := strconv.Unquote(spec.Path.Value)
		if name != importPath {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name
		}
		if name == metadata.Module {
			return metadata.Name
		}
		return path.Base(name)
	}
	return ""
}

func resolveAliases(loc *location) error {
	if loc.source.file == nil {
		return nil
	}
	aliases := make(map[string]string)
	for _, spec := range loc.source.file.Imports {
		importPath, _ := strconv.Unquote(spec.Path.Value)
		alias := importName(loc.source.file, importPath)
		if alias != "_" && alias != "." {
			if previous, ok := aliases[alias]; ok {
				return fmt.Errorf("%s: import alias %s is shared by %s and %s", loc.source.name, alias, previous, importPath)
			}
			aliases[alias] = importPath
		}
	}
	managed := make(map[string]bool)
	for _, choice := range loc.choices {
		managed[choice.path] = true
	}
	for i := range loc.choices {
		r := &loc.choices[i]
		r.present = false
		if existing := importName(loc.source.file, r.path); existing != "" {
			if existing == "." || existing == "_" {
				return fmt.Errorf("%s: %s needs a named import, not %q", loc.source.name, r.path, existing)
			}
			r.alias, r.present = existing, true
		}
		if other, ok := aliases[r.alias]; ok && other != r.path {
			if !managed[other] {
				return fmt.Errorf("%s: import alias %s is already used by %s; choose a distinct alias before installing", loc.source.name, r.alias, other)
			}
			// Multiple declared migrations can retain both bundled and published
			// imports. Preserve existing aliases and allocate a distinct new one.
			preferred := r.alias
			for suffix := 2; aliases[r.alias] != "" && aliases[r.alias] != r.path; suffix++ {
				r.alias = preferred + strconv.Itoa(suffix)
			}
		}
		aliases[r.alias] = r.path
		shadowed := false
		ast.Inspect(loc.source.file, func(node ast.Node) bool {
			if ident, ok := node.(*ast.Ident); ok && ident.Name == r.alias && ident.Obj != nil && ident.Obj.Kind != ast.Pkg {
				shadowed = true
			}
			return true
		})
		if shadowed {
			return fmt.Errorf("%s: identifier %s conflicts with the package import alias", loc.source.name, r.alias)
		}
	}
	return nil
}
