package installation_test

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// Each application shape below is one native setup cannot safely rewrite. The
// installer must explain it and leave every bootstrap file byte-for-byte intact.
func TestSyncRefusesUnsupportedHostShapesWithoutMutation(t *testing.T) {
	resourceCollection(t)
	quoted := strconv.Quote(metadata.Module)
	cases := []struct {
		name   string
		layout string
		files  map[string]string
		want   string
	}{
		{"foundation alias", "modern", map[string]string{"bootstrap/app.go": strings.Replace(modernApp, `"github.com/goravel/framework/foundation"`, `fw "github.com/goravel/framework/foundation"`, 1)}, ""},
		{"go.mod syntax", "modern", map[string]string{"go.mod": "module"}, "parse application go.mod"},
		{"app syntax", "modern", map[string]string{"bootstrap/app.go": "package bootstrap\nfunc Boot( {"}, "parse"},
		{"migrations syntax", "modern", map[string]string{"bootstrap/migrations.go": "package bootstrap\nfunc ("}, "parse"},
		{"config syntax", "modern", map[string]string{"config/" + metadata.Name + ".go": "package config\nfunc ("}, "parse"},
		{"legacy config syntax", "modern", map[string]string{"config/app.go": "package config\nfunc ("}, "parse"},
		{"published provider package", "modern", map[string]string{"app/providers/" + metadata.Name + "_service_provider.go": "package wrong\ntype " + metadata.Provider + " struct{}\n"}, "must declare package providers"},
		{"published migration type", "modern", map[string]string{"database/migrations/" + fixtureMigrationFile: "package migrations\ntype Other struct{}\n"}, "must declare the exported Go type"},
		{"legacy without providers", "legacy", map[string]string{"config/app.go": "package config\nimport \"github.com/goravel/framework/facades\"\nfunc init() { facades.Config().Add(\"app\", map[string]any{\"name\": \"x\"}) }\n"}, "providers slice"},
		{"no bootstrap at all", "legacy", map[string]string{"config/app.go": ""}, ""},
		{"two WithProviders", "modern", map[string]string{"bootstrap/app.go": strings.Replace(modernApp, ".WithProviders(Providers)", ".WithProviders(Providers).WithProviders(Providers)", 1)}, "expected one native WithProviders"},
		{"helper not referenced", "modern", map[string]string{"bootstrap/app.go": strings.Replace(modernApp, "WithProviders(Providers)", "WithProviders(Other)", 1)}, "must reference Providers"},
		{"inline not a function", "modern", map[string]string{"bootstrap/app.go": strings.Replace(modernApp, "WithProviders(Providers)", "WithProviders(Other)", 1), "bootstrap/providers.go": ""}, "inline function"},
		{"helper without literal", "modern", map[string]string{"bootstrap/providers.go": "package bootstrap\nimport \"github.com/goravel/framework/contracts/foundation\"\nfunc Providers() []foundation.ServiceProvider { return list }\nvar list []foundation.ServiceProvider\n"}, "must directly return a slice literal"},
		{"shared alias", "modern", map[string]string{"bootstrap/providers.go": strings.Replace(modernProviders, "import (", "import (\n x \"example.com/one\"\n x \"example.com/two\"", 1)}, "is shared by"},
		{"dot import", "modern", map[string]string{"bootstrap/providers.go": strings.Replace(modernProviders, "import (", "import (\n . "+quoted, 1)}, "needs a named import"},
		{"shadowed alias", "modern", map[string]string{"bootstrap/providers.go": modernProviders + "\nvar " + metadata.Name + " = 1\n"}, "conflicts with the package import alias"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			host, root := fixture(t, tc.layout)
			for name, text := range tc.files {
				if text == "" {
					os.Remove(filepath.Join(root, name))
					continue
				}
				write(t, filepath.Join(root, name), text)
			}
			if tc.layout == "legacy" && tc.files["config/app.go"] == "" {
				os.Remove(filepath.Join(root, "config", "app.go"))
			}
			before := snapshot(t, root)
			err := host.Sync(false)
			if err == nil || tc.want != "" && !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want error containing %q", err, tc.want)
			}
			if after := snapshot(t, root); after != before {
				t.Fatal("refused setup changed the application")
			}
		})
	}
}

func snapshot(t *testing.T, root string) string {
	t.Helper()
	var out strings.Builder
	err := filepath.WalkDir(root, func(name string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := os.ReadFile(name)
		out.WriteString(name + "\n" + string(data) + "\n")
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestSetupRefusesUnsafePathsAndUnknownApplications(t *testing.T) {
	if err := (installation.Host{}).Sync(false); err == nil || !strings.Contains(err.Error(), "cannot determine the consuming application") {
		t.Fatalf("empty host: %v", err)
	}
	host, root := fixture(t, "modern")
	outside := t.TempDir()
	if err := os.Rename(filepath.Join(root, "bootstrap"), filepath.Join(outside, "bootstrap")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "bootstrap"), filepath.Join(root, "bootstrap")); err != nil {
		t.Skip(err)
	}
	if err := host.Sync(false); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("symlinked bootstrap: %v", err)
	}
	host, root = fixture(t, "modern")
	if err := makeFIFO(filepath.Join(root, "bootstrap", "migrations.go")); err == nil {
		if err := host.Sync(false); err == nil || !strings.Contains(err.Error(), "regular source file") {
			t.Fatalf("named pipe source: %v", err)
		}
	}
}

func TestSyncRemovesDuplicateRegistrationsAndUnusedPublishedProvider(t *testing.T) {
	host, root := fixture(t, "modern")
	providers := filepath.Join(root, "bootstrap", "providers.go")
	duplicate := strings.Replace(modernProviders, "import (", "import (\n "+metadata.Name+" "+strconv.Quote(metadata.Module), 1)
	duplicate = strings.Replace(duplicate, "&providers.AppServiceProvider{}", "&providers.AppServiceProvider{}, &"+metadata.Name+".ServiceProvider{}, &"+metadata.Name+".ServiceProvider{}", 1)
	write(t, providers, duplicate)
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, providers, metadata.Module, "ServiceProvider", 1)
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, providers, metadata.Module, "ServiceProvider", 0)
	assertCount(t, providers, hostModule+"/app/providers", "AppServiceProvider", 1)
}

func TestLegacyUninstallRemovesTheImportOnlyWhenUnused(t *testing.T) {
	host, root := fixture(t, "legacy")
	file := filepath.Join(root, "config", "app.go")
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	if alias := importAlias(t, file, metadata.Module); alias == "" {
		t.Fatal("legacy install did not import the package")
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if alias := importAlias(t, file, metadata.Module); alias != "" {
		t.Fatalf("unused legacy import retained as %q", alias)
	}
	assertCount(t, file, hostModule+"/app/providers", "AppServiceProvider", 1)
}

func TestMigrationRegistrationIsRemovedOnUninstall(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	migrations := filepath.Join(root, "bootstrap", "migrations.go")
	assertCount(t, migrations, metadata.Module+"/database/migrations", fixtureMigrationType, 1)
	// Opting out later unregisters the example without touching the provider.
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, migrations, metadata.Module+"/database/migrations", fixtureMigrationType, 0)
	assertCount(t, filepath.Join(root, "bootstrap", "providers.go"), metadata.Module, "ServiceProvider", 1)
}

// Real applications vary their bootstrap style. Each supported variant must be
// wired exactly once and unwired cleanly, leaving the application's own code.
func TestSyncHandlesBootstrapVariantsFromRealApplications(t *testing.T) {
	quoted := strconv.Quote(metadata.Module)
	for _, tc := range []struct {
		name, layout, file, source string
	}{
		{"boot as an expression statement", "modern", "bootstrap/app.go", `package bootstrap
import (
	contractsfoundation "github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/foundation"
)
var app contractsfoundation.Application
func Boot() {
	foundation.Setup().WithProviders(Providers).Start()
}
`},
		{"provider list with calls and unqualified literals", "modern", "bootstrap/providers.go", `package bootstrap
import (
	"github.com/goravel/framework/contracts/foundation"
	"example.com/host/app/providers"
)
type local struct{ foundation.ServiceProvider }
func custom() foundation.ServiceProvider { return &providers.AppServiceProvider{} }
func Providers() []foundation.ServiceProvider {
	return []foundation.ServiceProvider{custom(), &local{}, &providers.AppServiceProvider{}}
}
`},
		{"legacy config with other sections", "legacy", "config/app.go", `package config
import (
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/facades"
	"example.com/host/app/providers"
)
func init() {
	config := facades.Config()
	config.Add("database", map[string]any{"default": "sqlite"})
	facades.Config().Add("cache", map[string]any{})
	config.Add("app", map[string]any{
		"name":      "host",
		"providers": []foundation.ServiceProvider{&providers.AppServiceProvider{}},
	})
}
`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host, root := fixture(t, tc.layout)
			file := filepath.Join(root, filepath.FromSlash(tc.file))
			write(t, file, tc.source)
			registrations := filepath.Join(root, "bootstrap", "providers.go")
			if tc.layout == "legacy" {
				registrations = file
			}
			original := strings.Count(read(t, registrations), "&providers.AppServiceProvider{}")
			for range 2 {
				if err := host.Sync(false); err != nil {
					t.Fatal(err)
				}
			}
			assertCount(t, registrations, metadata.Module, "ServiceProvider", 1)
			if err := host.Uninstall(); err != nil {
				t.Fatal(err)
			}
			assertCount(t, registrations, metadata.Module, "ServiceProvider", 0)
			// The application's own literals (including any in helper functions)
			// are untouched: the count after uninstall equals the original.
			assertCount(t, registrations, hostModule+"/app/providers", "AppServiceProvider", original)
			if strings.Contains(read(t, registrations), quoted) {
				t.Fatal("uninstall left the package import behind")
			}
		})
	}
}

// Published providers can embed the package provider in several ways. Only a
// direct embedding of the package's ServiceProvider carries its configuration.
func TestPublishedProviderEmbeddingVariants(t *testing.T) {
	quoted := strconv.Quote(metadata.Module)
	for _, tc := range []struct{ name, source string }{
		{"named field instead of embedding", "package providers\nimport extension " + quoted + "\ntype " + metadata.Provider + " struct{ inner extension.ServiceProvider }\n"},
		{"embeds an unrelated type", "package providers\nimport \"sync\"\ntype " + metadata.Provider + " struct{ sync.Mutex }\n"},
		{"defined from another type", "package providers\nimport extension " + quoted + "\ntype " + metadata.Provider + " extension.ServiceProvider\n"},
		{"other declarations first", "package providers\nconst Version = 1\ntype Other struct{}\ntype " + metadata.Provider + " struct{}\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			host, root := fixture(t, "modern")
			write(t, host.ProviderFile, tc.source)
			if err := host.Sync(false); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(root, "bootstrap", "providers.go")
			assertCount(t, file, hostModule+"/app/providers", metadata.Provider, 1)
			assertCount(t, file, metadata.Module, "ServiceProvider", 0)
			if read(t, host.ProviderFile) != tc.source {
				t.Fatal("setup modified the application's published provider")
			}
		})
	}
}
