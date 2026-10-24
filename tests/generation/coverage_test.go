package generation_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

func TestGeneratedFrameworkReceivesCoverageTools(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Join(filepath.Dir(file), "../..")
	output := filepath.Join(t.TempDir(), "generated")
	_, err := scaffold.Generate(root, scaffold.Options{
		Module: "example.com/acme/coverage-framework", Package: "parcel", Output: output,
		Profile: scaffold.Profile{Family: scaffold.FamilyFramework, Delivery: scaffold.DeliveryHybrid},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"scripts/coverage/run.sh", "scripts/coverage/report.py", "scripts/coverage/gate.py",
		"scripts/coverage/test_coverage.py", "docs/TESTING_AND_COVERAGE.md",
	} {
		if _, err := os.Stat(filepath.Join(output, filepath.FromSlash(path))); err != nil {
			t.Errorf("generated package missing %s: %v", path, err)
		}
	}
	makefile, err := os.ReadFile(filepath.Join(output, "Makefile"))
	if err != nil || !strings.Contains(string(makefile), "coverage:") {
		t.Fatalf("generated Makefile lacks coverage: %s (%v)", makefile, err)
	}
	if _, err := os.Stat(filepath.Join(output, ".coverage-baseline.json")); !os.IsNotExist(err) {
		t.Fatalf("generated package inherited skeleton coverage baseline: %v", err)
	}
}
