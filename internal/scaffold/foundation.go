package scaffold

import (
	"bytes"
	"encoding/json"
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

// applyFoundation keeps native package lifecycle infrastructure while replacing
// the example domain with validated, lifecycle-only configuration and a provider.
func applyFoundation(root *os.Root, config *manifest, files []file, result Result) ([]file, error) {
	replacements := map[string]string{
		"package.go":                         "package.go.tmpl",
		"skeleton_service_provider.go":       "provider.go.tmpl",
		"config/options.go":                  "options.go.tmpl",
		"config/skeleton.go.stub":            "config.go.stub.tmpl",
		"resources/publish/provider.go.stub": "provider.go.stub.tmpl",
		"workbench/bootstrap/providers.go":   "workbench_providers.go.tmpl",
		"workbench/routes/web.go":            "workbench_routes.go.tmpl",
		"workbench/config/skeleton.go":       "workbench_config.go.tmpl",
		"workbench/workbench_test.go":        "workbench_test.go.tmpl",
		"workbench/README.md":                "workbench_README.md.tmpl",
		"README.package.md":                  "README.md.tmpl",
		"docs/CONFIGURATION.md":              "CONFIGURATION.md.tmpl",
	}
	out := make([]file, 0, len(files)+1)
	for _, item := range files {
		if foundationExcludes(item.source) {
			config.Cleanup = append(config.Cleanup, item.source)
			continue
		}
		var err error
		if template, ok := replacements[item.source]; ok {
			item.data, err = blueprint(root, "internal/scaffold/templates/foundation/"+template, config.Source, result)
		}
		if err != nil {
			return nil, err
		}
		switch item.source {
		case "skeleton_service_provider.go":
			item.data, err = foundationProvider(item.data, result)
		case "internal/metadata/metadata.go":
			item.data, err = foundationMetadata(item.data)
		case "package.gorazana.json":
			var declaration map[string]any
			if err = json.Unmarshal(item.data, &declaration); err == nil {
				declaration["with_example"] = false
				components := componentDeclaration(result)
				components["stubs"] = map[string]any{"mode": "disabled", "publishable": false}
				declaration["components"] = components
				item.data, err = json.MarshalIndent(declaration, "", "  ")
				item.data = append(item.data, '\n')
			}
		case "workbench/.env.example":
			lines := []string{}
			for _, line := range strings.Split(string(item.data), "\n") {
				if !strings.HasPrefix(line, strings.ToUpper(result.Package)+"_GREETING=") {
					lines = append(lines, line)
				}
			}
			item.data = []byte(strings.Join(lines, "\n"))
		}
		if err != nil {
			return nil, fmt.Errorf("foundation %s: %w", item.name, err)
		}
		if strings.HasSuffix(item.name, ".go") {
			item.data, err = format.Source(item.data)
			if err != nil {
				return nil, fmt.Errorf("format foundation %s: %w", item.name, err)
			}
		}
		out = append(out, item)
	}
	const testSource = "internal/scaffold/templates/foundation/foundation_test.go.tmpl"
	data, err := blueprint(root, testSource, config.Source, result)
	if err != nil {
		return nil, err
	}
	data, err = format.Source(data)
	if err != nil {
		return nil, err
	}
	info, err := inspectSource(root, testSource)
	if err != nil {
		return nil, err
	}
	out = append(out, file{name: "foundation_test.go", source: testSource, sourceInfo: info, data: data, mode: 0o644})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, nil
}

func foundationExcludes(name string) bool {
	if name == "tests/unit/distribution_test.go" {
		return false
	}
	for _, prefix := range []string{"contracts/", "facades/", "core/providers/", "core/services/", "core/models/", "core/actions/", "core/queries/", "core/http/", "database/", "routes/", "resources/stubs/", "internal/container/", "internal/resources/", "internal/testapp/", "tests/unit/", "tests/feature/", "workbench/app/"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	if strings.HasPrefix(name, "workbench/published_migration") || name == "resources/embed.go" || name == "resources/embed_test.go" {
		return true
	}
	if strings.HasSuffix(name, "_test.go") {
		for _, prefix := range []string{"config/", "internal/installation/", "core/console/commands/"} {
			if strings.HasPrefix(name, prefix) {
				return true
			}
		}
	}
	return false
}

func foundationProvider(data []byte, result Result) ([]byte, error) {
	fs := token.NewFileSet()
	parsed, err := parser.ParseFile(fs, "provider.go", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	dependencies := []string{"goravel.config"}
	for _, name := range result.Native {
		if name != "config" {
			dependencies = append(dependencies, "goravel."+name)
		}
	}
	sort.Strings(dependencies)
	ast.Inspect(parsed, func(node ast.Node) bool {
		fn, ok := node.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "Relationship" {
			return true
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			field, ok := node.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			key, ok := field.Key.(*ast.Ident)
			if !ok || key.Name != "Dependencies" {
				return true
			}
			literal := &ast.CompositeLit{Type: &ast.ArrayType{Elt: ast.NewIdent("string")}}
			for _, dependency := range dependencies {
				literal.Elts = append(literal.Elts, &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote(dependency)})
			}
			field.Value = literal
			return false
		})
		return false
	})
	var out bytes.Buffer
	if err := format.Node(&out, fs, parsed); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func foundationMetadata(data []byte) ([]byte, error) {
	fs := token.NewFileSet()
	parsed, err := parser.ParseFile(fs, "metadata.go", data, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	ast.Inspect(parsed, func(node ast.Node) bool {
		value, ok := node.(*ast.ValueSpec)
		if !ok || len(value.Names) != len(value.Values) {
			return true
		}
		for i, name := range value.Names {
			switch name.Name {
			case "Stubs", "Migrations":
				if literal, ok := value.Values[i].(*ast.CompositeLit); ok {
					literal.Elts = nil
				}
			case "WithExample", "WithHTTP", "WithDatabase", "WithCommands", "WithMigrations", "PublishStubs", "PublishMigrations":
				value.Values[i] = ast.NewIdent("false")
			case "MigrationType", "MigrationFile":
				value.Values[i] = &ast.BasicLit{Kind: token.STRING, Value: strconv.Quote("")}
			}
		}
		return true
	})
	var out bytes.Buffer
	if err := format.Node(&out, fs, parsed); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
