package scaffold

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEmbeddedLibraryProducesMinimalSource(t *testing.T) {
	source := filepath.Join("..", "..")
	output := filepath.Join(t.TempDir(), "standalone")
	result, err := Generate(source, Options{Module: "example.com/acme/library", Package: "parcel", Output: output, Profile: Profile{Family: FamilyLibrary, Delivery: DeliveryEmbedded}})
	if err != nil {
		t.Fatal(err)
	}
	if result.Family != FamilyLibrary || result.Delivery != DeliveryEmbedded {
		t.Fatalf("wrong profile %+v", result)
	}
	mod, err := os.ReadFile(filepath.Join(output, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if string(mod) != "module example.com/acme/library\n\ngo 1.25.0\n" {
		t.Fatalf("unexpected library module: %s", mod)
	}
	for _, absent := range []string{"parcel_service_provider.go", "workbench", "database", "core", "facades"} {
		if _, err := os.Stat(filepath.Join(output, absent)); !os.IsNotExist(err) {
			t.Errorf("library unexpectedly contains %s", absent)
		}
	}
	body, err := os.ReadFile(filepath.Join(output, "package.go"))
	if err != nil || !strings.Contains(string(body), "package parcel") {
		t.Fatalf("unexpected library source %s: %v", body, err)
	}
}

func TestEmbeddedLibraryRefusesInPlaceAndRespectsDryRun(t *testing.T) {
	source := filepath.Join("..", "..")
	options := Options{Module: "example.com/acme/library", Package: "parcel", Profile: Profile{Family: FamilyLibrary, Delivery: DeliveryEmbedded}, InPlace: true}
	if _, err := Generate(source, options); err == nil {
		t.Fatal("in-place library conversion accepted")
	}
	output := filepath.Join(t.TempDir(), "dry-run")
	options.InPlace = false
	options.Output = output
	options.DryRun = true
	r, err := Generate(source, options)
	if err != nil || len(r.Files) == 0 {
		t.Fatalf("bad preview %+v: %v", r, err)
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("dry run wrote output")
	}
}

func TestEmbeddedLibraryIncludesCoverageToolkit(t *testing.T) {
	output := filepath.Join(t.TempDir(), "coverage-library")
	_, err := Generate(filepath.Join("..", ".."), Options{
		Module: "example.com/acme/coverage-library", Package: "parcel", Output: output,
		Profile: Profile{Family: FamilyLibrary, Delivery: DeliveryEmbedded},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"scripts/coverage/run.sh", "scripts/coverage/report.py", "scripts/coverage/report_html.py", "scripts/coverage/report.css", "scripts/coverage/report.js", "scripts/coverage/gate.py", "scripts/coverage/test_coverage.py", "scripts/coverage/summary.sh", "docs/TESTING_AND_COVERAGE.md"} {
		if _, err := os.Stat(filepath.Join(output, filepath.FromSlash(path))); err != nil {
			t.Errorf("generated Go library missing coverage asset %s: %v", path, err)
		}
	}
	makefile, err := os.ReadFile(filepath.Join(output, "Makefile"))
	for _, target := range []string{"verify:", "coverage:", "coverage-all:", "coverage-check:", "coverage-baseline:", "coverage-release:", "coverage-workbench:", "coverage-workbench-baseline:"} {
		if !strings.Contains(string(makefile), "\n"+target) {
			t.Errorf("generated library Makefile lacks %s", target)
		}
	}
	if _, err := os.Stat(filepath.Join(output, ".coverage-baseline.json")); !os.IsNotExist(err) {
		t.Fatal("generated library inherited a coverage baseline")
	}
	if err != nil || !strings.Contains(string(makefile), "coverage:") || !strings.Contains(string(makefile), "coverage-baseline:") || !strings.Contains(string(makefile), "coverage-all:") {
		t.Fatalf("generated library must support coverage commands: %s (%v)", makefile, err)
	}
}
