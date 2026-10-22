// Package skeleton is a native, configurable Goravel extension template.
package skeleton

import (
	contractsconfig "github.com/goravel/framework/contracts/config"
	"github.com/goravel/framework/contracts/foundation"

	packageconfig "github.com/elcomware/goravel-package-skeleton/config"
	"github.com/elcomware/goravel-package-skeleton/contracts"
	packageservices "github.com/elcomware/goravel-package-skeleton/core/services"
	packagecontainer "github.com/elcomware/goravel-package-skeleton/internal/container"
)

const Binding = packagecontainer.Binding

// Options and Service expose the public API while implementations stay in their
// conventional package directories.
type Options = packageconfig.Options
type Service = packageservices.Service

var ErrDisabled = contracts.ErrDisabled

func DefaultOptions() Options {
	return packageconfig.DefaultOptions()
}

func LoadOptions(configuration contractsconfig.Config) (Options, error) {
	return packageconfig.LoadOptions(configuration)
}

func New(options Options) (contracts.Service, error) {
	return packageservices.New(options)
}

// Resolve obtains the application's selected implementation and returns errors
// for absent or invalid bindings. Facade users share this same container lookup.
func Resolve(app foundation.Application) (contracts.Service, error) {
	return packagecontainer.Resolve(app)
}
