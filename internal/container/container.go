// Package container owns typed service lookup without importing the package entry point.
package container

import (
	"fmt"
	"reflect"

	"github.com/goravel/framework/contracts/foundation"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

const Binding = metadata.Binding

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
	if !ok || nilService(service) {
		return nil, fmt.Errorf("binding %s must implement contracts.Service and be non-nil", Binding)
	}
	return service, nil
}

func nilService(service contracts.Service) bool {
	value := reflect.ValueOf(service)
	switch value.Kind() {
	case reflect.Invalid:
		return true
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
