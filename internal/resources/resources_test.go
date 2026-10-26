package resources_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/resources"
	bundled "github.com/gorazana/package-skeleton/resources"
)

const fixtureResource = "resource.stub"

func bundledResource(t *testing.T) (string, string) {
	t.Helper()
	if len(metadata.Stubs) == 0 {
		t.Skip("package declares no bundled resources")
	}
	name := metadata.Stubs[0]
	data, err := bundled.ReadStub(name)
	if err != nil {
		t.Fatal(err)
	}
	return name, string(data)
}

func TestReadBundledResource(t *testing.T) {
	name, expected := bundledResource(t)
	assertRead(t, resources.New(""), name, expected)
}

func TestReadPrefersPublishedFile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, fixtureResource), "published-resource-marker")

	assertRead(t, resources.New(dir), fixtureResource, "published-resource-marker")
}

func TestReadFallsBackPerFile(t *testing.T) {
	name, expected := bundledResource(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "application.stub"), "Application resource")
	loader := resources.New(dir)

	assertRead(t, loader, "application.stub", "Application resource")
	assertRead(t, loader, name, expected)
}

func TestReadFallsBackWhenOverrideDirectoryIsMissing(t *testing.T) {
	name, expected := bundledResource(t)
	dir := filepath.Join(t.TempDir(), "not-published", "stubs")

	assertRead(t, resources.New(dir), name, expected)
}

func TestReadUnknownResource(t *testing.T) {
	for _, dir := range []string{"", t.TempDir()} {
		_, err := resources.New(dir).Read("unknown.stub")
		if !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("Read(unknown.stub) with override %q: got %v, want fs.ErrNotExist", dir, err)
		}
	}
}

func TestReadRejectsInvalidNames(t *testing.T) {
	names := []string{
		"", ".", "..", "../resource.stub", "nested/../resource.stub",
		"/resource.stub", "./resource.stub", "nested//resource.stub", "resource.stub/",
		`nested\resource.stub`, `..\resource.stub`, `C:\resource.stub`, "C:/resource.stub",
	}
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			_, err := resources.New("").Read(name)
			if !errors.Is(err, fs.ErrInvalid) {
				t.Fatalf("Read(%q): got %v, want fs.ErrInvalid", name, err)
			}
		})
	}
}

func TestReadRejectsSymlinkOutsideOverrideDirectory(t *testing.T) {
	dir := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside.stub")
	writeFile(t, outside, "Outside override directory")
	makeSymlink(t, outside, filepath.Join(dir, fixtureResource))

	if data, err := resources.New(dir).Read(fixtureResource); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Read(resource.stub) followed an escaping symlink or fell back: %q", data)
	}
}

func TestReadAllowsSymlinkInsideOverrideDirectory(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "custom.stub"), "Internal symlink")
	makeSymlink(t, "custom.stub", filepath.Join(dir, fixtureResource))

	assertRead(t, resources.New(dir), fixtureResource, "Internal symlink")
}

func TestReadReportsInvalidOverrideDirectory(t *testing.T) {
	file := filepath.Join(t.TempDir(), "not-a-directory")
	writeFile(t, file, "Regular file")

	if data, err := resources.New(file).Read(fixtureResource); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Read(resource.stub) accepted a file as the override directory: %q", data)
	}
}

func TestReadReportsDirectoryInPlaceOfFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, fixtureResource), 0o755); err != nil {
		t.Fatal(err)
	}

	if data, err := resources.New(dir).Read(fixtureResource); err == nil || errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Read(resource.stub) accepted a directory or fell back: %q", data)
	}
}

func assertRead(t *testing.T, loader *resources.Loader, name, want string) {
	t.Helper()
	data, err := loader.Read(name)
	if err != nil {
		t.Fatalf("Read(%q): %v", name, err)
	}
	if string(data) != want {
		t.Fatalf("Read(%q) = %q, want %q", name, data, want)
	}
}

func writeFile(t *testing.T, name, text string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func makeSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		// Windows may require Developer Mode or the create-symlink privilege.
		const windowsPrivilegeNotHeld = syscall.Errno(1314)
		if runtime.GOOS == "windows" && (errors.Is(err, fs.ErrPermission) || errors.Is(err, windowsPrivilegeNotHeld)) {
			t.Skipf("symlink permission unavailable: %v", err)
		}
		t.Fatal(err)
	}
}
