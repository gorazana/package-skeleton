// Package testsupport contains provider boundary fixtures. Runtime package code
// must not import it; use internal/testapp for a complete application boot.
package testsupport

import "github.com/goravel/framework/foundation"

// NewApplication returns an independent concrete application base for narrow
// provider adapters. Its initialized container supports bindings, instances and
// facade getters: unregistered optional facades, including MakeLog, return nil.
// An adapter can override Make, Singleton and paths to record provider behavior.
//
// This fixture does not build an application or register framework providers.
// Boot, Build, Start, Shutdown and application paths require Goravel's global
// lifecycle and are deliberately outside this fixture's supported methods.
// Container callbacks receive Goravel's global application; override Make when
// testing factories that must receive the boundary adapter instead.
func NewApplication() *foundation.Application {
	return &foundation.Application{Container: foundation.NewContainer()}
}
