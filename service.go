// Package skeleton is a native, configurable Goravel extension template.
package skeleton

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"text/template"
	"unicode/utf8"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/elcomware/goravel-package-skeleton/internal/resources"
)

var ErrDisabled = errors.New("package service is disabled by application configuration")

type Service struct {
	options   Options
	resources *resources.Loader
}

var _ contracts.Service = (*Service)(nil)

// New creates the package implementation with explicit options. Application
// integrations normally resolve contracts.Service through the Goravel provider.
func New(options Options) (contracts.Service, error) {
	if err := options.Validate(); err != nil {
		return nil, err
	}
	return &Service{options: options, resources: resources.New(options.StubPath)}, nil
}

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
