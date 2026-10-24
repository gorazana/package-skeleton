package generation_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

// Each advertised family/delivery is compiled as a different real Go module.
// Representative consumers exercise every lifecycle; the all-features workbench
// remains covered by TestGeneratedPackagesAndNativeWorkbench without repeating
// its expensive full native matrix for identical family presets.
func TestGeneratedFamilyDeliveryMatrix(t *testing.T) {
	if testing.Short() {
		t.Skip("complete family/delivery consumer matrix")
	}
	_, file, _, _ := runtime.Caller(0)
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(file), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range []scaffold.PackageFamily{scaffold.FamilyFramework, scaffold.FamilyAPI, scaffold.FamilyDomain, scaffold.FamilyAdmin, scaffold.FamilyAdapter, scaffold.FamilyTool, scaffold.FamilyLibrary} {
		modes := []scaffold.DeliveryMode{scaffold.DeliveryHybrid, scaffold.DeliveryEmbedded, scaffold.DeliveryApplicationOwned}
		if family == scaffold.FamilyLibrary {
			modes = []scaffold.DeliveryMode{scaffold.DeliveryEmbedded}
		}
		for _, delivery := range modes {
			t.Run(string(family)+"/"+string(delivery), func(t *testing.T) {
				t.Parallel()
				output := filepath.Join(t.TempDir(), "package")
				result, err := scaffold.Generate(source, scaffold.Options{Module: "example.com/profiles/" + string(family) + "-" + string(delivery), Package: "parcel", Output: output, Profile: scaffold.Profile{Family: family, Delivery: delivery}})
				if err != nil {
					t.Fatal(err)
				}
				body, err := os.ReadFile(filepath.Join(output, "package.gorazana.json"))
				if err != nil {
					t.Fatal(err)
				}
				var manifest map[string]any
				if err = json.Unmarshal(body, &manifest); err != nil {
					t.Fatal(err)
				}
				if manifest["family"] != string(family) || manifest["delivery"] != string(delivery) {
					t.Fatalf("wrong declaration %s", body)
				}
				if delivery == scaffold.DeliveryEmbedded && len(result.PublishGroups) > 0 {
					t.Fatal("embedded profile published resources")
				}
				if family == scaffold.FamilyLibrary {
					goCommand(t, output, "test", "-race", "-count=1", "./...")
					return
				}
				goCommand(t, output, "test", "-run=^$", "./...")
				goCommand(t, output, "test", "-race", "-count=1", "./tests/unit", "./tests/feature", "./core/console/commands")
				bench := filepath.Join(output, "workbench")
				goCommand(t, bench, "test", "-run=^$", "./...")
				full := strings.Join(result.Components, ",") == "commands,database,http"
				if !full {
					goCommand(t, bench, "test", "-count=1", "-run=^TestSelectedWorkbench$", ".")
				}
				if family == scaffold.FamilyFramework && (delivery == scaffold.DeliveryEmbedded || delivery == scaffold.DeliveryApplicationOwned) || family == scaffold.FamilyAPI && delivery == scaffold.DeliveryHybrid {
					goCommand(t, output, "test", "-tags=integration", "-count=1", "./tests/e2e")
				}
			})
		}
	}
}
