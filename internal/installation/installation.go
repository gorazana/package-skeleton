// Package installation synchronizes native Goravel package registrations.
package installation

import (
	"fmt"
	"path/filepath"

	"github.com/goravel/framework/contracts/packages"
	packagepaths "github.com/goravel/framework/packages/paths"
	"github.com/goravel/framework/support"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

// Host describes publication targets in the consuming application. Construction
// is source-independent so a compiled application can boot without its source.
// Validate, Sync, and Uninstall require the application's source checkout.
type Host struct {
	Module       string
	ConfigFile   string
	ProviderFile string
	// MigrationFile retains the first target for compatibility. Migrations is
	// authoritative; use it for packages with zero or multiple migrations.
	MigrationFile string
	Migrations    []MigrationTarget
	Stubs         []string
	StubDirectory string

	root            string
	bootstrap       string
	legacy          string
	providerImport  string
	migrationImport string
}

// MigrationTarget associates an exported Go type with its absolute host path.
type MigrationTarget struct{ Type, File string }

// New resolves the application's native configured paths without reading files.
func New(paths packages.Paths, stubDirectory string) (Host, error) {
	if paths == nil {
		return Host{}, fmt.Errorf("application package paths are required")
	}
	root := paths.Main().Abs()
	// Goravel v1.18 configures Providers separately, without a Paths accessor.
	providers := packagepaths.NewPath(support.Config.Paths.Providers, paths.Main().Import(), false)
	if stubDirectory == "" {
		stubDirectory = filepath.Join("stubs", metadata.Name)
	}
	if !filepath.IsAbs(stubDirectory) {
		stubDirectory = filepath.Join(root, stubDirectory)
	}
	targets := make([]MigrationTarget, 0, len(metadata.Migrations))
	for _, migration := range metadata.Migrations {
		if filepath.Base(migration.File) != migration.File {
			return Host{}, fmt.Errorf("migration declaration needs a source filename: %q", migration.File)
		}
		targets = append(targets, MigrationTarget{Type: migration.Type, File: paths.Migrations().Abs(migration.File)})
	}
	first := ""
	if len(targets) > 0 {
		first = targets[0].File
	}
	host := Host{
		Module:          paths.Main().Import(),
		ConfigFile:      paths.Config().Abs(metadata.Name + ".go"),
		ProviderFile:    providers.Abs(metadata.Name + "_service_provider.go"),
		MigrationFile:   first,
		Migrations:      targets,
		Stubs:           append([]string(nil), metadata.Stubs...),
		StubDirectory:   filepath.Clean(stubDirectory),
		root:            root,
		bootstrap:       paths.Bootstrap().Abs(),
		legacy:          paths.Config().Abs("app.go"),
		providerImport:  providers.Import(),
		migrationImport: paths.Migrations().Import(),
	}
	if err := host.validateResources(); err != nil {
		return Host{}, err
	}
	return host, nil
}

// Groups returns native app.Publishes mappings, keyed by short group name.
// Source paths are relative to the package directory; targets are absolute.
func (h Host) Groups() map[string]map[string]string {
	groups := map[string]map[string]string{
		"config":     {"config/" + metadata.Name + ".go.stub": h.ConfigFile},
		"provider":   {"resources/publish/provider.go.stub": h.ProviderFile},
		"stubs":      {},
		"migrations": {},
	}
	for _, name := range h.Stubs {
		groups["stubs"]["resources/stubs/"+name] = filepath.Join(h.StubDirectory, filepath.FromSlash(name))
	}
	for _, migration := range h.Migrations {
		groups["migrations"]["database/migrations/"+filepath.Base(migration.File)] = migration.File
	}
	return groups
}

// Validate preflights the source layout, publication targets, Go syntax and
// import aliases. Missing published overrides are valid.
func (h Host) Validate() error {
	return h.transform(metadata.WithMigrations, false, false)
}

// ValidateMigrations also checks that the host supports native migration wiring.
// Publication commands should call it before publishing the migrations group.
func (h Host) ValidateMigrations() error {
	return h.transform(true, false, false)
}

// Sync selects one provider and each declared migration independently.
// Published host migrations take precedence; bundled migrations require opt-in.
// It never copies published resources or executes database migrations.
func (h Host) Sync(withMigrations bool) error {
	return h.synchronize(withMigrations, false)
}

// Uninstall removes this package's registrations and retains published files.
func (h Host) Uninstall() error {
	return h.synchronize(false, true)
}
