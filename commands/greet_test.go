package commands

import (
	"errors"
	"testing"

	"github.com/elcomware/goravel-package-skeleton/contracts"
	"github.com/goravel/framework/contracts/console"
)

type greetContext struct {
	console.Context
	name   string
	output string
}

func (c *greetContext) Argument(_ int) string { return c.name }
func (c *greetContext) Line(s string)         { c.output = s }

type greeter struct{}

func (*greeter) Greet(name string) (string, error) { return "Hello " + name, nil }

func TestGreetUsesResolvedServiceAndPropagatesResolutionFailure(t *testing.T) {
	c := &greetContext{name: "Ada"}
	cmd := NewGreet("custom:greet", func() (contracts.Service, error) { return &greeter{}, nil })
	if err := cmd.Handle(c); err != nil || c.output != "Hello Ada" {
		t.Fatalf("output %q, error %v", c.output, err)
	}
	want := errors.New("configured implementation unavailable")
	cmd = NewGreet("custom:greet", func() (contracts.Service, error) { return nil, want })
	if err := cmd.Handle(c); !errors.Is(err, want) {
		t.Fatalf("resolution error lost: %v", err)
	}
}
