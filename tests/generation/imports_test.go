package generation_test

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/elcomware/goravel-package-skeleton/internal/scaffold"
)

// Package identifiers may match application folders or facade import aliases.
// Compile actual generated source so a new import can expose a collision here
// even when the template itself still compiles under its original identity.
func TestGeneratedIdentifiersKeepImportsDistinct(t *testing.T) {
	if testing.Short() {
		t.Skip("generated import compilation matrix; run without -short")
	}
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the template repository")
	}
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(current), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, identifier := range []string{
		"core", "services", "models", "frameworkfacades", "packagefacades", "appfacades", "packageapi",
		"binding", "contractsfoundation", "greeting",
	} {
		t.Run(identifier, func(t *testing.T) {
			parent, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			output := filepath.Join(parent, "generated")
			if _, err := scaffold.Generate(source, scaffold.Options{
				Module:      "example.com/import-check/" + identifier,
				Package:     identifier,
				Output:      output,
				Description: "Generated import regression fixture",
				Author:      "Package contributors",
			}); err != nil {
				t.Fatal(err)
			}
			goCommand(t, output, "test", "-mod=readonly", "-run=^$", "./facades", "./tests/unit", "./tests/feature")
			goCommand(t, filepath.Join(output, "workbench"), "test", "-mod=readonly", "-run=^$", "./...")
		})
	}
}
