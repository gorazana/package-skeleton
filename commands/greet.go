package commands

import (
	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"github.com/elcomware/goravel-package-skeleton/contracts"
)

type Greet struct {
	signature string
	resolve   func() (contracts.Service, error)
}

func NewGreet(signature string, resolve func() (contracts.Service, error)) *Greet {
	return &Greet{signature: signature, resolve: resolve}
}

func (c *Greet) Signature() string { return c.signature }
func (*Greet) Description() string {
	return "Render a greeting using the application's selected package configuration and stub"
}
func (*Greet) Extend() command.Extend { return command.Extend{} }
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
