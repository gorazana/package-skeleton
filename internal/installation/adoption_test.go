package installation_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

func ownedFixture(t *testing.T) (installation.Host, string, string) {
	t.Helper()
	host, root := fixture(t, "modern")
	write(t, filepath.Join(root, "go.mod"), "module "+hostModule+"\n\ngo 1.25.0\n\nrequire "+metadata.Module+" "+localPackageVersion()+"\n")
	source := t.TempDir()
	for name, text := range map[string]string{
		"go.mod":                            "module " + metadata.Module + "\n\ngo 1.25.0\n",
		"package.go":                        "package skeleton\n",
		"core/services/skeleton_service.go": "package services\n// owned\n",
		"LICENSE":                           "test license\n",
		".env":                              "SECRET=do-not-copy",
		"core/.env":                         "SECRET=do-not-copy",
		".git/config":                       "credential-helper",
		"workbench/private.go":              "package private",
	} {
		write(t, filepath.Join(source, name), text)
	}
	return host, root, source
}
func TestApplicationOwnedAdoptionIsPreviewedAndPreservesEdits(t *testing.T) {
	host, root, source := ownedFixture(t)
	plan, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Target: "modules/skeleton"})
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "modules/skeleton")
	if _, err := os.Stat(target); !os.IsNotExist(err) {
		t.Fatal("preview wrote source")
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(target, "core/services/skeleton_service.go")) != "package services\n// owned\n" {
		t.Fatal("source was not adopted")
	}
	for _, name := range []string{".env", ".git", "core/.env", "workbench"} {
		if _, err := os.Stat(filepath.Join(target, name)); !os.IsNotExist(err) {
			t.Errorf("copied excluded %s", name)
		}
	}
	module, err := modfile.Parse("go.mod", []byte(read(t, filepath.Join(root, "go.mod"))), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(module.Replace) != 1 || module.Replace[0].Old.Path != metadata.Module || module.Replace[0].New.Path != "./modules/skeleton" {
		t.Fatalf("replacement: %+v", module.Replace)
	}
	if !strings.Contains(read(t, filepath.Join(root, "bootstrap/providers.go")), metadata.Module) {
		t.Fatal("native provider not registered")
	}
	write(t, filepath.Join(target, "core/services/skeleton_service.go"), "package services\n// customized\n")
	again, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Target: "modules/skeleton"})
	if err != nil {
		t.Fatal(err)
	}
	if !again.AlreadyOwned {
		t.Fatal("ownership not recognized")
	}
	if err := again.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read(t, filepath.Join(target, "core/services/skeleton_service.go")) != "package services\n// customized\n" {
		t.Fatal("repeat adoption overwrote host source")
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(target, "core/services/skeleton_service.go")); err != nil {
		t.Fatal("uninstall removed host source")
	}
}
func TestAdoptionRefusesUnsafeDestinationsAndStaleModuleEdits(t *testing.T) {
	host, root, source := ownedFixture(t)
	for _, target := range []string{"../outside", ".git/x", ".gorazana/x", "/tmp/out"} {
		if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Target: target}); err == nil {
			t.Errorf("accepted %s", target)
		}
	}
	plan, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Target: "modules/skeleton"})
	if err != nil {
		t.Fatal(err)
	}
	before := read(t, filepath.Join(root, "go.mod"))
	write(t, filepath.Join(root, "go.mod"), before+"\n// user edit\n")
	if err := plan.Apply(context.Background()); err == nil {
		t.Fatal("overwrote go.mod changed after preview")
	}
	if _, err := os.Stat(filepath.Join(root, "modules/skeleton/package.go")); !os.IsNotExist(err) {
		t.Fatal("stale adoption wrote source")
	}
}
func TestAdoptionRejectsSymlinkedSourcesAndLocalDependencyEscapes(t *testing.T) {
	host, _, source := ownedFixture(t)
	if err := os.Symlink(t.TempDir(), filepath.Join(source, "core/outside")); err == nil {
		if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source}); err == nil {
			t.Fatal("source symlink accepted")
		}
		os.Remove(filepath.Join(source, "core/outside"))
	}
	write(t, filepath.Join(source, "go.mod"), "module "+metadata.Module+"\n\ngo 1.25.0\nreplace example.com/private => ../private\n")
	if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source}); err == nil {
		t.Fatal("local source dependency escape accepted")
	}
}

func TestAdoptionCustomRootsCannotHideAncestorSymlinks(t *testing.T) {
	host, _, source := ownedFixture(t)
	if err := os.Symlink("services", filepath.Join(source, "core", "alias")); err != nil {
		t.Skip(err)
	}
	if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Roots: []string{"go.mod", "core/alias/service.go"}}); err == nil {
		t.Fatal("custom root followed a contained ancestor symlink")
	}
}

// Generated major-version modules must use their matching semantic version,
// including when the package under test is selected through a local replacement.
func localPackageVersion() string {
	_, major, ok := module.SplitPathVersion(metadata.Module)
	if ok && strings.HasPrefix(major, "/v") {
		return strings.TrimPrefix(major, "/") + ".0.0"
	}
	return "v0.0.0"
}
