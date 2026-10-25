package main

import (
	"bytes"
	"flag"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/gorazana/package-skeleton/internal/terminal"
)

func TestHelpGroupsOptionsAndKeepsRedirectedOutputPlain(t *testing.T) {
	var output, errors bytes.Buffer
	if code := runWithInput([]string{"--help"}, tempDir(t), strings.NewReader(""), &output, &errors); code != 0 || errors.Len() != 0 {
		t.Fatalf("help failed: %d %s", code, &errors)
	}
	text := output.String()
	for _, heading := range []string{"GORAZANA", "Usage", "Examples", "Start here", "Package details", "Starter code", "Terminal"} {
		if !strings.Contains(text, heading) {
			t.Errorf("missing %q", heading)
		}
	}
	for _, name := range []string{"owner", "name", "output", "in-place", "dry-run", "yes", "description", "author", "package", "module", "family", "delivery", "components", "native", "publish", "with-migrations", "allow-source-ownership", "ui", "accessible", "no-color", "interactive"} {
		if !strings.Contains(text, "--"+name) {
			t.Errorf("help omitted --%s", name)
		}
	}
	if strings.Contains(text, "\x1b") {
		t.Fatal("redirected help contains terminal controls")
	}
}

func TestHelpLayoutFitsAndColourDoesNotChangeContent(t *testing.T) {
	flags := flag.NewFlagSet("configure", flag.ContinueOnError)
	flags.String("owner", "", "GitHub `account` or organization")
	flags.String("ui", "auto", "Presentation: auto, rich or plain")
	flags.Bool("allow-source-ownership", false, "Let apps copy and maintain the complete package source")
	for _, width := range []int{18, 60, 78, 98} {
		var plain, coloured bytes.Buffer
		if err := writeHelp(&plain, flags, width, false); err != nil {
			t.Fatal(err)
		}
		if err := writeHelp(&coloured, flags, width, true); err != nil {
			t.Fatal(err)
		}
		if ansi.Strip(coloured.String()) != plain.String() {
			t.Fatalf("colour changed help content or alignment at width %d:\nplain: %q\ncoloured: %q", width, plain.String(), ansi.Strip(coloured.String()))
		}
		if !strings.Contains(coloured.String(), "\x1b[") {
			t.Fatal("enabled colours were not rendered")
		}
		for _, line := range strings.Split(plain.String(), "\n") {
			if ansi.StringWidth(line) > width {
				t.Errorf("width %d: overflowing line %q", width, line)
			}
		}
	}
	if err := writeHelp(brokenOutput{}, flags, 78, false); err == nil {
		t.Fatal("closed output was ignored")
	}
}

func TestHelpColourRespectsDisplayPreferencesAndFlagValues(t *testing.T) {
	flags := flag.NewFlagSet("configure", flag.ContinueOnError)
	flags.Bool("no-color", false, "")
	flags.Bool("accessible", false, "")
	flags.String("ui", "auto", "")
	flags.String("description", "", "")
	capable := terminal.Environment{OutputTTY: true, Term: "xterm-256color"}
	for _, tc := range []struct {
		name string
		args []string
		env  terminal.Environment
		want bool
	}{
		{"output tty needs no input tty", []string{"--help"}, capable, true},
		{"no colour after help", []string{"--help", "--no-color"}, capable, false},
		{"short flags", []string{"-no-color", "-h"}, capable, false},
		{"explicit false", []string{"--no-color=false", "--help"}, capable, true},
		{"accessible after help", []string{"--help", "--accessible"}, capable, false},
		{"plain after help", []string{"--help", "--ui=plain"}, capable, false},
		{"plain separate argument", []string{"--ui", "plain", "--help"}, capable, false},
		{"flag-looking value", []string{"--description", "--no-color", "--help"}, capable, true},
		{"end of options", []string{"--help", "--", "--no-color"}, capable, true},
		{"NO_COLOR", nil, terminal.Environment{OutputTTY: true, Term: "xterm", NoColor: true}, false},
		{"CI", nil, terminal.Environment{OutputTTY: true, Term: "xterm", CI: true}, false},
		{"dumb", nil, terminal.Environment{OutputTTY: true, Term: "dumb"}, false},
		{"pipe", nil, terminal.Environment{Term: "xterm"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := helpUsesColor(tc.args, flags, tc.env); got != tc.want {
				t.Fatalf("colours = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHelpOutputFailureIsReported(t *testing.T) {
	var errors bytes.Buffer
	code := runWithInput([]string{"--help"}, tempDir(t), strings.NewReader(""), brokenOutput{}, &errors)
	if code != 1 || !strings.Contains(errors.String(), "write help") {
		t.Fatalf("exit %d: %s", code, &errors)
	}
}
