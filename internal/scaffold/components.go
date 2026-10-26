package scaffold

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strconv"
	"strings"
)

// ResolveComponents combines family presets with an explicit author selection.
// The provider, public contract, safe lifecycle and consumer harness are the
// framework foundation. Business HTTP, database and command examples are optional.
func ResolveComponents(family PackageFamily, requested []string, explicit bool) ([]string, error) {
	selected := []string{}
	if !explicit {
		switch family {
		case FamilyFramework, FamilyDomain, FamilyAdmin:
			selected = []string{"commands", "database", "http"}
		case FamilyAPI:
			selected = []string{"commands", "http"}
		case FamilyTool:
			selected = []string{"commands"}
		case FamilyAdapter, FamilyLibrary:
		default:
			return nil, fmt.Errorf("unknown family %q", family)
		}
	} else {
		seen := map[string]bool{}
		for _, raw := range requested {
			value := strings.ToLower(strings.TrimSpace(raw))
			switch value {
			case "commands", "database", "http":
			default:
				return nil, fmt.Errorf("unknown component %q; choose commands, database or http", raw)
			}
			seen[value] = true
		}
		for value := range seen {
			selected = append(selected, value)
		}
		sort.Strings(selected)
	}
	if family == FamilyLibrary && len(selected) > 0 {
		return nil, errors.New("plain libraries cannot include Goravel components")
	}
	return selected, nil
}
func ParseComponents(value string) ([]string, error) {
	if strings.EqualFold(strings.TrimSpace(value), "none") {
		return []string{}, nil
	}
	return ResolveComponents(FamilyFramework, strings.Split(value, ","), true)
}
func hasComponent(result Result, name string) bool {
	// Legacy direct collect tests omit the field; Generate always supplies it.
	if result.Components == nil {
		return true
	}
	for _, value := range result.Components {
		if value == name {
			return true
		}
	}
	return false
}
func setFeatureMetadata(data []byte, result Result) ([]byte, error) {
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "metadata.go", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	values := map[string]string{"WithExample": strconv.FormatBool(result.WithExample), "AllowSourceOwnership": strconv.FormatBool(result.AllowSourceOwnership), "WithHTTP": strconv.FormatBool(hasComponent(result, "http")), "WithDatabase": strconv.FormatBool(hasComponent(result, "database")), "WithCommands": strconv.FormatBool(hasComponent(result, "commands")), "Family": strconv.Quote(string(result.Family)), "Delivery": strconv.Quote(string(result.Delivery))}
	ast.Inspect(file, func(node ast.Node) bool {
		decl, ok := node.(*ast.ValueSpec)
		if !ok || len(decl.Names) != len(decl.Values) {
			return true
		}
		for i, name := range decl.Names {
			if name.Name == "Migrations" && !hasComponent(result, "database") {
				decl.Values[i] = &ast.CompositeLit{Type: &ast.ArrayType{Elt: ast.NewIdent("Migration")}}
			}
			if value, ok := values[name.Name]; ok {
				expr, parseErr := parser.ParseExpr(value)
				if parseErr == nil {
					decl.Values[i] = expr
				}
			}
		}
		return true
	})
	var out bytes.Buffer
	if err := format.Node(&out, fs, file); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
func profileExcludes(name string, result Result) bool {
	if !hasComponent(result, "database") {
		for _, prefix := range []string{"database/", "internal/testapp/", "core/models/", "core/actions/", "core/queries/", "workbench/app/models/"} {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
	}
	if !hasComponent(result, "http") && (strings.HasPrefix(name, "routes/") || strings.HasPrefix(name, "core/http/")) {
		return true
	}
	if !hasComponent(result, "commands") && (name == "core/console/commands/skeleton_greet.go" || name == "core/console/commands/skeleton_greet_test.go") {
		return true
	}
	// Profile-specific consumer coverage replaces the all-features harness.
	full := hasComponent(result, "database") && hasComponent(result, "http") && hasComponent(result, "commands")
	if !full && (name == "workbench/published_migration_test.go" || name == "workbench/published_migration_copy_test.go") {
		return true
	}
	// Skeleton-only maintenance workflows must never enter generated repositories.
	return name == ".github/release-request.json" || name == ".github/workflows/skeleton-self-hosted.yml" || name == ".github/workflows/offline-verification-environment.yml"
}

func applyProfile(root *os.Root, config *manifest, files []file, result Result) ([]file, error) {
	out := make([]file, 0, len(files))
	full := hasComponent(result, "database") && hasComponent(result, "http") && hasComponent(result, "commands")
	for _, item := range files {
		if profileExcludes(item.source, result) {
			config.Cleanup = append(config.Cleanup, item.source)
			continue
		}
		var err error
		switch item.source {
		case "go.mod", "go.sum":
			item.data, err = profileDependencies(root, item.source, item.data, result)
		case "core/providers/skeleton_service_provider.go":
			item.data, err = profileProvider(item.data, result)
		case "internal/metadata/metadata.go":
			item.data, err = setFeatureMetadata(item.data, result)
		case "package.gorazana.json":
			var declaration map[string]any
			if err = json.Unmarshal(item.data, &declaration); err == nil {
				declaration["components"] = componentDeclaration(result)
				declaration["source_ownership"] = map[string]any{"strategy": "local-module", "enabled": result.AllowSourceOwnership, "default": result.Delivery == DeliveryApplicationOwned, "automatic_overwrite": false}
				item.data, err = json.MarshalIndent(declaration, "", "  ")
				item.data = append(item.data, '\n')
			}
		case "workbench/config/skeleton.go":
			if !hasComponent(result, "http") {
				item.data = []byte(strings.ReplaceAll(string(item.data), "_ROUTES_ENABLED\", true)", "_ROUTES_ENABLED\", false)"))
			}
		case "workbench/bootstrap/migrations.go":
			if !hasComponent(result, "database") {
				item.data = []byte("package bootstrap\n\nimport \"github.com/goravel/framework/contracts/database/schema\"\n\nfunc Migrations() []schema.Migration {return []schema.Migration{}}\nfunc registerOptionalPackageMigration() {}\n")
			}
		case "workbench/workbench_test.go":
			if !full {
				item.data, err = blueprint(root, "internal/scaffold/templates/selected_workbench_test.go.tmpl", config.Source, result)
			}
		case "README.package.md":
			if !full || result.Delivery != DeliveryHybrid {
				item.data, err = blueprint(root, "internal/scaffold/templates/selected_README.md.tmpl", config.Source, result)
			}
		}
		if err != nil {
			return nil, fmt.Errorf("apply profile to %s: %w", item.name, err)
		}
		if strings.HasSuffix(item.name, ".go") {
			item.data, err = format.Source(item.data)
			if err != nil {
				return nil, fmt.Errorf("format generated %s: %w", item.name, err)
			}
		}
		out = append(out, item)
	}
	return out, nil
}
func blueprint(root *os.Root, name string, source identity, result Result) ([]byte, error) {
	if _, err := inspectSource(root, name); err != nil {
		return nil, err
	}
	data, err := root.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return []byte(transform(string(data), source, result)), nil
}
func componentDeclaration(result Result) map[string]any {
	declaration := map[string]any{}
	selected := selectedPublish(result.PublishGroups)
	for _, name := range []string{"provider", "config", "stubs", "migrations"} {
		included := name != "migrations" || hasComponent(result, "database")
		mode := "embedded"
		if !included {
			mode = "disabled"
		}
		declaration[name] = map[string]any{"mode": mode, "publishable": included && selected[name]}
	}
	for _, name := range []string{"http", "database", "commands"} {
		declaration[name] = map[string]any{"included": hasComponent(result, name)}
	}
	declaration["frontend"] = map[string]any{"included": false, "extension_point": "resources/frontend"}
	return declaration
}
func profileProvider(data []byte, result Result) ([]byte, error) {
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "provider.go", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	// Remove only the package route import when that component is absent.
	if !hasComponent(result, "http") {
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.IMPORT {
				continue
			}
			specs := gen.Specs[:0]
			for _, spec := range gen.Specs {
				value := spec.(*ast.ImportSpec)
				importPath, _ := strconv.Unquote(value.Path.Value)
				if importPath != result.Module+"/routes" {
					specs = append(specs, spec)
				}
			}
			gen.Specs = specs
		}
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fn.Name.Name == "Boot" {
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				block, ok := node.(*ast.BlockStmt)
				if !ok {
					return true
				}
				kept := block.List[:0]
				for _, statement := range block.List {
					if condition, ok := statement.(*ast.IfStmt); ok {
						if selector, ok := condition.Cond.(*ast.SelectorExpr); ok && selector.Sel.Name == "RoutesEnabled" && !hasComponent(result, "http") {
							continue
						}
					}
					kept = append(kept, statement)
				}
				block.List = kept
				return true
			})
			if !hasComponent(result, "commands") {
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					literal, ok := node.(*ast.CompositeLit)
					if !ok {
						return true
					}
					kept := literal.Elts[:0]
					for _, element := range literal.Elts {
						if call, ok := element.(*ast.CallExpr); ok {
							if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "NewGreet" {
								continue
							}
						}
						kept = append(kept, element)
					}
					literal.Elts = kept
					return true
				})
			}
		}
		if fn.Name.Name == "Relationship" {
			dependencies := []string{"goravel.config"}
			seen := map[string]bool{"config": true}
			if hasComponent(result, "http") {
				dependencies = append(dependencies, "goravel.route")
				seen["route"] = true
			}
			for _, name := range result.Native {
				if !seen[name] {
					dependencies = append(dependencies, "goravel."+name)
					seen[name] = true
				}
			}
			sort.Strings(dependencies)
			quoted := []string{}
			for _, name := range dependencies {
				quoted = append(quoted, strconv.Quote(name))
			}
			parsed, err := parser.ParseFile(token.NewFileSet(), "body.go", "package providers\nfunc temporary(){return binding.Relationship{Bindings:[]string{packagecontainer.Binding},Dependencies:[]string{"+strings.Join(quoted, ",")+"}}}", 0)
			if err != nil {
				return nil, err
			}
			fn.Body = parsed.Decls[0].(*ast.FuncDecl).Body
		}
	}
	var out bytes.Buffer
	if err := format.Node(&out, fs, file); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
