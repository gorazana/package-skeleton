package generation_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

func templateRoot(t *testing.T) string {
	t.Helper()
	_, file, _, _ := runtime.Caller(0)
	root, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(file), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestGeneratedFrameworkReceivesCoverageTools(t *testing.T) {
	output := filepath.Join(t.TempDir(), "generated")
	_, err := scaffold.Generate(templateRoot(t), scaffold.Options{
		Module: "example.com/acme/coverage-framework", Package: "parcel", Output: output,
		Profile: scaffold.Profile{Family: scaffold.FamilyFramework, Delivery: scaffold.DeliveryHybrid},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"scripts/coverage/run.sh", "scripts/coverage/workbench.sh", "scripts/coverage/report.py", "scripts/coverage/gate.py",
		"scripts/coverage/report_html.py", "scripts/coverage/report.css", "scripts/coverage/report.js",
		"scripts/coverage/summary.sh", "scripts/coverage/test_coverage.py", "docs/TESTING_AND_COVERAGE.md",
	} {
		if _, err := os.Stat(filepath.Join(output, filepath.FromSlash(path))); err != nil {
			t.Errorf("generated package missing %s: %v", path, err)
		}
	}
	makefile, err := os.ReadFile(filepath.Join(output, "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"verify:", "coverage:", "coverage-all:", "coverage-check:", "coverage-baseline:", "coverage-workbench:", "coverage-workbench-baseline:", "coverage-release:"} {
		if !strings.Contains(string(makefile), "\n"+target) {
			t.Errorf("generated Makefile lacks %s", target)
		}
	}
	for _, baseline := range []string{".coverage-baseline.json", ".coverage-workbench-baseline.json", "coverage"} {
		if _, err := os.Stat(filepath.Join(output, baseline)); !os.IsNotExist(err) {
			t.Fatalf("generated package inherited skeleton coverage evidence %s: %v", baseline, err)
		}
	}
}

// The toolkit must actually work inside generated packages: each measures
// itself, records its own scope and refuses to pretend a gate ran.
func TestCoverageToolkitRunsInsideGeneratedPackages(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the complete coverage toolkit in generated packages")
	}
	for _, tool := range []string{"python3", "make", "bash"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is required by the coverage toolkit: %v", tool, err)
		}
	}
	for _, tc := range []struct {
		name        string
		profile     scaffold.Profile
		measurement string
		workbench   string
	}{
		{"library", scaffold.Profile{Family: scaffold.FamilyLibrary, Delivery: scaffold.DeliveryEmbedded}, "unit", "Not applicable"},
		{"framework", scaffold.Profile{Family: scaffold.FamilyTool, Delivery: scaffold.DeliveryEmbedded}, "unit+integration", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			output := filepath.Join(t.TempDir(), "pkg")
			if _, err := scaffold.Generate(templateRoot(t), scaffold.Options{Module: "example.com/acme/cov-" + tc.name, Package: "parcel", Output: output, Profile: tc.profile}); err != nil {
				t.Fatal(err)
			}
			make := func(target string) string {
				t.Helper()
				cmd := exec.Command("make", target)
				cmd.Dir = output
				cmd.Env = append(os.Environ(), "GOWORK=off")
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("make %s: %v\n%s", target, err, out)
				}
				return string(out)
			}
			out := make("coverage")
			if !strings.Contains(out, "NOT RUN: coverage baseline .coverage-baseline.json is not established") {
				t.Fatalf("generated package claimed a gate without its own baseline:\n%s", out)
			}
			var report struct {
				Scope       string            `json:"scope"`
				Environment map[string]string `json:"environment"`
				Gate        string            `json:"gate"`
				Total       int               `json:"total_statements"`
			}
			data, err := os.ReadFile(filepath.Join(output, "coverage", "report.json"))
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(data, &report); err != nil {
				t.Fatal(err)
			}
			if report.Scope != "root" || report.Environment["module"] != "example.com/acme/cov-"+tc.name || report.Environment["measurement"] != tc.measurement || !strings.HasPrefix(report.Gate, "not run") {
				t.Fatalf("report: %+v", report)
			}
			for _, name := range []string{"coverage.out", "index.html", "summary.txt", "report.md"} {
				if _, err := os.Stat(filepath.Join(output, "coverage", name)); err != nil {
					t.Errorf("missing %s: %v", name, err)
				}
			}
			page, err := os.ReadFile(filepath.Join(output, "coverage", "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			for _, text := range []string{"Statement coverage", "Source files", "Baseline &amp; gate", "not run (no baseline established)"} {
				if !strings.Contains(string(page), text) {
					t.Errorf("generated HTML report missing %q", text)
				}
			}
			if tc.workbench != "" {
				if out := make("coverage-workbench"); !strings.Contains(out, tc.workbench) {
					t.Fatalf("workbench target: %s", out)
				}
			}
			if report.Total == 0 {
				return // A minimal library has no statements: N/A, not a baseline.
			}
			make("coverage-baseline")
			if out := make("coverage-check"); !strings.Contains(out, "PASS: coverage gate passed") {
				t.Fatalf("own baseline not enforced: %s", out)
			}
		})
	}
}

// In-place configuration keeps unrelated files, so the skeleton's own coverage
// evidence must be listed for cleanup; otherwise a freshly cloned package
// would silently inherit the skeleton's baseline.
func TestInPlaceConfigurationDropsSkeletonCoverageEvidence(t *testing.T) {
	for _, tool := range []string{"git", "bash", "tar", "xargs"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is required to export a pristine template copy: %v", tool, err)
		}
	}
	copy := filepath.Join(t.TempDir(), "my-package")
	if err := os.Mkdir(copy, 0o755); err != nil {
		t.Fatal(err)
	}
	// Export the working tree's tracked files, as a fresh clone would contain.
	archive := exec.Command("bash", "-c", `git ls-files -z | xargs -0 tar -cf - | tar -xf - -C "$0"`, copy)
	archive.Dir = templateRoot(t)
	if out, err := archive.CombinedOutput(); err != nil {
		t.Fatalf("export template: %v\n%s", err, out)
	}
	for _, name := range []string{".coverage-baseline.json", ".coverage-workbench-baseline.json", "docs/COVERAGE_BASELINE.md"} {
		if _, err := os.Stat(filepath.Join(copy, filepath.FromSlash(name))); err != nil {
			t.Fatalf("fixture lacks skeleton evidence %s: %v", name, err)
		}
	}
	source, err := filepath.EvalSymlinks(copy)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := scaffold.Generate(source, scaffold.Options{Module: "github.com/acme/my-package", Package: "billing", InPlace: true}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{".coverage-baseline.json", ".coverage-workbench-baseline.json", "docs/COVERAGE_BASELINE.md", "docs/development"} {
		if _, err := os.Lstat(filepath.Join(source, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("in-place package kept skeleton coverage evidence %s (%v)", name, err)
		}
	}
	for _, kept := range []string{"scripts/coverage/run.sh", "docs/TESTING_AND_COVERAGE.md", "Makefile"} {
		if _, err := os.Stat(filepath.Join(source, filepath.FromSlash(kept))); err != nil {
			t.Errorf("in-place package lost the coverage toolkit %s: %v", kept, err)
		}
	}
}
