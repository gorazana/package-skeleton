package skeleton

import (
	"fmt"
	"path/filepath"

	"github.com/goravel/framework/contracts/binding"
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/foundation"
	"github.com/goravel/framework/packages"

	"github.com/elcomware/goravel-package-skeleton/commands"
	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/elcomware/goravel-package-skeleton/internal/installation"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

const Binding = metadata.Binding

// ServiceProvider is the package's native Goravel lifecycle integration.
// Factory is an optional application hook; published application providers may
// also override the container binding after calling this provider's Register.
type ServiceProvider struct {
	Factory func(foundation.Application, Options) (contracts.Service, error)
}

var _ foundation.ServiceProvider = (*ServiceProvider)(nil)

func (*ServiceProvider) Relationship() binding.Relationship {
	return binding.Relationship{Bindings: []string{Binding}, Dependencies: []string{binding.Config}}
}

func (p *ServiceProvider) Register(app foundation.Application) {
	app.Singleton(Binding, func(app foundation.Application) (any, error) {
		opts, err := LoadOptions(app.MakeConfig())
		if err != nil {
			return nil, err
		}
		if opts.StubPath != "" && !filepath.IsAbs(opts.StubPath) {
			opts.StubPath = app.BasePath(opts.StubPath)
		}
		if p.Factory != nil {
			return p.Factory(app, opts)
		}
		return New(opts)
	})
}

func (*ServiceProvider) Boot(app foundation.Application) {
	opts, err := LoadOptions(app.MakeConfig())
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
			commands.NewGreet(opts.CommandPrefix+":greet", func() (contracts.Service, error) { return Resolve(app) }),
			commands.NewPublish(opts.CommandPrefix+":publish", host, app.MakeArtisan(), metadata.WithMigrations),
		})
	}
}

// Resolve obtains the application's selected implementation. It returns errors
// rather than hiding missing registration or a binding with the wrong contract.
func Resolve(app foundation.Application) (contracts.Service, error) {
	if app == nil {
		return nil, fmt.Errorf("resolve %s: application is nil", metadata.Name)
	}
	instance, err := app.Make(Binding)
	if err != nil {
		return nil, fmt.Errorf("resolve %s: %w", metadata.Name, err)
	}
	service, ok := instance.(contracts.Service)
	if !ok || service == nil {
		return nil, fmt.Errorf("binding %s must implement contracts.Service", Binding)
	}
	return service, nil
}
