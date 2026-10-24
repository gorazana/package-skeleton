package generation_test

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

// Family presets cover all components, HTTP+commands, commands alone and none.
// Exercise the remaining independent selections against a real Goravel consumer,
// including database migration up/down when HTTP or business commands are absent.
func TestGeneratedCustomComponentMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("custom component consumer matrix")
	}
	_, file, _, _ := runtime.Caller(0)
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(file), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, components := range [][]string{{"database"}, {"http"}, {"database", "http"}, {"commands", "database"}} {
		name := strings.Join(components, "-")
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			output := filepath.Join(t.TempDir(), "package")
			_, err := scaffold.Generate(source, scaffold.Options{
				Module: "example.com/components/" + name, Package: "parcel", Output: output,
				Profile:            scaffold.Profile{Family: scaffold.FamilyFramework, Delivery: scaffold.DeliveryHybrid},
				ComponentsSelected: true, Components: components,
			})
			if err != nil {
				t.Fatal(err)
			}
			goCommand(t, output, "test", "-mod=readonly", "-run=^$", "./...")
			goCommand(t, output, "test", "-mod=readonly", "-count=1", "./tests/unit", "./tests/feature", "./core/console/commands")
			goCommand(t, filepath.Join(output, "workbench"), "test", "-mod=readonly", "-count=1", "-run=^TestSelectedWorkbench$", ".")
		})
	}
}
