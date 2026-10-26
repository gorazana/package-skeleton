package generation_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

// These are the files authors extend first. Their identity must follow the
// configured Go package, including underscores and names resembling the sample.
func TestGeneratedDomainFilesFollowPackageIdentity(t *testing.T) {
	for _, pkg := range []string{"settings", "billing", "audit_log", "greeting", "parcel_"} {
		t.Run(pkg, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "generated")
			source := templateRoot(t)
			options := scaffold.Options{Module: "example.com/acme/" + pkg, Package: pkg, Output: output}
			if pkg == "settings" {
				copyTemplate(t, source, output)
				source = output
				options.Output = ""
				options.InPlace = true
			}
			result, err := scaffold.Generate(source, options)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{
				pkg + "_service_provider.go",
				"contracts/" + pkg + "_service.go",
				"core/services/" + pkg + "_service.go",
				"core/providers/" + pkg + "_service_provider.go",
				"core/http/controllers/" + pkg + "_controller.go",
				"core/http/requests/" + pkg + "_request.go",
				"core/console/commands/" + pkg + "_greet.go",
				"core/models/" + pkg + "_record.go",
				"core/actions/create_" + pkg + "_record.go",
				"core/queries/find_" + pkg + "_record.go",
				"resources/stubs/" + pkg + ".stub",
				"workbench/app/services/" + pkg + "_service.go",
			} {
				if _, err := os.Stat(filepath.Join(output, name)); err != nil {
					t.Errorf("missing identity-named file %s: %v", name, err)
				}
			}
			for _, name := range result.Files {
				if strings.Contains(name, "skeleton") || (pkg != "greeting" && strings.Contains(name, "greeting")) {
					t.Errorf("template sample identity remains in generated path %s", name)
				}
			}
			// Resource loading and publication must use the renamed stub too.
			for _, name := range []string{"internal/metadata/metadata.go", "config/" + pkg + ".go.stub"} {
				if !strings.Contains(read(t, output, name), pkg+".stub") {
					t.Errorf("%s does not reference the package stub", name)
				}
			}
		})
	}
}
