package installation

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strconv"

	"github.com/dave/dst"
	"github.com/dave/dst/decorator"
	"github.com/goravel/framework/packages/match"
	"github.com/goravel/framework/packages/modify"

	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

type providerEmbedding uint8

const (
	noProviderEmbedding providerEmbedding = iota
	valueProviderEmbedding
	pointerProviderEmbedding
)

// A published provider can receive a root initializer only when the source
// declares the same embedded type that the package's published stub uses.
func inspectProviderEmbedding(filename string) (providerEmbedding, error) {
	s, err := readSource(filename)
	if err != nil || s.file == nil {
		return noProviderEmbedding, err
	}
	alias := importName(s.file, metadata.Module)
	if alias == "" || alias == "." || alias == "_" {
		return noProviderEmbedding, nil
	}
	for _, declaration := range s.file.Decls {
		gen, ok := declaration.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			typ, ok := spec.(*ast.TypeSpec)
			if !ok || typ.Name.Name != metadata.Provider {
				continue
			}
			structure, ok := typ.Type.(*ast.StructType)
			if !ok {
				return noProviderEmbedding, nil
			}
			for _, field := range structure.Fields.List {
				if len(field.Names) != 0 {
					continue
				}
				embedded, kind := field.Type, valueProviderEmbedding
				if pointer, ok := embedded.(*ast.StarExpr); ok {
					embedded, kind = pointer.X, pointerProviderEmbedding
				}
				selector, ok := embedded.(*ast.SelectorExpr)
				if !ok || selector.Sel.Name != "ServiceProvider" {
					continue
				}
				if qualifier, ok := selector.X.(*ast.Ident); ok && qualifier.Name == alias {
					return kind, nil
				}
			}
		}
	}
	return noProviderEmbedding, nil
}

type providerInitializer struct {
	index      int
	choice     int
	expression dst.Expr
	literal    *dst.CompositeLit
}

// The native setup API creates missing helpers and imports. For existing
// registrations, rewrite the actual decorated expressions in the staged file:
// reconstructing &Provider{} would discard host callbacks and their comments.
func preserveProviderInitializers(loc location, filename string, uninstall bool) (bool, error) {
	if loc.list == nil {
		return false, nil
	}
	d := decorator.NewDecorator(loc.source.fset)
	file, err := d.DecorateFile(loc.source.file)
	if err != nil {
		return true, fmt.Errorf("preserve provider source: %w", err)
	}
	list, ok := d.Dst.Nodes[loc.list].(*dst.CompositeLit)
	if !ok {
		return true, fmt.Errorf("cannot locate the inspected provider slice in %s", loc.source.name)
	}
	var initializers []providerInitializer
	for index, expression := range list.Elts {
		for choiceIndex, choice := range loc.choices {
			if literal := registeredLiteral(expression, choice); literal != nil {
				initializers = append(initializers, providerInitializer{index, choiceIndex, expression, literal})
				break
			}
		}
	}
	if len(initializers) == 0 {
		return false, nil
	}
	// Preserve a single already-selected initializer byte-for-byte.
	if !uninstall && len(initializers) == 1 && initializers[0].choice == loc.selected {
		return true, nil
	}

	selectedIndex := -1
	var selected dst.Expr
	var selectedKey string
	selectedConfigured := false
	if !uninstall {
		for _, initializer := range initializers {
			candidate, err := convertProviderInitializer(loc, initializer)
			if err != nil {
				return true, err
			}
			configured := providerHasConfiguration(candidate, loc)
			key, err := initializerKey(candidate)
			if err != nil {
				return true, err
			}
			if configured && selectedConfigured && key != selectedKey {
				return true, fmt.Errorf("%s: conflicting configured provider registrations; keep one initializer or reconcile their fields before running package setup", loc.source.name)
			}
			if selected == nil || (configured && !selectedConfigured) {
				selectedIndex, selected = initializer.index, candidate
				selectedKey, selectedConfigured = key, configured
			}
		}
	}

	removed := make(map[int]bool, len(initializers))
	usedAliases := make(map[string]bool)
	for _, initializer := range initializers {
		removed[initializer.index] = true
		dst.Inspect(initializer.expression, func(node dst.Node) bool {
			if selector, ok := node.(*dst.SelectorExpr); ok {
				if qualifier, ok := selector.X.(*dst.Ident); ok {
					usedAliases[qualifier.Name] = true
				}
			}
			return true
		})
	}
	var elements []dst.Expr
	for index, expression := range list.Elts {
		if index == selectedIndex {
			elements = append(elements, selected)
		} else if !removed[index] {
			elements = append(elements, expression)
		}
	}
	list.Elts = elements
	var output bytes.Buffer
	if err := decorator.Fprint(&output, file); err != nil {
		return true, fmt.Errorf("render preserved provider initializer: %w", err)
	}
	if err := os.WriteFile(filename, output.Bytes(), loc.source.mode); err != nil {
		return true, err
	}
	if !uninstall {
		choice := loc.choices[loc.selected]
		if err := modify.GoFile(filename).Find(match.Imports()).Modify(modify.AddImport(choice.path, choice.alias)).Apply(); err != nil {
			return true, err
		}
	}
	// Only imports used by removed/replaced expressions are cleanup candidates.
	// Goravel's modifier keeps each candidate when any application reference
	// remains; blank imports and unrelated imports are never candidates.
	for _, spec := range loc.source.file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		alias := importName(loc.source.file, path)
		if alias == "_" || alias == "." || !usedAliases[alias] {
			continue
		}
		if err := modify.GoFile(filename).Find(match.Imports()).Modify(modify.RemoveImport(path, alias)).Apply(); err != nil {
			return true, err
		}
	}
	return true, nil
}

func registeredLiteral(expression dst.Expr, choice registration) *dst.CompositeLit {
	if !choice.present {
		return nil
	}
	if unary, ok := expression.(*dst.UnaryExpr); ok && unary.Op == token.AND {
		expression = unary.X
	}
	literal, ok := expression.(*dst.CompositeLit)
	if !ok {
		return nil
	}
	selector, ok := literal.Type.(*dst.SelectorExpr)
	if !ok || selector.Sel.Name != choice.typeName {
		return nil
	}
	if qualifier, ok := selector.X.(*dst.Ident); !ok || qualifier.Name != choice.alias {
		return nil
	}
	return literal
}

func convertProviderInitializer(loc location, initializer providerInitializer) (dst.Expr, error) {
	if initializer.choice == loc.selected {
		return dst.Clone(initializer.expression).(dst.Expr), nil
	}
	choice := loc.choices[loc.selected]
	target := &dst.CompositeLit{Type: &dst.SelectorExpr{X: dst.NewIdent(choice.alias), Sel: dst.NewIdent(choice.typeName)}}
	result := &dst.UnaryExpr{Op: token.AND, X: target}
	*result.Decorations() = *dst.Clone(initializer.expression).Decorations()
	if len(initializer.literal.Elts) == 0 && !(loc.selected == 1 && loc.embedding == pointerProviderEmbedding) {
		return result, nil
	}
	if loc.selected == 1 {
		if loc.embedding == noProviderEmbedding {
			return nil, fmt.Errorf("%s: cannot preserve the configured root ServiceProvider: the published %s must directly embed %s.ServiceProvider; move the initializer into the application provider or restore that embedding before retrying", loc.source.name, choice.typeName, loc.choices[0].alias)
		}
		var embedded dst.Expr = dst.Clone(initializer.literal).(*dst.CompositeLit)
		if loc.embedding == pointerProviderEmbedding {
			embedded = &dst.UnaryExpr{Op: token.AND, X: embedded}
		}
		target.Elts = []dst.Expr{&dst.KeyValueExpr{Key: dst.NewIdent("ServiceProvider"), Value: embedded}}
		return result, nil
	}
	// A removed published wrapper can be unwrapped only if its entire
	// initializer is the explicitly typed embedded root provider. Extra fields,
	// function calls, and other custom values need an application-owned decision.
	if len(initializer.literal.Elts) == 1 {
		if pair, ok := initializer.literal.Elts[0].(*dst.KeyValueExpr); ok {
			if key, ok := pair.Key.(*dst.Ident); ok && key.Name == "ServiceProvider" {
				if embedded := registeredLiteral(pair.Value, loc.choices[0]); embedded != nil {
					result.X = dst.Clone(embedded).(*dst.CompositeLit)
					return result, nil
				}
			}
		}
	}
	return nil, fmt.Errorf("%s: cannot preserve the configured published %s when selecting the root ServiceProvider; retain the published provider or explicitly move its configuration into the root initializer before retrying", loc.source.name, loc.choices[initializer.choice].typeName)
}

func providerHasConfiguration(expression dst.Expr, loc location) bool {
	choice := loc.choices[loc.selected]
	choice.present = true // A converted initializer may use a newly added import.
	literal := registeredLiteral(expression, choice)
	if literal == nil || len(literal.Elts) == 0 {
		return false
	}
	if loc.selected == 1 && loc.embedding == valueProviderEmbedding && len(literal.Elts) == 1 {
		if pair, ok := literal.Elts[0].(*dst.KeyValueExpr); ok {
			if key, ok := pair.Key.(*dst.Ident); ok && key.Name == "ServiceProvider" {
				if embedded := registeredLiteral(pair.Value, loc.choices[0]); embedded != nil && len(embedded.Elts) == 0 {
					return false
				}
			}
		}
	}
	return true
}

// Compare the full Go expression, including callback bodies, without source
// positions or comments. Native expression equality does not cover function
// literals, so it cannot safely distinguish these configured registrations.
func initializerKey(expression dst.Expr) (string, error) {
	file := &dst.File{Name: dst.NewIdent("bootstrap"), Decls: []dst.Decl{
		&dst.GenDecl{Tok: token.VAR, Specs: []dst.Spec{
			&dst.ValueSpec{Names: []*dst.Ident{dst.NewIdent("provider")}, Values: []dst.Expr{dst.Clone(expression).(dst.Expr)}},
		}},
	}}
	var rendered bytes.Buffer
	if err := decorator.Fprint(&rendered, file); err != nil {
		return "", fmt.Errorf("compare provider initializers: %w", err)
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), "provider.go", rendered.Bytes(), 0)
	if err != nil {
		return "", fmt.Errorf("compare provider initializers: %w", err)
	}
	value := parsed.Decls[0].(*ast.GenDecl).Specs[0].(*ast.ValueSpec).Values[0]
	var canonical bytes.Buffer
	if err := format.Node(&canonical, token.NewFileSet(), value); err != nil {
		return "", fmt.Errorf("compare provider initializers: %w", err)
	}
	return canonical.String(), nil
}
