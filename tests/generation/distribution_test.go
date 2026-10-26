package generation_test

import (
	"archive/zip"
	"bytes"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"golang.org/x/mod/module"
	modzip "golang.org/x/mod/zip"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

// A local replace exposes the entire author checkout and bypasses distribution.
// Exercise the real native package:install command against a module proxy ZIP,
// then inspect the downloaded files, selected graph, imports and linked binary.
// This fixture belongs to the generator; tests/unit retains the dependency guard
// in generated packages without depending on the removed initializer.
func TestGeneratedModuleDistributionAndNativeInstall(t *testing.T) {
	if testing.Short() {
		t.Skip("module proxy and native installation acceptance; run without -short")
	}
	_, current, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the template repository")
	}
	source, err := filepath.EvalSymlinks(filepath.Join(filepath.Dir(current), "../.."))
	if err != nil {
		t.Fatal(err)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	generated := filepath.Join(parent, "generated")
	version := module.Version{Path: "example.test/distribution/parcel", Version: "v0.1.0"}
	if _, err := scaffold.Generate(source, scaffold.Options{
		Module: version.Path, Package: "parcel", Output: generated,
	}); err != nil {
		t.Fatal(err)
	}
	// Authors retain the complete workbench; consumers receive the package ZIP.
	for _, name := range []string{"workbench/.air.toml", "workbench/tools/go.mod", "tests/unit/distribution_test.go"} {
		read(t, generated, name)
	}
	var archive bytes.Buffer
	if err := modzip.CreateFromDir(&archive, version, generated); err != nil {
		t.Fatal(err)
	}
	assertDistributionArchive(t, archive.Bytes(), version)

	proxy := filepath.Join(parent, "proxy")
	escaped, err := module.EscapePath(version.Path)
	if err != nil {
		t.Fatal(err)
	}
	moduleProxy := filepath.Join(proxy, filepath.FromSlash(escaped), "@v")
	for name, content := range map[string][]byte{
		version.Version + ".zip":  archive.Bytes(),
		version.Version + ".mod":  []byte(read(t, generated, "go.mod")),
		version.Version + ".info": []byte(fmt.Sprintf(`{"Version":%q,"Time":"2026-01-01T00:00:00Z"}`, version.Version)),
		"list":                    []byte(version.Version + "\n"),
	} {
		writeDistribution(t, moduleProxy, name, content)
	}

	// Use a fresh cache so a previous test cannot satisfy the fixture version.
	// The existing download cache acts as another standard file proxy, retaining
	// ordinary public-module verification and a network fallback for cold runs.
	cache := strings.TrimSpace(goCommand(t, source, "env", "GOMODCACHE"))
	upstream := strings.TrimSpace(goCommand(t, source, "env", "GOPROXY"))
	t.Setenv("GOMODCACHE", filepath.Join(parent, "module-cache"))
	t.Setenv("GOPROXY", distributionFileURL(proxy)+","+distributionFileURL(filepath.Join(cache, "cache", "download"))+","+upstream)
	t.Setenv("GONOPROXY", "none")
	t.Setenv("GONOSUMDB", version.Path)
	t.Setenv("GOFLAGS", strings.TrimSpace(os.Getenv("GOFLAGS")+" -modcacherw"))
	t.Setenv("APP_KEY", "01234567890123456789012345678901")
	t.Setenv("APP_ENV", "testing")
	t.Setenv("APP_DEBUG", "false")

	host := filepath.Join(parent, "host")
	for name, content := range map[string]string{
		"go.mod": "module example.test/distributionhost\n\ngo 1.25.0\n\nrequire github.com/goravel/framework v1.18.0\n",
		"main.go": `package main
import (
 "fmt"
 "os"
 "example.test/distributionhost/bootstrap"
)
func main() {
 app := bootstrap.Boot()
 defer app.Shutdown()
 if err := app.MakeArtisan().Run(os.Args, false); err != nil {
  fmt.Fprintln(os.Stderr, err)
  os.Exit(1)
 }
}
`,
		"bootstrap/app.go": `package bootstrap
import (
 "github.com/goravel/framework/foundation"
 contract "github.com/goravel/framework/contracts/foundation"
 "example.test/distributionhost/config"
)
func Boot() contract.Application {
 return foundation.Setup().WithConfig(config.Boot).WithProviders(Providers).Create()
}
`,
		"bootstrap/providers.go": `package bootstrap
import "github.com/goravel/framework/contracts/foundation"
func Providers() []foundation.ServiceProvider { return []foundation.ServiceProvider{} }
`,
		"config/app.go": `package config
import "github.com/goravel/framework/facades"
func Boot() {}
func init() {
 facades.Config().Add("app", map[string]any{
  "name": "Distribution acceptance host", "timezone": "UTC",
  "locale": "en", "fallback_locale": "en",
 })
}
`,
	} {
		writeDistribution(t, host, name, []byte(content))
	}
	goCommand(t, host, "mod", "tidy")
	baseline := strings.Fields(goCommand(t, host, "list", "-mod=readonly", "-m", "-f={{.Path}}", "all"))
	installation := goCommand(t, host, "run", "-mod=readonly", ".", "artisan", "package:install", version.Path+"@"+version.Version)
	// Goravel reports some installation failures through console output while
	// returning nil, so a successful subprocess exit is insufficient evidence.
	if !strings.Contains(installation, "Package "+version.Path+"@"+version.Version+" installed successfully") {
		t.Fatalf("native installation did not report success:\n%s", installation)
	}
	if provider := read(t, host, "bootstrap/providers.go"); !strings.Contains(provider, version.Path) || !strings.Contains(provider, "parcel.ServiceProvider") {
		t.Fatalf("native setup did not register the generated provider:\n%s", provider)
	}
	if strings.Contains(read(t, host, "go.mod"), "replace ") {
		t.Fatal("distribution acceptance must not use local module replacements")
	}

	var download struct{ Dir, Zip string }
	if err := json.Unmarshal([]byte(goCommand(t, host, "mod", "download", "-json", version.Path+"@"+version.Version)), &download); err != nil {
		t.Fatal(err)
	}
	downloaded, err := os.ReadFile(download.Zip)
	if err != nil {
		t.Fatal(err)
	}
	assertDistributionArchive(t, downloaded, version)
	if _, err := os.Stat(filepath.Join(download.Dir, "workbench")); !os.IsNotExist(err) {
		t.Fatalf("downloaded module contains workbench or cannot be inspected: %v", err)
	}
	for _, name := range []string{"workbench", "tools", "cmd/workbench", ".air.toml"} {
		if _, err := os.Stat(filepath.Join(host, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("native installation copied development path %q into host: %v", name, err)
		}
	}
	modules := strings.Fields(goCommand(t, host, "list", "-mod=readonly", "-m", "-f={{.Path}}", "all"))
	imports := strings.Fields(goCommand(t, host, "list", "-mod=readonly", "-deps", "-f={{.ImportPath}}", "."))
	assertNoDistributionTools(t, "consumer module graph", version.Path, modules)
	assertNoDistributionTools(t, "consumer import closure", version.Path, imports)
	before := make(map[string]bool, len(baseline))
	for _, name := range baseline {
		before[name] = true
	}
	var added []string
	for _, name := range modules {
		if !before[name] {
			added = append(added, name)
		}
	}
	sort.Strings(added)
	t.Logf("module graph: %d before, %d after; added modules: %v", len(baseline), len(modules), added)
	t.Logf("consumer import closure: %d packages", len(imports))

	binary := filepath.Join(parent, "application")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	goCommand(t, host, "build", "-mod=readonly", "-o", binary, ".")
	info, err := buildinfo.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	var linked []string
	for _, dependency := range info.Deps {
		linked = append(linked, dependency.Path)
	}
	assertNoDistributionTools(t, "linked application", version.Path, linked)
	t.Logf("linked application: %d dependency modules", len(linked))
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, "artisan", "parcel:greet", "Ada")
	cmd.Dir = t.TempDir() // No host source, package checkout or workbench.
	output, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(output), "Hello, Ada!") {
		t.Fatalf("installed package failed outside its source tree: %v\n%s", err, output)
	}
}

func assertDistributionArchive(t *testing.T, contents []byte, version module.Version) {
	t.Helper()
	archive, err := zip.NewReader(bytes.NewReader(contents), int64(len(contents)))
	if err != nil {
		t.Fatal(err)
	}
	prefix := version.Path + "@" + version.Version + "/"
	files := make(map[string]bool, len(archive.File))
	var unpacked uint64
	for _, file := range archive.File {
		name, ok := strings.CutPrefix(file.Name, prefix)
		if !ok {
			t.Fatalf("archive file lacks module/version prefix: %s", file.Name)
		}
		files[name] = true
		unpacked += file.UncompressedSize64
		for _, excluded := range []string{"workbench", "cmd", "internal/scaffold", "tests/generation", "template.json", "README.package.md"} {
			if name == excluded || strings.HasPrefix(name, excluded+"/") {
				t.Errorf("module archive contains authoring path %s", name)
			}
		}
	}
	for _, name := range []string{
		"go.mod", "go.sum", "LICENSE", "package.go", "parcel_service_provider.go", "setup/setup.go",
		"core/providers/parcel_service_provider.go", "config/parcel.go.stub", "resources/publish/provider.go.stub",
		"resources/stubs/parcel.stub", "internal/installation/installation.go",
		"README.md", "docs/TESTING.md", "tests/unit/distribution_test.go",
	} {
		if !files[name] {
			t.Errorf("module archive omitted package file %s", name)
		}
	}
	t.Logf("module archive: %d files, %d compressed bytes, %d uncompressed bytes", len(files), len(contents), unpacked)
	if t.Failed() {
		t.FailNow()
	}
}

func assertNoDistributionTools(t *testing.T, surface, modulePath string, paths []string) {
	t.Helper()
	excludedPaths := []string{
		modulePath + "/workbench", modulePath + "/cmd", modulePath + "/internal/scaffold",
		modulePath + "/internal/testapp", modulePath + "/internal/testsupport",
		"github.com/air-verse/air", "github.com/gohugoio/hugo",
		"github.com/bep/godartsass/v2", "github.com/bep/golibsass",
		"github.com/goravel/gin",
	}
	// The root test harness requires SQLite in the selected module graph. Its
	// driver must still stay outside consumer imports and linked applications.
	if surface != "consumer module graph" {
		excludedPaths = append(excludedPaths, "github.com/goravel/sqlite", "github.com/ncruces/go-sqlite3", "github.com/tetratelabs/wazero")
	}
	for _, candidate := range paths {
		for _, excluded := range excludedPaths {
			if candidate == excluded || strings.HasPrefix(candidate, excluded+"/") {
				t.Errorf("%s contains development dependency %s", surface, candidate)
			}
		}
	}
}

func distributionFileURL(directory string) string {
	name := filepath.ToSlash(directory)
	if !strings.HasPrefix(name, "/") {
		name = "/" + name // file:///C:/... on Windows.
	}
	return (&url.URL{Scheme: "file", Path: name}).String()
}

func writeDistribution(t *testing.T, directory, name string, contents []byte) {
	t.Helper()
	path := filepath.Join(directory, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, contents, 0644); err != nil {
		t.Fatal(err)
	}
}
