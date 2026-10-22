// Package services implements the default greeting service using validated
// configuration and application-first, embedded-fallback template lookup.
// Application integrations should depend on contracts.Service so the host can
// replace this implementation through its Goravel container.
package services

import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"unicode/utf8"

	packageconfig "github.com/elcomware/goravel-package-skeleton/config"
	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/elcomware/goravel-package-skeleton/internal/resources"
)

// ErrDisabled is the contracts.ErrDisabled sentinel returned when the configured
// service is disabled. Callers can identify it with errors.Is.
var ErrDisabled = contracts.ErrDisabled

// Service renders greetings from its construction-time options. Greet uses
// per-call template state and can be called concurrently; it reads the selected
// stub on each call, so later application stub edits are observed. The zero value
// is disabled. Use New to construct an enabled, validated service.
type Service struct {
	options   packageconfig.Options
	resources *resources.Loader
}

var _ contracts.Service = (*Service)(nil)

// New creates the package implementation with explicit options. Application
// integrations normally resolve contracts.Service through the Goravel provider.
// It validates options and returns a *Service through that interface without
// reading a stub or modifying the host container. Empty StubPath selects only
// bundled defaults; a relative path is resolved by filesystem reads against the
// working directory. Invalid options return a nil service and validation error.
func New(options packageconfig.Options) (contracts.Service, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &Service{options: options, resources: resources.New(options.StubPath)}, nil
}

// Greet trims surrounding whitespace from name, substitutes DefaultName for
// blank input and enforces MaxNameLength using UTF-8 rune count. It then reads
// and renders GreetingStub with the string keys Greeting and Name. Application
// overrides take precedence, with embedded fallback only for missing files.
//
// The result preserves the template's text and whitespace without HTML escaping.
// Disabled services return ErrDisabled before reading resources. Other failures
// return an empty string and an input-length error or a wrapped resource, parse
// or execution error; missing template keys are errors. No template is cached.
func (s *Service) Greet(name string) (string, error) {
	if !s.options.Enabled {
		return "", ErrDisabled
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = s.options.DefaultName
	}
	if utf8.RuneCountInString(name) > s.options.MaxNameLength {
		return "", fmt.Errorf("name exceeds configured maximum of %d characters", s.options.MaxNameLength)
	}
	content, err := s.resources.Read(s.options.GreetingStub)
	if err != nil {
		return "", fmt.Errorf("read greeting stub: %w", err)
	}
	tpl, err := template.New(s.options.GreetingStub).Option("missingkey=error").Parse(string(content))
	if err != nil {
		return "", fmt.Errorf("parse greeting stub: %w", err)
	}
	var output bytes.Buffer
	if err := tpl.Execute(&output, map[string]string{"Greeting": s.options.Greeting, "Name": name}); err != nil {
		return "", fmt.Errorf("render greeting stub: %w", err)
	}
	return output.String(), nil
}
