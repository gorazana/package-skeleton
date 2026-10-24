// Package terminal decides how a console may interact with its user. It never
// opens /dev/tty, changes global colour settings or reads credentials.
package terminal

import "fmt"

type Mode string

const (
	Rich  Mode = "rich"
	Plain Mode = "plain"
)

type Environment struct {
	InputTTY, OutputTTY     bool
	Term                    string
	CI, NoColor, Accessible bool
}

type Policy struct {
	Mode  Mode
	Color bool
}

// Resolve keeps automation and redirected streams free of terminal control
// sequences. NO_COLOR removes colour, not keyboard navigation. Accessibility
// and TERM=dumb deliberately select the line-oriented presenter.
func Resolve(request string, env Environment) (Policy, error) {
	if request == "" {
		request = "auto"
	}
	if request != "auto" && request != "rich" && request != "plain" {
		return Policy{}, fmt.Errorf("unknown terminal mode %q; choose auto, rich or plain", request)
	}
	capable := env.InputTTY && env.OutputTTY && !env.CI && env.Term != "dumb" && !env.Accessible
	if request == "rich" && !capable {
		return Policy{}, fmt.Errorf("rich terminal mode requires interactive input/output and is unavailable in CI, accessible mode or TERM=dumb; use --ui=plain")
	}
	if request == "plain" || !capable {
		return Policy{Mode: Plain}, nil
	}
	return Policy{Mode: Rich, Color: !env.NoColor}, nil
}
