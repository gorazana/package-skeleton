package skeleton

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"

	"github.com/goravel/framework/contracts/config"

	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// Options is the resolved configuration snapshot for one service instance.
// A published config file overrides each key independently; an absent key keeps
// its package default. Explicit false and empty strings are not treated as absent.
type Options struct {
	Enabled         bool
	Greeting        string
	DefaultName     string
	MaxNameLength   int
	CommandsEnabled bool
	CommandPrefix   string
	StubPath        string
	GreetingStub    string
}

func DefaultOptions() Options {
	return Options{
		Enabled: true, Greeting: "Hello", DefaultName: "Goravel", MaxNameLength: 256,
		CommandsEnabled: true, CommandPrefix: metadata.Name,
		StubPath: "stubs/" + metadata.Name, GreetingStub: "greeting.stub",
	}
}

// LoadOptions reads the host's native Goravel configuration without replacing
// its configuration map or mutating application state.
func LoadOptions(c config.Config) (Options, error) {
	o := DefaultOptions()
	if c != nil {
		key := metadata.Name + "."
		o.Enabled = c.GetBool(key+"enabled", o.Enabled)
		o.Greeting = c.GetString(key+"greeting", o.Greeting)
		o.DefaultName = c.GetString(key+"default_name", o.DefaultName)
		o.MaxNameLength = c.GetInt(key+"max_name_length", o.MaxNameLength)
		o.CommandsEnabled = c.GetBool(key+"commands.enabled", o.CommandsEnabled)
		o.CommandPrefix = c.GetString(key+"commands.prefix", o.CommandPrefix)
		o.StubPath = c.GetString(key+"paths.stubs", o.StubPath)
		o.GreetingStub = c.GetString(key+"resources.greeting_stub", o.GreetingStub)
	}
	return o, o.Validate()
}

var commandPrefix = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

func (o Options) Validate() error {
	if !commandPrefix.MatchString(o.CommandPrefix) {
		return fmt.Errorf("%s.commands.prefix must start with a lowercase letter and contain only lowercase letters, digits, hyphens or underscores", metadata.Name)
	}
	if o.MaxNameLength < 1 || o.MaxNameLength > 100000 {
		return fmt.Errorf("%s.max_name_length must be between 1 and 100000", metadata.Name)
	}
	if !fs.ValidPath(o.GreetingStub) || o.GreetingStub == "." || strings.Contains(o.GreetingStub, `\`) {
		return fmt.Errorf("%s.resources.greeting_stub must be a relative resource name without traversal", metadata.Name)
	}
	return nil
}
