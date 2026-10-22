package providers

import (
	"fmt"
	"path/filepath"

	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/packages"

	packageconfig "github.com/elcomware/goravel-package-skeleton/config"
	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/elcomware/goravel-package-skeleton/core/console/commands"
	packageservices "github.com/elcomware/goravel-package-skeleton/core/services"
	packagecontainer "github.com/elcomware/goravel-package-skeleton/internal/container"
	"github.com/elcomware/goravel-package-skeleton/internal/installation"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
	packageroutes "github.com/elcomware/goravel-package-skeleton/routes"
)

// SkeletonServiceProvider is the package's native Goravel lifecycle integration.
// Factory is an optional application hook; published application providers may
// also override the container binding after calling this provider's Register.
// Consumers register the root ServiceProvider, whose runtime identity includes
// the exact Go package identifier instead of the shared core/providers name.
type SkeletonServiceProvider struct {
	Factory func(foundation.Application, packageconfig.Options) (contracts.Service, error)
}

var _ foundation.ServiceProvider = (*SkeletonServiceProvider)(nil)

func (*SkeletonServiceProvider) Relationship() binding.Relationship {
	// Goravel ignores absent dependency bindings when ordering providers. If a
	// router is installed, this also lets its HTTP driver finish Boot first.
	return binding.Relationship{Bindings: []string{packagecontainer.Binding}, Dependencies: []string{binding.Config, binding.Route}}
}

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
		app.Publishes(metadata.Module, paths, metadata.Name+"-"+tag)
	}
	if opts.CommandsEnabled {
		app.Commands([]console.Command{
			commands.NewGreet(opts.CommandPrefix+":greet", func() (contracts.Service, error) { return packagecontainer.Resolve(app) }),
			commands.NewPublish(opts.CommandPrefix+":publish", host, app.MakeArtisan(), metadata.WithMigrations),
		})
	}
	if opts.RoutesEnabled {
		if err := packageroutes.Register(app.MakeRoute(), opts); err != nil {
			panic(err)
		}
	}
}
