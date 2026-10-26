// Package providers implements the package's native Goravel lifecycle hooks.
// Consumers register the root package's ServiceProvider to retain the package
// identity used by Goravel installation and provider replacement.
package providers

import (
	"fmt"
	"path/filepath"

	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/packages"

	packageconfig "github.com/gorazana/package-skeleton/config"
	"github.com/gorazana/package-skeleton/contracts"
	"github.com/gorazana/package-skeleton/core/console/commands"
	packageservices "github.com/gorazana/package-skeleton/core/services"
	packagecontainer "github.com/gorazana/package-skeleton/internal/container"
	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	packageroutes "github.com/gorazana/package-skeleton/routes"
)

// SkeletonServiceProvider is the package's native Goravel lifecycle integration.
// Factory is an optional application hook; published application providers may
// also override the container binding after calling this provider's Register.
// Consumers register the root ServiceProvider, whose runtime identity includes
// the exact Go package identifier instead of the shared core/providers name.
type SkeletonServiceProvider struct {
	// Factory replaces the default service constructor when the singleton is
	// first resolved. It receives the host application and validated options
	// with a relative StubPath resolved against the application base directory.
	// Nil selects the bundled constructor. A factory must return a non-nil
	// contracts.Service or an error; its error propagates through resolution.
	// Configure this hook before Register and do not mutate it concurrently.
	Factory func(foundation.Application, packageconfig.Options) (contracts.Service, error)
}

var _ foundation.ServiceProvider = (*SkeletonServiceProvider)(nil)

// Relationship declares the service binding and ordering after native Config
// and Route providers when those dependencies exist. It does not install them.
func (*SkeletonServiceProvider) Relationship() binding.Relationship {
	// Goravel ignores absent dependency bindings when ordering providers. If a
	// router is installed, this also lets its HTTP driver finish Boot first.
	return binding.Relationship{Bindings: []string{packagecontainer.Binding}, Dependencies: []string{binding.Config, binding.Route}}
}

// Register installs a lazy singleton factory in app under the package binding.
// Configuration is loaded and validated on resolution, not during this method.
// The host owns singleton lifetime and may register a replacement afterward;
// use app.Fresh when replacing an instance that has already been resolved.
func (p *SkeletonServiceProvider) Register(app foundation.Application) {
	app.Singleton(packagecontainer.Binding, func(app foundation.Application) (any, error) {
		opts, err := packageconfig.LoadOptions(app.MakeConfig())
		if err != nil {
			return nil, err
		}
		if opts.StubPath != "" && !filepath.IsAbs(opts.StubPath) {
			opts.StubPath = app.BasePath(opts.StubPath)
		}
		if p.Factory != nil {
			return p.Factory(app, opts)
		}
		return packageservices.New(opts)
	})
}

// Boot registers config, provider, stub and migration publication groups, plus
// the commands and HTTP routes enabled by current options. Invalid configuration,
// publication-path setup or enabled route setup panics to stop application boot.
// It neither executes migrations nor opens a package-owned database. Call it
// through the root provider during normal host startup, not per request.
func (*SkeletonServiceProvider) Boot(app foundation.Application) {
	opts, err := packageconfig.LoadOptions(app.MakeConfig())
	if err != nil {
		panic(err)
	}
	host, err := installation.New(packages.Paths(), opts.StubPath)
	if err != nil {
		panic(fmt.Errorf("initialize %s package resources: %w", metadata.Name, err))
	}
	for tag, paths := range host.Groups() {
		if !metadata.CanPublish(tag) {
			continue
		}
		app.Publishes(metadata.Module, paths, metadata.Name+"-"+tag)
	}
	if opts.CommandsEnabled {
		app.Commands([]console.Command{
			commands.NewGreet(opts.CommandPrefix+":greet", func() (contracts.Service, error) { return packagecontainer.Resolve(app) }),
			commands.NewPublish(opts.CommandPrefix+":publish", host, app.MakeArtisan(), metadata.WithMigrations),
			commands.NewAdopt(opts.CommandPrefix+":adopt", host),
		})
	}
	if opts.RoutesEnabled {
		if err := packageroutes.Register(app.MakeRoute(), opts); err != nil {
			panic(err)
		}
	}
}
