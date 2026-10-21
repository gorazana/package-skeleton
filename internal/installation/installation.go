// Package installation synchronizes native Goravel package registrations.
package installation

import (
	"fmt"
	"path/filepath"

	"github.com/goravel/framework/contracts/packages"
	packagepaths "github.com/goravel/framework/packages/paths"
	"github.com/goravel/framework/support"

	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// Host describes publication targets in the consuming application. Construction
// is source-independent so a compiled application can boot without its source.
// Validate, Sync, and Uninstall require the application's source checkout.
type Host struct {
	Module        string
	ConfigFile    string
	ProviderFile  string
	MigrationFile string
	StubDirectory string

	root            string
	bootstrap       string
	legacy          string
	providerImport  string
	migrationImport string
}

// New resolves the application's native configured paths without reading files.
func New(paths packages.Paths, stubDirectory string) (Host, error) {
	if paths == nil {
		return Host{}, fmt.Errorf("application package paths are required")
	}
	root := paths.Main().Abs()
	// Goravel allows Providers to be configured independently of App. The
	// packages.Paths interface has no Providers accessor in framework v1.18.
	providers := packagepaths.NewPath(support.Config.Paths.Providers, paths.Main().Import(), false)
	if stubDirectory == "" {
		stubDirectory = filepath.Join("stubs", metadata.Name)
	}
	if !filepath.IsAbs(stubDirectory) {
		stubDirectory = filepath.Join(root, stubDirectory)
	}
	return Host{
		Module:          paths.Main().Import(),
		ConfigFile:      paths.Config().Abs(metadata.Name + ".go"),
		ProviderFile:    providers.Abs(metadata.Name + "_service_provider.go"),
		MigrationFile:   paths.Migrations().Abs(metadata.MigrationFile),
		StubDirectory:   filepath.Clean(stubDirectory),
		root:            root,
		bootstrap:       paths.Bootstrap().Abs(),
		legacy:          paths.Config().Abs("app.go"),
		providerImport:  providers.Import(),
		migrationImport: paths.Migrations().Import(),
	}, nil
}

// Groups returns native app.Publishes mappings, keyed by short group name.
// Source paths are relative to the package directory; targets are absolute.
func (h Host) Groups() map[string]map[string]string {
	return map[string]map[string]string{
		"config":     {"resources/publish/config.go.stub": h.ConfigFile},
		"provider":   {"resources/publish/provider.go.stub": h.ProviderFile},
		"stubs":      {"internal/resources/stubs/greeting.stub": filepath.Join(h.StubDirectory, "greeting.stub")},
		"migrations": {"database/migrations/" + metadata.MigrationFile: h.MigrationFile},
	}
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

// Sync selects exactly one provider and, when opted in, one example migration.
// It never copies published resources or executes database migrations.
func (h Host) Sync(withMigrations bool) error {
	return h.synchronize(withMigrations, false)
}

// Uninstall removes this package's registrations and retains published files.
func (h Host) Uninstall() error {
	return h.synchronize(false, true)
}
