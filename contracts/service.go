// Package contracts defines replaceable Goravel package services.
package contracts

// Service is the package's deliberately small, application-replaceable API.
// Replace the greeting example with your package's domain operations.
type Service interface {
	Greet(name string) (string, error)
}
