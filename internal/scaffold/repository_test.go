package scaffold

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGeneratedReadmeUsesRepositoryName(t *testing.T) {
	for _, test := range []struct{ module, repository string }{
		{"github.com/acme/goravel-parcel", "goravel-parcel"},
		{"example.com/acme/goravel-parcel/v2", "goravel-parcel"},
		{"github.com/acme/v2", "v2"},
	} {
		t.Run(test.module, func(t *testing.T) {
			source := fixture(t)
			write(t, filepath.Join(source, "README.package.md"), "# {{REPOSITORY}}\n\nModule: {{MODULE}}\nGo package: {{PACKAGE}}\n")
			output := filepath.Join(tempDir(t), "package")
			if _, err := Generate(source, Options{Module: test.module, Package: "parcel", Output: output}); err != nil {
				t.Fatal(err)
			}
			got := read(t, filepath.Join(output, "README.md"))
			if !strings.HasPrefix(got, "# "+test.repository+"\n") || !strings.Contains(got, "Module: "+test.module+"\nGo package: parcel\n") {
				t.Fatalf("repository and Go package identity are not clear:\n%s", got)
			}
		})
	}
}

func TestGeneratedGoModIsSortedAfterRepositoryTransfer(t *testing.T) {
	source := fixture(t)
	write(t, filepath.Join(source, "workbench/go.mod"), "module "+originalModule+"/workbench\n\ngo 1.25.0\n\nrequire (\n github.com/goravel/framework v1.18.0\n "+originalModule+" v0.0.0\n)\n\nreplace "+originalModule+" => ..\n")
	output := filepath.Join(tempDir(t), "generated")
	if _, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output}); err != nil {
		t.Fatal(err)
	}
	got := read(t, filepath.Join(output, "workbench/go.mod"))
	if !strings.Contains(got, "example.com/acme/parcel v0.0.0") || strings.Index(got, "example.com/acme/parcel v0.0.0") > strings.Index(got, "github.com/goravel/framework v1.18.0") {
		t.Fatalf("generated module order is not canonical:\n%s", got)
	}
}
