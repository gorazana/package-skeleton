package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/goravel/framework/support/color"
	"github.com/muesli/termenv"
	"golang.org/x/term"

	"github.com/gorazana/package-skeleton/internal/terminal"
)

var helpGroups = []struct {
	title string
	flags []string
}{
	{"Start here", []string{"owner", "name", "output", "in-place", "dry-run", "yes"}},
	{"Package details", []string{"description", "author", "package", "module"}},
	{"Starter code", []string{"family", "delivery", "no-example", "components", "native", "publish", "with-migrations", "allow-source-ownership"}},
	{"Terminal", []string{"ui", "accessible", "no-color", "interactive"}},
}

func helpWidth(output io.Writer) int {
	if file, ok := output.(*os.File); ok {
		if width, _, err := term.GetSize(int(file.Fd())); err == nil && width > 8 {
			return min(88, width-2)
		}
	}
	return 88
}

// Help only needs an output terminal, not interactive input. Read display
// preferences even after --help, where flag.Parse normally stops. Skip string
// values so a description such as "--no-color" cannot become a display flag.
func helpUsesColor(args []string, flags *flag.FlagSet, environment terminal.Environment) bool {
	noColor, accessible, mode := false, environment.Accessible, "auto"
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" || !strings.HasPrefix(arg, "-") || arg == "-" {
			break
		}
		name, value, explicit := strings.Cut(strings.TrimPrefix(strings.TrimPrefix(arg, "-"), "-"), "=")
		if name == "h" || name == "help" {
			continue
		}
		option := flags.Lookup(name)
		if option == nil {
			break
		}
		boolean, isBool := option.Value.(interface{ IsBoolFlag() bool })
		if isBool && boolean.IsBoolFlag() {
			if !explicit {
				value = "true"
			}
			enabled, err := strconv.ParseBool(value)
			if err != nil {
				return false
			}
			switch name {
			case "no-color":
				noColor = enabled
			case "accessible":
				accessible = enabled
			}
		} else {
			if !explicit {
				i++
				if i == len(args) {
					break
				}
				value = args[i]
			}
			if name == "ui" {
				mode = value
			}
		}
	}
	return environment.OutputTTY && !environment.CI && environment.Term != "dumb" &&
		!environment.NoColor && !noColor && !accessible && mode != "plain"
}

func writeHelp(output io.Writer, flags *flag.FlagSet, width int, colours bool) error {
	// Reuse Goravel's ANSI palette without its global colour switches or output
	// printers. The existing renderer owns styling for this one help invocation.
	renderer := lipgloss.NewRenderer(io.Discard)
	renderer.SetColorProfile(termenv.ANSI)
	paint := func(text string, shade color.Color, bold bool) string {
		if !colours {
			return text
		}
		index := strconv.Itoa(int(shade) - int(color.FgBlack))
		style := renderer.NewStyle().Foreground(lipgloss.Color(index)).Bold(bold)
		lines := strings.Split(text, "\n")
		for i := range lines {
			lines[i] = style.Render(lines[i])
		}
		return strings.Join(lines, "\n")
	}
	wrap := func(text, indent string) string {
		lines := strings.Split(ansi.Wrap(text, max(1, width-ansi.StringWidth(indent)), ""), "\n")
		for i := range lines {
			lines[i] = indent + strings.TrimRight(lines[i], " ")
		}
		return strings.Join(lines, "\n")
	}
	var text strings.Builder
	line := func(value string) { text.WriteString(value + "\n") }
	heading := func(value string) { line(""); line(paint(wrap(value, ""), color.FgCyan, true)) }
	line(paint(wrap("GORAZANA · Package setup", ""), color.FgCyan, true))
	line(wrap("Create a Goravel package or standalone Go library.", ""))
	heading("Usage")
	line(paint(wrap("go run ./cmd/configure [options]", "  "), color.FgGreen, false))
	line(wrap("Run from the template root. No flags starts the wizard in this folder.", "  "))
	heading("Examples")
	for _, example := range []struct{ title, command string }{
		{"Start the wizard", "go run ./cmd/configure"},
		{"Prefill your package identity", "go run ./cmd/configure --owner acme --name billing"},
		{"Create without questions (JSON)", "go run ./cmd/configure --yes --owner acme --name billing"},
	} {
		line(wrap(example.title, "  "))
		line(paint(wrap(example.command, "    "), color.FgGreen, false))
	}
	for _, group := range helpGroups {
		heading(group.title)
		for _, name := range group.flags {
			option := flags.Lookup(name)
			if option == nil {
				continue
			}
			argument, description := flag.UnquoteUsage(option)
			label := "--" + name
			if argument != "" {
				label += " <" + argument + ">"
			}
			if option.DefValue != "" && option.DefValue != "false" {
				description += " (default: " + option.DefValue + ")"
			}
			// Stack descriptions in narrow terminals, and for unusually long labels.
			if width < 76 || ansi.StringWidth(label) > 29 {
				line(paint(wrap(label, "  "), color.FgYellow, false))
				line(wrap(description, "    "))
			} else {
				label = paint(label, color.FgYellow, false)
				description = ansi.Wrap(description, max(1, width-34), "")
				padding := strings.Repeat(" ", 32-ansi.StringWidth(label))
				line("  " + label + padding + strings.ReplaceAll(description, "\n", "\n"+strings.Repeat(" ", 34)))
			}
		}
	}
	heading("Good to know")
	for _, note := range []string{
		"Wizard: flags prefill answers; review before writing.",
		"Automation: --yes emits JSON; --interactive always opens the wizard.",
		"Identity: --owner + --name, or --module.",
		"Legacy JSON: --module + --package + --in-place/--output.",
		"Output folders must be new; their parent must exist.",
		"No network or Git changes. This folder is never renamed.",
	} {
		line(wrap(note, "  "))
	}
	line("")
	_, err := fmt.Fprint(output, text.String())
	return err
}
