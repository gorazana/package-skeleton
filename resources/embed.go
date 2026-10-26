// Package resources contains the package's bundled runtime resources.
package resources

import "embed"

//go:embed stubs
var bundled embed.FS

// ReadStub returns the bytes of a bundled stub, such as "skeleton.stub". The name
// is relative to the embedded stubs directory and uses slash-separated path
// elements. Missing or invalid paths return the embedded filesystem's error.
// The returned bytes belong to the caller and may be modified.
//
// ReadStub does not consult application overrides. The default greeting service
// performs that lookup before using bundled resources, which remain available
// without the package's source directory in a deployed binary.
func ReadStub(name string) ([]byte, error) {
	return bundled.ReadFile("stubs/" + name)
}
