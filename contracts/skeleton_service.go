// Package contracts defines the service boundary shared by application code,
// the package facade, HTTP handlers and console commands. Implementations can
// be selected through the host's container or the package provider's Factory.
package contracts

import "errors"

// ErrDisabled identifies application configuration that disables the default
// service. Callers can use errors.Is; package HTTP handlers map it to status 503.
var ErrDisabled = errors.New("package service is disabled by application configuration")

// Service is the package's deliberately small, application-replaceable API.
// The native provider normally shares one implementation across callers, so a
// replacement must manage any mutable state safely for concurrent use. Replace
// the greeting example with your package's domain operations when generating
// a package from this template.
type Service interface {
	// Greet renders a greeting for name. The default implementation trims name,
	// substitutes its configured default for blank input and enforces its rune
	// limit. It returns an empty string with ErrDisabled, input-length errors,
	// or resource/template errors. Successful output is text, not HTML-escaped.
	Greet(name string) (string, error)
}
