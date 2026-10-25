package scaffold

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestGeneratedReadmeBadgesMatchPackageKind(t *testing.T) {
	_, name, _, _ := runtime.Caller(0)
	source := filepath.Clean(filepath.Join(filepath.Dir(name), "../.."))
	badges := regexp.MustCompile(`\[!\[[^\]]*\]\([^)]*\)\]\(([^)]+)\)`)
	for _, family := range []PackageFamily{FamilyFramework, FamilyAPI, FamilyLibrary} {
		t.Run(string(family), func(t *testing.T) {
			output := filepath.Join(tempDir(t), "generated")
			if _, err := Generate(source, Options{Module: "example.com/acme/parcel/v2", Package: "parcel", Output: output, Profile: Profile{Family: family}}); err != nil {
				t.Fatal(err)
			}
			text := read(t, filepath.Join(output, "README.md"))
			if heading := strings.SplitN(text, "\n", 2)[0]; heading != "# parcel" {
				t.Errorf("README does not use the selected repository name: %s", heading)
			}
			if strings.Contains(text, "package-skeleton.svg") || strings.Contains(text, "Gorazana Features") {
				t.Error("README inherited another component's identity")
			}
			for _, badge := range []string{"License-MIT", "Go-1.25%2B", "CI-workflows%20included"} {
				if !strings.Contains(text, badge) {
					t.Errorf("missing badge %s", badge)
				}
			}
			if got := strings.Contains(text, "![Goravel:"); got != (family != FamilyLibrary) {
				t.Errorf("Goravel badge = %v for %s", got, family)
			}
			for _, inherited := range []string{"Package%20baseline", "Workbench%20baseline", "92.24", "86.02", "gorazana/package-skeleton/actions", "scaffold%20for%20review"} {
				if strings.Contains(text, inherited) {
					t.Errorf("inherited skeleton evidence: %s", inherited)
				}
			}
			for _, badge := range badges.FindAllStringSubmatch(text, -1) {
				if _, err := os.Stat(filepath.Join(output, filepath.FromSlash(badge[1]))); err != nil {
					t.Errorf("badge target %s: %v", badge[1], err)
				}
			}
		})
	}
}

func TestInPlaceRemovesSkeletonBrandingAndKeepsCustomAssets(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	repository := filepath.Clean(filepath.Join(filepath.Dir(filename), "../.."))
	var actual manifest
	if err := json.Unmarshal([]byte(read(t, filepath.Join(repository, "template.json"))), &actual); err != nil {
		t.Fatal(err)
	}
	source := inPlaceFixture(t)
	var config manifest
	if err := json.Unmarshal([]byte(read(t, filepath.Join(source, "template.json"))), &config); err != nil {
		t.Fatal(err)
	}
	for _, asset := range []string{"docs/assets/package-skeleton.svg", "docs/assets/README.md"} {
		if !slices.Contains(actual.Cleanup, asset) {
			t.Fatalf("template does not clean up %s", asset)
		}
		config.Cleanup = append(config.Cleanup, asset)
		write(t, filepath.Join(source, filepath.FromSlash(asset)), read(t, filepath.Join(repository, filepath.FromSlash(asset))))
	}
	write(t, filepath.Join(source, "docs/assets/custom.svg"), "custom package artwork")
	data, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(source, "template.json"), string(data))
	if _, err := Generate(source, inPlaceOptions(t)); err != nil {
		t.Fatal(err)
	}
	for _, asset := range []string{"docs/assets/package-skeleton.svg", "docs/assets/README.md"} {
		if _, err := os.Stat(filepath.Join(source, filepath.FromSlash(asset))); !os.IsNotExist(err) {
			t.Errorf("skeleton branding remains: %s: %v", asset, err)
		}
	}
	if got := read(t, filepath.Join(source, "docs/assets/custom.svg")); got != "custom package artwork" {
		t.Fatalf("custom artwork changed: %s", got)
	}
}
