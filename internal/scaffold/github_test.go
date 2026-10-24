package scaffold

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestEveryProfileReceivesUsableGitHubAndReleaseAssets(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	source := filepath.Clean(filepath.Join(filepath.Dir(filename), "../.."))
	for _, family := range []PackageFamily{FamilyFramework, FamilyLibrary, FamilyAPI, FamilyDomain, FamilyAdmin, FamilyAdapter, FamilyTool} {
		t.Run(string(family), func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "generated")
			if _, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output, Profile: Profile{Family: family}}); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{".github/workflows/ci.yml", ".github/workflows/publish.yml", ".github/dependabot.yml", ".github/ISSUE_TEMPLATE/bug.yml", ".github/PULL_REQUEST_TEMPLATE.md", ".github/release.yml", "SUPPORT.md", "CODE_OF_CONDUCT.md", "CHANGELOG.md", "scripts/ci/verify.sh", "scripts/release/guard.py", "scripts/release/test_guard.py", "scripts/release/test_publish.py", "scripts/release/publish.sh"} {
				if _, err := os.Stat(filepath.Join(output, name)); err != nil {
					t.Errorf("missing generated %s: %v", name, err)
				}
			}
			for _, name := range []string{".github/workflows/ci.yml", ".github/workflows/publish.yml"} {
				data, err := os.ReadFile(filepath.Join(output, name))
				if err != nil {
					continue
				}
				text := string(data)
				if strings.Contains(text, "elcomware-") || strings.Contains(text, "runs-on: [self-hosted, linux, x64, gorazana]") {
					t.Errorf("workflow assumes a maintainer-specific runner: %s", name)
				}
				if !strings.Contains(text, "persist-credentials: false") {
					t.Errorf("checkout retains credentials: %s", name)
				}
			}
			for _, name := range []string{".github/workflows/skeleton-self-hosted.yml", ".github/release-request.json"} {
				if _, err := os.Stat(filepath.Join(output, name)); !os.IsNotExist(err) {
					t.Errorf("skeleton-specific automation leaked: %s", name)
				}
			}
		})
	}
}
