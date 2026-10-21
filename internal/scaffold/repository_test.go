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
