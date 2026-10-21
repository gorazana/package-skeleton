// Package resources contains the package's bundled runtime resources.
package resources

import "embed"

//go:embed stubs
var bundled embed.FS

// ReadStub returns a bundled default. Application-first lookup belongs to the
// internal resource loader; embedding keeps defaults available in deployed binaries.
func ReadStub(name string) ([]byte, error) {
	return bundled.ReadFile("stubs/" + name)
}
