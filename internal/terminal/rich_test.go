package terminal

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// Keystrokes are injected through the UI's own reader. The cursor-driven Charm
// engine then runs exactly as in a terminal, but without a TTY, timing or
// terminal-size dependence.
const (
	keyEnter = "\r"
	keyDown  = "\x1b[B"
	keyCtrlC = "\x03"
	keySpace = " "
)

func richUI(keys string, color bool) (*UI, *bytes.Buffer) {
	var output bytes.Buffer
	return New(strings.NewReader(keys), &output, Policy{Mode: Rich, Color: color}), &output
}

func richContext(t *testing.T) context.Context {
	t.Helper()
	// A deadline only guards against a hung form; no assertion depends on time.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func TestRichInputKeepsSuggestionAndAppliesValidation(t *testing.T) {
	ui, output := richUI(keyEnter, true)
	value, err := ui.Input(richContext(t), "Package", "media", nil)
	if err != nil || value != "media" {
		t.Fatalf("accepting the suggestion: %q %v", value, err)
	}
	if !strings.Contains(output.String(), "\x1b[?25h") {
		t.Fatal("rich form did not restore the cursor on exit")
	}
	ui, _ = richUI("-x"+keyEnter, false)
	value, err = ui.Input(richContext(t), "Package", "media", nil)
	if err != nil || value != "media-x" {
		t.Fatalf("typed text: %q %v", value, err)
	}
	// An invalid answer is rejected in place; correcting it then submits. Had the
	// first Enter been accepted, the result would still contain the "!".
	ui, _ = richUI("!"+keyEnter+"\x7f"+keyEnter, false)
	value, err = ui.Input(richContext(t), "Package", "media", func(value string) error {
		if strings.Contains(value, "!") {
			return errors.New("no punctuation")
		}
		return nil
	})
	if err != nil || value != "media" {
		t.Fatalf("validated input: %q %v", value, err)
	}
}

func TestRichSelectAndMultiSelectUseKeyboardNavigation(t *testing.T) {
	options := []Option{{Label: "Embedded", Value: "embedded"}, {Label: "Hybrid", Value: "hybrid"}, {Label: "Owned", Value: "owned"}}
	ui, _ := richUI(keyDown+keyEnter, true)
	value, err := ui.Select(richContext(t), "Delivery", options, "")
	if err != nil || value != "hybrid" {
		t.Fatalf("select moved from the first option: %q %v", value, err)
	}
	ui, _ = richUI(keyEnter, false)
	value, err = ui.Select(richContext(t), "Delivery", options, "owned")
	if err != nil || value != "owned" {
		t.Fatalf("select default: %q %v", value, err)
	}
	// Toggle the first option off and the third on; the suggestion was "embedded".
	ui, _ = richUI(keySpace+keyDown+keyDown+keySpace+keyEnter, true)
	values, err := ui.MultiSelect(richContext(t), "Publish", options, []string{"embedded"})
	if err != nil || strings.Join(values, ",") != "owned" {
		t.Fatalf("checkboxes: %v %v", values, err)
	}
	// Ctrl+A is the native select-all binding.
	ui, _ = richUI("\x01"+keyEnter, false)
	values, err = ui.MultiSelect(richContext(t), "Publish", options, nil)
	if err != nil || strings.Join(values, ",") != "embedded,hybrid,owned" {
		t.Fatalf("select all: %v %v", values, err)
	}
}

func TestRichConfirmAndCancellation(t *testing.T) {
	ui, _ := richUI(keyEnter, false)
	ok, err := ui.Confirm(richContext(t), "Apply?", true)
	if err != nil || !ok {
		t.Fatalf("confirm default yes: %v %v", ok, err)
	}
	ui, _ = richUI("n", false)
	ok, err = ui.Confirm(richContext(t), "Apply?", true)
	if err != nil || ok {
		t.Fatalf("confirm typed no: %v %v", ok, err)
	}
	for name, run := range map[string]func(*UI) error{
		"input": func(ui *UI) error { _, err := ui.Input(richContext(t), "Name", "", nil); return err },
		"select": func(ui *UI) error {
			_, err := ui.Select(richContext(t), "Pick", []Option{{Label: "A", Value: "a"}}, "")
			return err
		},
		"multi": func(ui *UI) error {
			_, err := ui.MultiSelect(richContext(t), "Pick", []Option{{Label: "A", Value: "a"}}, nil)
			return err
		},
		"confirm": func(ui *UI) error { _, err := ui.Confirm(richContext(t), "Apply?", true); return err },
		"secret":  func(ui *UI) error { _, err := ui.Secret(richContext(t), "Token", nil); return err },
	} {
		ui, _ := richUI(keyCtrlC, false)
		if err := run(ui); !errors.Is(err, ErrCancelled) {
			t.Errorf("%s: Ctrl+C returned %v, want ErrCancelled", name, err)
		}
	}
}

func TestRichSecretIsMaskedAndValidated(t *testing.T) {
	ui, output := richUI("s3cr3t-value"+keyEnter, false)
	value, err := ui.Secret(richContext(t), "Token", func(value string) error {
		if value == "" {
			return errors.New("required")
		}
		return nil
	})
	if err != nil || value != "s3cr3t-value" {
		t.Fatalf("secret: %q %v", value, err)
	}
	if strings.Contains(output.String(), "s3cr3t-value") {
		t.Fatal("secret was echoed to the terminal")
	}
	ui, _ = richUI(keyEnter, false)
	if _, err := ui.Secret(richContext(t), "Token", nil); err != nil {
		t.Fatalf("secret without validator: %v", err)
	}
}

func TestFormRefusesPlainModeAndCancelledContexts(t *testing.T) {
	plain := New(strings.NewReader(""), &bytes.Buffer{}, Policy{Mode: Plain})
	if err := plain.Form(context.Background(), huh.NewGroup(huh.NewNote())); err == nil {
		t.Fatal("plain mode started a cursor-driven form")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ui, output := richUI(keyEnter, false)
	if _, err := ui.Input(ctx, "Name", "x", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled context: %v", err)
	}
	if output.Len() != 0 {
		t.Fatal("cancelled form rendered output")
	}
}

func TestSelectionArgumentsAreValidatedBeforeRendering(t *testing.T) {
	for _, mode := range []Mode{Plain, Rich} {
		ui := New(strings.NewReader("\n"), &bytes.Buffer{}, Policy{Mode: mode})
		ctx := context.Background()
		if _, err := ui.Select(ctx, "Pick", nil, ""); err == nil {
			t.Errorf("%s: empty select accepted", mode)
		}
		if _, err := ui.Select(ctx, "Pick", []Option{{Label: "A", Value: "a"}, {Label: "B", Value: "a"}}, ""); err == nil {
			t.Errorf("%s: duplicate values accepted", mode)
		}
		if _, err := ui.Select(ctx, "Pick", []Option{{Label: "A", Value: ""}}, ""); err == nil {
			t.Errorf("%s: empty value accepted", mode)
		}
		if _, err := ui.Select(ctx, "Pick", []Option{{Label: "A", Value: "a"}}, "missing"); err == nil {
			t.Errorf("%s: unknown default accepted", mode)
		}
		if _, err := ui.MultiSelect(ctx, "Pick", nil, nil); err == nil {
			t.Errorf("%s: empty checkbox list accepted", mode)
		}
		if _, err := ui.MultiSelect(ctx, "Pick", []Option{{Label: "A", Value: "a"}}, []string{"missing"}); err == nil {
			t.Errorf("%s: unknown checkbox default accepted", mode)
		}
		for _, reserved := range []string{"none", "all"} {
			if _, err := ui.MultiSelect(ctx, "Pick", []Option{{Label: "A", Value: reserved}}, nil); err == nil {
				t.Errorf("%s: reserved checkbox value %q accepted", mode, reserved)
			}
		}
	}
}

func TestThemeKeepsStateVisibleWithoutColour(t *testing.T) {
	for _, color := range []bool{false, true} {
		theme := Theme(color)
		if theme.Focused.SelectedPrefix.Value() != "[x] " || theme.Focused.UnselectedPrefix.Value() != "[ ] " {
			t.Fatalf("color=%v: checkbox state depends on hue", color)
		}
		if !theme.Focused.Title.GetBold() || !theme.Focused.FocusedButton.GetUnderline() {
			t.Fatalf("color=%v: focus is not visible without colour", color)
		}
		if theme.Blurred.MultiSelectSelector.Value() != "  " {
			t.Fatalf("color=%v: blurred selector not neutral", color)
		}
		_, adaptive := theme.Focused.Title.GetForeground().(lipgloss.AdaptiveColor)
		if color != adaptive {
			t.Fatalf("color=%v: unexpected title colour %T", color, theme.Focused.Title.GetForeground())
		}
	}
	if Theme(true) == Theme(true) {
		t.Fatal("theme must be a fresh per-session value")
	}
}

func TestRichHintsAndHelpDoNotChangeAnswers(t *testing.T) {
	options := []Option{{Label: "Library", Value: "library", Help: "Reusable Go code."}, {Label: "Tool", Value: "tool", Help: "Commands for developers."}}
	ui, _ := richUI(keyDown+keyEnter, false)
	value, err := ui.WithHint("What kind of package?").Select(richContext(t), "Type", options, "")
	if err != nil || value != "tool" {
		t.Fatalf("select with help: %q %v", value, err)
	}
	ui, _ = richUI(keySpace+keyEnter, false)
	values, err := ui.WithHint("Tick what you need.").MultiSelect(richContext(t), "Examples", options, nil)
	if err != nil || strings.Join(values, ",") != "library" {
		t.Fatalf("multiselect with help: %v %v", values, err)
	}
	ui, _ = richUI(keyEnter, false)
	if v, err := ui.WithHint("Keep the suggestion.").Input(richContext(t), "Name", "media", nil); err != nil || v != "media" {
		t.Fatalf("input with hint: %q %v", v, err)
	}
	ui, _ = richUI(keyEnter, false)
	if v, err := ui.WithHint("Choose No if unsure.").Confirm(richContext(t), "Allow?", false); err != nil || v {
		t.Fatalf("confirm with hint: %v %v", v, err)
	}
}

func TestRichPolicyDoesNotInheritHuhsDumbTerminalFallback(t *testing.T) {
	// Policy resolution owns accessibility. Huh must not silently switch an
	// explicitly rich session to its blocking, context-unaware scanner.
	t.Setenv("TERM", "dumb")
	ui, _ := richUI("-x"+keyEnter, false)
	value, err := ui.Input(richContext(t), "Name", "base", nil)
	if err != nil || value != "base-x" {
		t.Fatalf("rich policy fell back to line input: %q, %v", value, err)
	}
}
