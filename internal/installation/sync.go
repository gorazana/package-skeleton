package installation

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"sync"

	"github.com/dave/dst"
	"github.com/goravel/framework/packages/match"
	"github.com/goravel/framework/packages/modify"
	"github.com/goravel/framework/support"
	"github.com/gorazana/package-skeleton/internal/ownership"
)

// Goravel's native setup helpers use process-global configured paths. Serialize
// setup operations and restore those globals before returning to the caller.
var setupMu sync.Mutex

func (h Host) synchronize(withMigrations, uninstall bool) error {
	return h.transform(withMigrations, uninstall, true)
}

func (h Host) transform(withMigrations, uninstall, commit bool) error {
	setupMu.Lock()
	defer setupMu.Unlock()
	p, err := h.inspect(withMigrations, uninstall)
	if err != nil {
		return err
	}

	// Native modifiers may perform several writes. Run them on copies first so
	// parser, matcher, and alias errors cannot partially rewrite the application.
	stage, err := os.MkdirTemp(h.root, "."+"package-setup-")
	if err != nil {
		return fmt.Errorf("prepare package setup: %w", err)
	}
	defer os.RemoveAll(stage)
	stagePath := func(name string) string {
		rel, _ := filepath.Rel(h.root, name)
		return filepath.Join(stage, rel)
	}
	for _, file := range p.files {
		if file.file == nil {
			continue
		}
		name := stagePath(file.name)
		if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(name, file.data, file.mode); err != nil {
			return err
		}
	}

	previousRelative, previousBootstrap := support.RelativePath, support.Config.Paths.Bootstrap
	support.RelativePath = stage
	support.Config.Paths.Bootstrap, _ = filepath.Rel(h.root, h.bootstrap)
	defer func() {
		support.RelativePath = previousRelative
		support.Config.Paths.Bootstrap = previousBootstrap
	}()
	if err := applyLocation(p.provider, stagePath(p.provider.source.name), false, uninstall); err != nil {
		return fmt.Errorf("synchronize provider registration: %w", err)
	}
	for _, planned := range p.migrations {
		// Earlier descriptors can add a shared import or create the native helper.
		// Re-inspect the staged slice and aliases before modifying the next member.
		loc, err := stagedMigration(p, planned, stagePath)
		if err != nil {
			return err
		}
		if err := applyLocation(loc, stagePath(loc.source.name), true, uninstall); err != nil {
			return fmt.Errorf("synchronize migration registration: %w", err)
		}
	}
	if err := verifyStage(p, stagePath, uninstall); err != nil {
		return err
	}
	if !commit {
		return nil
	}

	// All candidate files are valid. Commit them as one recoverable source
	// transaction and compare the original inspected snapshots, not a fresh
	// snapshot that could accidentally bless intervening application edits.
	changes := []ownership.Change{}
	modified := false
	for _, original := range p.files {
		updated, err := os.ReadFile(stagePath(original.name))
		if os.IsNotExist(err) && original.file == nil {
			continue
		}
		if err != nil {
			return err
		}
		if !bytes.Equal(updated, original.data) {
			updated, err = format.Source(updated)
			if err != nil {
				return fmt.Errorf("format setup result %s: %w", original.name, err)
			}
		}
		rel, err := filepath.Rel(h.root, original.name)
		if err != nil {
			return err
		}
		before := ownership.Image{}
		if original.file != nil {
			before = ownership.Image{Exists: true, Data: original.data, Mode: uint32(original.mode.Perm()), Hash: ownership.Digest(original.data)}
		}
		after := ownership.Image{Exists: true, Data: updated, Mode: uint32(original.mode.Perm()), Hash: ownership.Digest(updated)}
		if !sameImage(before, after) {
			modified = true
		}
		changes = append(changes, ownership.Change{Path: filepath.ToSlash(rel), Before: before, After: after})
	}
	if !modified {
		return nil
	}
	return ownership.Apply(h.root, changes)
}

func applyLocation(loc location, filename string, migration, uninstall bool) error {
	if !migration {
		if handled, err := preserveProviderInitializers(loc, filename, uninstall); handled || err != nil {
			return err
		}
	}
	selectedPresent := false
	for i, choice := range loc.choices {
		if !choice.present || registrationCount(loc.list, choice) == 0 {
			continue
		}
		// Native Register/Unregister compare the complete expression. Replacing
		// an already-selected configured literal with &Provider{} would either
		// duplicate it or discard host callbacks. Keep it byte-for-byte.
		if !uninstall && i == loc.selected && registrationCount(loc.list, choice) == 1 {
			selectedPresent = true
			continue
		}
		for _, expression := range registrationExpressions(loc.list, choice) {
			var err error
			switch {
			case loc.legacy:
				err = modify.GoFile(filename).Find(match.ProvidersInConfig()).Modify(modify.Unregister(expression)).Apply()
				if err == nil {
					err = modify.GoFile(filename).Find(match.Imports()).Modify(modify.RemoveImport(choice.path, choice.alias)).Apply()
				}
			case migration:
				err = modify.UnregisterMigration(choice.importSpec(), expression).Apply()
			default:
				err = modify.UnregisterProvider(choice.importSpec(), expression).Apply()
			}
			if err != nil {
				return err
			}
		}
	}
	if uninstall || loc.selected < 0 || selectedPresent {
		return nil
	}
	choice := loc.choices[loc.selected]
	switch {
	case loc.legacy:
		if err := modify.GoFile(filename).FindOrCreate(match.Imports(), func(node dst.Node) error {
			// A valid legacy provider list normally imports foundation already.
			return fmt.Errorf("legacy provider file must have an import block")
		}).Modify(modify.AddImport(choice.path, choice.alias)).Apply(); err != nil {
			return err
		}
		return modify.GoFile(filename).Find(match.ProvidersInConfig()).Modify(modify.Register(choice.expression())).Apply()
	case migration:
		return modify.RegisterMigration(choice.importSpec(), choice.expression()).Apply()
	default:
		return modify.RegisterProvider(choice.importSpec(), choice.expression()).Apply()
	}
}

func registrationExpressions(list *ast.CompositeLit, choice registration) []string {
	if list == nil || !choice.present {
		return nil
	}
	var expressions []string
	for _, original := range list.Elts {
		expression := original
		if unary, ok := expression.(*ast.UnaryExpr); ok {
			expression = unary.X
		}
		literal, ok := expression.(*ast.CompositeLit)
		if !ok {
			continue
		}
		selector, ok := literal.Type.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		alias, ok := selector.X.(*ast.Ident)
		if !ok || alias.Name != choice.alias || selector.Sel.Name != choice.typeName {
			continue
		}
		var out bytes.Buffer
		if err := format.Node(&out, token.NewFileSet(), original); err == nil {
			expressions = append(expressions, out.String())
		}
	}
	return expressions
}

func stagedMigration(p plan, planned location, stagePath func(string) string) (location, error) {
	app, err := readSource(stagePath(p.files[0].name))
	if err != nil {
		return location{}, err
	}
	helper, err := readSource(stagePath(p.files[2].name))
	if err != nil {
		return location{}, err
	}
	app.name, helper.name = p.files[0].name, p.files[2].name
	loc, err := modernLocation(app, helper, "Migrations")
	if err != nil {
		return loc, err
	}
	loc.choices = append([]registration(nil), planned.choices...)
	loc.selected = planned.selected
	return loc, resolveAliases(&loc)
}

func verifyStage(p plan, stagePath func(string) string, uninstall bool) error {
	provider := p.provider
	var migration location
	if p.modern {
		app, err := readSource(stagePath(p.files[0].name))
		if err != nil {
			return err
		}
		providers, err := readSource(stagePath(p.files[1].name))
		if err != nil {
			return err
		}
		migrations, err := readSource(stagePath(p.files[2].name))
		if err != nil {
			return err
		}
		provider, err = modernLocation(app, providers, "Providers")
		if err != nil {
			return err
		}
		migration, err = modernLocation(app, migrations, "Migrations")
		if err != nil {
			return err
		}
	} else {
		file, err := readSource(stagePath(provider.source.name))
		if err != nil {
			return err
		}
		provider.source, provider.list = file, legacyProviders(file.file)
	}
	if err := verifyLocation(provider, p.provider, uninstall); err != nil {
		return err
	}
	if p.modern {
		for _, planned := range p.migrations {
			if err := verifyLocation(migration, planned, uninstall); err != nil {
				return err
			}
		}
	}
	return nil
}

func verifyLocation(actual, planned location, uninstall bool) error {
	actual.choices = append([]registration(nil), planned.choices...)
	if err := resolveAliases(&actual); err != nil {
		return err
	}
	for i, choice := range actual.choices {
		want := 0
		if !uninstall && i == planned.selected {
			want = 1
		}
		if count := registrationCount(actual.list, choice); count != want {
			return fmt.Errorf("native setup could not synchronize %s in %s: found %d registrations, expected %d; use the standard helper or inline slice and review custom initializers", choice.typeName, planned.source.name, count, want)
		}
	}
	return nil
}

func registrationCount(list *ast.CompositeLit, choice registration) int {
	if list == nil || !choice.present {
		return 0
	}
	count := 0
	for _, elt := range list.Elts {
		if unary, ok := elt.(*ast.UnaryExpr); ok {
			elt = unary.X
		}
		literal, ok := elt.(*ast.CompositeLit)
		if !ok {
			continue
		}
		selector, ok := literal.Type.(*ast.SelectorExpr)
		if !ok {
			continue
		}
		alias, ok := selector.X.(*ast.Ident)
		if ok && alias.Name == choice.alias && selector.Sel.Name == choice.typeName {
			count++
		}
	}
	return count
}
