// Package commands provides the package's greeting and resource publication
// commands. The service provider registers them when commands are enabled.
package commands

import (
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/elcomware/goravel-package-skeleton/contracts"
)

// Greet renders a greeting through a service resolved for each command execution.
// Construct it with NewGreet; the zero value has no resolver and cannot run.
type Greet struct {
	signature string
	resolve   func() (contracts.Service, error)
}

// NewGreet retains the command signature and resolver without resolving a service.
// The signature must be suitable for registration with Goravel Artisan,
// and resolve must return a non-nil service or an error. The provider normally
// supplies a signature derived from the configured command prefix.
func NewGreet(signature string, resolve func() (contracts.Service, error)) *Greet {
	return &Greet{signature: signature, resolve: resolve}
}

// Signature returns the command name supplied to NewGreet.
func (c *Greet) Signature() string { return c.signature }

// Description supplies the greeting command's Artisan help text.
func (*Greet) Description() string {
	return "Render a greeting using the application's selected package configuration and stub"
}

// Extend declares no command-specific flags or argument metadata.
func (*Greet) Extend() command.Extend { return command.Extend{} }

// Handle resolves the service, passes the first positional argument to Greet,
// and writes the rendered message as a console line. An absent argument is passed
// as an empty name for the service to interpret. Resolution and service errors
// are returned unchanged, and the resolved service is not cached by the command.
func (c *Greet) Handle(ctx console.Context) error {
	service, err := c.resolve()
	if err != nil {
		return err
	}
	message, err := service.Greet(ctx.Argument(0))
	if err != nil {
		return err
	}
	ctx.Line(message)
	return nil
}
