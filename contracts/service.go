// Package contracts defines replaceable Goravel package services.
package contracts

import "errors"

// ErrDisabled identifies application configuration that disables the service.
var ErrDisabled = errors.New("package service is disabled by application configuration")

// Service is the package's deliberately small, application-replaceable API.
// Replace the greeting example with your package's domain operations.
type Service interface {
	Greet(name string) (string, error)
}
