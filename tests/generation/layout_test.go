package generation_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

func TestGeneratedPackageUsesCoreImplementationAndApplicationPaths(t *testing.T) {
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate template")
	}
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(current), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(parent, "generated")
	if _, err := scaffold.Generate(source, scaffold.Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{
		"core/services/parcel_service.go", "core/providers/parcel_service_provider.go", "core/models/parcel_record.go",
		"core/actions/create_parcel_record.go", "core/queries/find_parcel_record.go", "core/http/controllers/parcel_controller.go",
		"core/console/commands/parcel_greet.go", "workbench/app/providers/app_service_provider.go",
		"workbench/app/models/parcel_record.go", "workbench/app/facades/parcel.go",
	} {
		read(t, output, name)
	}
	if _, err := os.Lstat(filepath.Join(output, "app")); !os.IsNotExist(err) {
		t.Fatalf("package app tree remains: %v", err)
	}
	for _, name := range []string{"package.go", "parcel_service_provider.go", "workbench/app/models/parcel_record.go"} {
		content := read(t, output, name)
		if strings.Contains(content, "example.com/acme/parcel/app/") || !strings.Contains(content, "example.com/acme/parcel/core/") {
			t.Fatalf("%s has wrong package import: %s", name, content)
		}
	}
	for _, name := range []string{"README.md", "docs/ARCHITECTURE.md"} {
		if !strings.Contains(read(t, output, name), "core/") {
			t.Fatalf("%s does not explain the package implementation tree", name)
		}
	}
	// Host publication stays native: providers are published into the consuming
	// app's configured Providers path, not a library-style core directory.
	if !strings.Contains(read(t, output, "docs/PUBLISHING.md"), "app/providers/parcel_service_provider.go") {
		t.Fatal("application provider publication path changed")
	}
}
