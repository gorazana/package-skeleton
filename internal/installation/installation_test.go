package installation_test

import (
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/goravel/framework/packages"
	"github.com/goravel/framework/support"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

const hostModule = "example.com/host"

const modernApp = `package bootstrap
import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"
)
func Boot() contractsfoundation.Application {
	return foundation.Setup().WithProviders(Providers).Start()
}
`

const modernProviders = `package bootstrap
import (
	"github.com/goravel/framework/contracts/foundation"
	"example.com/host/app/providers"
)
func Providers() []foundation.ServiceProvider {
	return []foundation.ServiceProvider{&providers.AppServiceProvider{}}
}
`

const legacyApp = `package config
import (
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/facades"
	"example.com/host/app/providers"
)
func init() {
	config := facades.Config()
	config.Add("app", map[string]any{
		"providers": []foundation.ServiceProvider{&providers.AppServiceProvider{}},
	})
}
`

func TestNewAndGroupsDoNotRequireApplicationSources(t *testing.T) {
	resourceCollection(t)
	root := nativeRoot(t)
	host, err := installation.New(packages.Paths(hostModule), "custom/stubs")
	if err != nil {
		t.Fatal(err)
	}
	if host.Module != hostModule || host.StubDirectory != filepath.Join(root, "custom", "stubs") {
		t.Fatalf("unexpected host paths: %#v", host)
	}
	groups := host.Groups()
	want := map[string]map[string]string{
		"config":   {"config/skeleton.go.stub": filepath.Join(root, "config", "skeleton.go")},
		"provider": {"resources/publish/provider.go.stub": filepath.Join(root, "app", "providers", "skeleton_service_provider.go")},
		"stubs": {
			"resources/stubs/message.stub":        filepath.Join(root, "custom/stubs/message.stub"),
			"resources/stubs/nested/options.stub": filepath.Join(root, "custom/stubs/nested/options.stub"),
		},
		"migrations": {
			"database/migrations/create_accounts.go":    filepath.Join(root, "database/migrations/create_accounts.go"),
			"database/migrations/add_account_status.go": filepath.Join(root, "database/migrations/add_account_status.go"),
		},
	}
	for group, paths := range want {
		for source, target := range paths {
			if groups[group][source] != target {
				t.Errorf("group %s source %s = %q, want %q", group, source, groups[group][source], target)
			}
		}
	}
	if err := host.Validate(); err == nil {
		t.Fatal("Validate accepted a directory without go.mod")
	}
}

func TestSyncModernIsIdempotentAndPreservesCustomFiles(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	config := "package config\n// Keep this application customization.\n"
	write(t, host.ConfigFile, config)
	stub := filepath.Join(host.StubDirectory, filepath.FromSlash(host.Stubs[0]))
	write(t, stub, "host-owned-resource-marker")
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	providerFile := filepath.Join(root, "bootstrap", "providers.go")
	first := read(t, providerFile)
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, providerFile, metadata.Module, "ServiceProvider", 1)
	assertCount(t, providerFile, hostModule+"/app/providers", "AppServiceProvider", 1)
	if first != read(t, providerFile) {
		t.Fatal("repeated Sync changed the provider file")
	}
	if read(t, host.ConfigFile) != config || read(t, stub) != "host-owned-resource-marker" {
		t.Fatal("Sync changed published application resources")
	}
	if _, err := os.Stat(filepath.Join(root, "bootstrap", "migrations.go")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("disabled migration integration created a helper: %v", err)
	}
}

func TestSyncSelectsPublishedProviderAndUninstallPreservesApplication(t *testing.T) {
	host, root := fixture(t, "modern")
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	published := "package providers\n// Application owned.\ntype SkeletonServiceProvider struct{}\n"
	write(t, host.ProviderFile, published)
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "bootstrap", "providers.go")
	assertCount(t, file, metadata.Module, "ServiceProvider", 0)
	assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 1)
	assertCount(t, file, hostModule+"/app/providers", "AppServiceProvider", 1)
	for range 2 {
		if err := host.Uninstall(); err != nil {
			t.Fatal(err)
		}
	}
	assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 0)
	assertCount(t, file, hostModule+"/app/providers", "AppServiceProvider", 1)
	if read(t, host.ProviderFile) != published {
		t.Fatal("Uninstall changed the published provider")
	}
}

func TestSyncUsesNativeConfiguredProviderDirectory(t *testing.T) {
	_, root := fixture(t, "modern")
	previous := support.Config.Paths.Providers
	support.Config.Paths.Providers = "custom/providers"
	t.Cleanup(func() { support.Config.Paths.Providers = previous })
	host, err := installation.New(packages.Paths(hostModule), "stubs/skeleton")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "custom", "providers", metadata.Name+"_service_provider.go")
	if host.ProviderFile != want {
		t.Fatalf("provider target = %q, want native configured path %q", host.ProviderFile, want)
	}
	published := "package providers\ntype " + metadata.Provider + " struct{}\n"
	write(t, want, published)
	for range 2 {
		if err := host.Sync(false); err != nil {
			t.Fatal(err)
		}
	}
	file := filepath.Join(root, "bootstrap", "providers.go")
	assertCount(t, file, hostModule+"/custom/providers", metadata.Provider, 1)
	assertCount(t, file, metadata.Module, "ServiceProvider", 0)
	assertCount(t, file, hostModule+"/app/providers", "AppServiceProvider", 1)
	if _, err := os.Stat(filepath.Join(root, "app", "providers", metadata.Name+"_service_provider.go")); !os.IsNotExist(err) {
		t.Fatalf("unexpected provider in default directory: %v", err)
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if read(t, want) != published {
		t.Fatal("uninstall changed the custom provider")
	}
}

func TestSyncReusesExistingAliasAndPreservesUnrelatedReference(t *testing.T) {
	host, root := fixture(t, "modern")
	file := filepath.Join(root, "bootstrap", "providers.go")
	source := strings.Replace(modernProviders, "import (", "import (\n ext "+strconv.Quote(metadata.Module), 1)
	source += "\nvar PackageBinding = ext.Binding\n"
	write(t, file, source)
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, metadata.Module, "ServiceProvider", 1)
	if alias := importAlias(t, file, metadata.Module); alias != "ext" {
		t.Fatalf("existing import alias changed to %q", alias)
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if alias := importAlias(t, file, metadata.Module); alias != "ext" {
		t.Fatalf("Uninstall removed an import needed by application code: %q", alias)
	}
}

func TestSyncMigrationOptInAndPublishedReplacement(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "bootstrap", "migrations.go")
	assertCount(t, file, metadata.Module+"/database/migrations", fixtureMigrationType, 1)
	published := "package migrations\ntype CreateAccounts struct{}\n"
	write(t, host.Migrations[0].File, published)
	for range 2 {
		if err := host.Sync(false); err != nil {
			t.Fatal(err)
		}
	}
	assertCount(t, file, metadata.Module+"/database/migrations", fixtureMigrationType, 0)
	assertCount(t, file, hostModule+"/database/migrations", fixtureMigrationType, 1)
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, hostModule+"/database/migrations", fixtureMigrationType, 0)
	if read(t, host.Migrations[0].File) != published {
		t.Fatal("Uninstall changed the published migration")
	}
}

func TestSyncLegacyProvider(t *testing.T) {
	host, root := fixture(t, "legacy")
	file := filepath.Join(root, "config", "app.go")
	for range 2 {
		if err := host.Sync(false); err != nil {
			t.Fatal(err)
		}
	}
	assertCount(t, file, metadata.Module, "ServiceProvider", 1)
	write(t, host.ProviderFile, "package providers\ntype SkeletonServiceProvider struct{}\n")
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, metadata.Module, "ServiceProvider", 0)
	assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 1)
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 0)
	assertCount(t, file, hostModule+"/app/providers", "AppServiceProvider", 1)
}

func TestSyncInlineProviderAndMissingHelper(t *testing.T) {
	for _, inline := range []bool{false, true} {
		t.Run(strconv.FormatBool(inline), func(t *testing.T) {
			host, root := fixture(t, "modern")
			if err := os.Remove(filepath.Join(root, "bootstrap", "providers.go")); err != nil {
				t.Fatal(err)
			}
			source := strings.Replace(modernApp, ".WithProviders(Providers)", "", 1)
			file := filepath.Join(root, "bootstrap", "providers.go")
			if inline {
				source = strings.Replace(modernApp, "WithProviders(Providers)", "WithProviders(func() []contractsfoundation.ServiceProvider { return []contractsfoundation.ServiceProvider{} })", 1)
				file = filepath.Join(root, "bootstrap", "app.go")
			}
			write(t, filepath.Join(root, "bootstrap", "app.go"), source)
			for range 2 {
				if err := host.Sync(false); err != nil {
					t.Fatal(err)
				}
			}
			assertCount(t, file, metadata.Module, "ServiceProvider", 1)
			if err := host.Uninstall(); err != nil {
				t.Fatal(err)
			}
			assertCount(t, file, metadata.Module, "ServiceProvider", 0)
		})
	}
}

func TestSyncRejectsMalformedInputBeforeMutation(t *testing.T) {
	resourceCollection(t)
	cases := []struct{ name, target, source string }{
		{"host syntax", "bootstrap/providers.go", "package bootstrap\nfunc Providers( {"},
		{"published provider syntax", "app/providers/skeleton_service_provider.go", "package providers\ntype SkeletonServiceProvider {"},
		{"published provider missing type", "app/providers/skeleton_service_provider.go", "package providers\ntype WrongProvider struct{}"},
		{"published migration syntax", "database/migrations/create_accounts.go", "package migrations\ntype CreateAccounts {"},
		{"alias conflict", "bootstrap/providers.go", strings.Replace(modernProviders, "import (", "import (\n skeleton \"example.com/unrelated\"", 1)},
		{"module mismatch", "go.mod", "module example.com/other\n\ngo 1.25.0\n"},
		{"unsupported bootstrap", "bootstrap/app.go", "package bootstrap\nfunc Boot() {}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host, root := fixture(t, "modern")
			write(t, filepath.Join(root, tc.target), tc.source)
			app := read(t, filepath.Join(root, "bootstrap", "app.go"))
			providers := read(t, filepath.Join(root, "bootstrap", "providers.go"))
			if err := host.Sync(false); err == nil {
				t.Fatal("Sync accepted malformed input")
			}
			if read(t, filepath.Join(root, "bootstrap", "app.go")) != app || read(t, filepath.Join(root, "bootstrap", "providers.go")) != providers {
				t.Fatal("Sync changed bootstrap files before reporting malformed input")
			}
		})
	}
}

func TestSyncRejectsLegacyMigrationBeforeMutation(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "legacy")
	file := filepath.Join(root, "config", "app.go")
	before := read(t, file)
	if err := host.Sync(true); err == nil {
		t.Fatal("Sync enabled modern migration wiring in a legacy application")
	}
	if read(t, file) != before {
		t.Fatal("Sync changed providers before rejecting migration wiring")
	}
}

func TestValidateRejectsOutsideHostPublicationDirectory(t *testing.T) {
	_, _ = fixture(t, "modern")
	host, err := installation.New(packages.Paths(hostModule), t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := host.Validate(); err == nil {
		t.Fatal("Validate accepted a publication directory outside the application")
	}
}

func TestValidateRejectsDisconnectedProviderHelper(t *testing.T) {
	host, root := fixture(t, "modern")
	source := strings.Replace(modernApp, ".WithProviders(Providers)", "", 1)
	source += "\nfunc detached() { unrelated.WithProviders(Providers) }\n"
	write(t, filepath.Join(root, "bootstrap", "app.go"), source)
	if err := host.Validate(); err == nil {
		t.Fatal("Validate treated a disconnected WithProviders call as active bootstrap wiring")
	}
}

func TestValidateRejectsUnsupportedNativeHelperWithoutChangingFiles(t *testing.T) {
	host, root := fixture(t, "modern")
	file := filepath.Join(root, "bootstrap", "providers.go")
	source := strings.Replace(modernProviders, `"github.com/goravel/framework/contracts/foundation"`, `cf "github.com/goravel/framework/contracts/foundation"`, 1)
	source = strings.ReplaceAll(source, "foundation.ServiceProvider", "cf.ServiceProvider")
	write(t, file, source)
	if err := host.Validate(); err == nil {
		t.Fatal("Validate accepted a helper alias that native Goravel cannot modify")
	}
	if read(t, file) != source {
		t.Fatal("Validate modified the application helper")
	}
}

func TestUninstallPreservesUnrelatedMigration(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	write(t, filepath.Join(root, "bootstrap", "app.go"), strings.Replace(modernApp, ".Start()", ".WithMigrations(Migrations).Start()", 1))
	file := filepath.Join(root, "bootstrap", "migrations.go")
	write(t, file, `package bootstrap
import (
 "github.com/goravel/framework/contracts/database/schema"
 "example.com/host/database/migrations"
)
func Migrations() []schema.Migration {
 return []schema.Migration{&migrations.ApplicationMigration{}}
}
`)
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	write(t, host.Migrations[0].File, "package migrations\ntype CreateAccounts struct{}\n")
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, hostModule+"/database/migrations", "ApplicationMigration", 1)
	assertCount(t, file, hostModule+"/database/migrations", fixtureMigrationType, 0)
}

func fixture(t *testing.T, layout string) (installation.Host, string) {
	t.Helper()
	root := nativeRoot(t)
	write(t, filepath.Join(root, "go.mod"), "module "+hostModule+"\n\ngo 1.25.0\n")
	if layout == "modern" {
		write(t, filepath.Join(root, "bootstrap", "app.go"), modernApp)
		write(t, filepath.Join(root, "bootstrap", "providers.go"), modernProviders)
	} else {
		write(t, filepath.Join(root, "config", "app.go"), legacyApp)
	}
	host, err := installation.New(packages.Paths(hostModule), "stubs/skeleton")
	if err != nil {
		t.Fatal(err)
	}
	return host, root
}

func nativeRoot(t *testing.T) string {
	t.Helper()
	previous := support.RelativePath
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	support.RelativePath = root
	t.Cleanup(func() { support.RelativePath = previous })
	return root
}

func write(t *testing.T, name, source string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func parse(t *testing.T, name string) *ast.File {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.AllErrors)
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func importAlias(t *testing.T, file, importPath string) string {
	t.Helper()
	for _, spec := range parse(t, file).Imports {
		p, _ := strconv.Unquote(spec.Path.Value)
		if p == importPath {
			if spec.Name != nil {
				return spec.Name.Name
			}
			if p == metadata.Module {
				return metadata.Name
			}
			return filepath.Base(p)
		}
	}
	return ""
}

func assertCount(t *testing.T, file, importPath, typeName string, want int) {
	t.Helper()
	alias := importAlias(t, file, importPath)
	count := 0
	ast.Inspect(parse(t, file), func(node ast.Node) bool {
		literal, ok := node.(*ast.CompositeLit)
		if !ok {
			return true
		}
		selector, ok := literal.Type.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := selector.X.(*ast.Ident)
		if ok && ident.Name == alias && selector.Sel.Name == typeName {
			count++
		}
		return true
	})
	if count != want {
		t.Fatalf("%s: found %d %s.%s registrations, want %d\n%s", file, count, importPath, typeName, want, read(t, file))
	}
}

func TestSyncPreservesConfiguredProviderLiteral(t *testing.T) {
	for _, layout := range []string{"modern", "legacy"} {
		t.Run(layout, func(t *testing.T) {
			host, root := fixture(t, layout)
			file := filepath.Join(root, "bootstrap", "providers.go")
			input := modernProviders
			if layout == "legacy" {
				file = filepath.Join(root, "config", "app.go")
				input = legacyApp
			}
			input = strings.Replace(input, "import (", "import (\n ext "+strconv.Quote(metadata.Module), 1)
			input = strings.Replace(input, "&providers.AppServiceProvider{}", "&providers.AppServiceProvider{}, &ext.ServiceProvider{Factory: customFactory}", 1)
			write(t, file, input)
			for range 2 {
				if err := host.Sync(false); err != nil {
					t.Fatal(err)
				}
			}
			assertCount(t, file, metadata.Module, "ServiceProvider", 1)
			if !strings.Contains(read(t, file), "Factory: customFactory") {
				t.Fatal("configured callback lost")
			}
			if err := host.Uninstall(); err != nil {
				t.Fatal(err)
			}
			assertCount(t, file, metadata.Module, "ServiceProvider", 0)
		})
	}
}
