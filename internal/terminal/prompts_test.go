package terminal

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestPlainFormsValidateAndPreserveBufferedInput(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("\ncache,1,cache\ny\n"), &output, Policy{Mode: Plain})
	ctx := context.Background()
	name, err := ui.Input(ctx, "Package name", "media", nil)
	if err != nil || name != "media" {
		t.Fatalf("input: %q %v", name, err)
	}
	values, err := ui.MultiSelect(ctx, "Host services", []Option{{Label: "Logging", Value: "log"}, {Label: "Cache", Value: "cache"}}, nil)
	if err != nil || strings.Join(values, ",") != "log,cache" {
		t.Fatalf("selection: %v %v", values, err)
	}
	ok, err := ui.Confirm(ctx, "Apply changes?", false)
	if err != nil || !ok {
		t.Fatalf("confirmation: %v %v", ok, err)
	}
	if strings.Contains(output.String(), "\x1b") {
		t.Fatalf("plain terminal emitted ANSI: %q", output.String())
	}
}

func TestPlainSelectAndCheckboxErrorsAreCorrectable(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("bad\n2\n99\nnone\n"), &output, Policy{Mode: Plain})
	choices := []Option{{Label: "Embedded", Value: "embedded"}, {Label: "Hybrid", Value: "hybrid"}}
	got, err := ui.Select(context.Background(), "Delivery", choices, "embedded")
	if err != nil || got != "hybrid" {
		t.Fatalf("choice: %q %v", got, err)
	}
	values, err := ui.MultiSelect(context.Background(), "Publish", choices, []string{"hybrid"})
	if err != nil || len(values) != 0 {
		t.Fatalf("none: %v %v", values, err)
	}
	if !strings.Contains(output.String(), "Please type one of the numbers shown") {
		t.Fatalf("missing corrective help: %s", output.String())
	}
}

func TestCancellationEOFAndCancelledContextNeverConfirm(t *testing.T) {
	for _, input := range []string{":cancel\n", "\x03\n", ""} {
		ui := New(strings.NewReader(input), &bytes.Buffer{}, Policy{Mode: Plain})
		ok, err := ui.Confirm(context.Background(), "Apply?", false)
		if err == nil || ok {
			t.Fatalf("confirmed on abort %q: %v %v", input, ok, err)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ui := New(strings.NewReader("yes\n"), &bytes.Buffer{}, Policy{Mode: Plain})
	ok, err := ui.Confirm(ctx, "Apply?", false)
	if !errors.Is(err, context.Canceled) || ok {
		t.Fatalf("cancel: %v %v", ok, err)
	}
}

func TestBlankConfirmationIsAlwaysTheDeclaredDefault(t *testing.T) {
	ui := New(strings.NewReader("\n"), &bytes.Buffer{}, Policy{Mode: Plain})
	ok, err := ui.Confirm(context.Background(), "Apply?", false)
	if err != nil || ok {
		t.Fatalf("default was not safe: %v %v", ok, err)
	}
}

func TestPlainSecretIsNotReadOrPrinted(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("not-a-real-secret\n"), &output, Policy{Mode: Plain})
	if _, err := ui.Secret(context.Background(), "Token", nil); err == nil {
		t.Fatal("plain secret input was allowed")
	}
	if strings.Contains(output.String(), "not-a-real-secret") {
		t.Fatal("secret was printed")
	}
}

func TestPromptOutputFailureIsReturned(t *testing.T) {
	ui := New(strings.NewReader("yes\n"), brokenWriter{}, Policy{Mode: Plain})
	if _, err := ui.Confirm(context.Background(), "Apply?", false); err == nil {
		t.Fatal("output error hidden")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed output") }

func TestSafeTextEscapesTerminalControlSequences(t *testing.T) {
	text := SafeText("untrusted\x1b[31m/path\nname")
	if strings.ContainsAny(text, "\x1b\n") {
		t.Fatalf("unsafe display: %q", text)
	}
	if SafeText("École / media") != "École / media" {
		t.Fatal("ordinary Unicode changed")
	}
}

func TestNewDefaultsToProcessStreams(t *testing.T) {
	ui := New(nil, nil, Policy{Mode: Plain})
	if ui.input != os.Stdin || ui.output != os.Stdout || ui.Mode() != Plain {
		t.Fatalf("unexpected defaults: %#v", ui)
	}
}

func TestDetectReadsAutomationAndColourEnvironment(t *testing.T) {
	cases := []struct {
		ci      string
		noColor bool
		wantCI  bool
	}{{"", false, false}, {"true", true, true}, {"1", false, true}, {"false", false, false}, {"0", true, false}}
	for _, tc := range cases {
		t.Setenv("CI", tc.ci)
		t.Setenv("TERM", "dumb")
		if tc.noColor {
			t.Setenv("NO_COLOR", "")
		} else {
			os.Unsetenv("NO_COLOR")
		}
		env := Detect(strings.NewReader(""), &bytes.Buffer{}, true)
		if env.CI != tc.wantCI || env.NoColor != tc.noColor || env.InputTTY || env.OutputTTY || !env.Accessible || env.Term != "dumb" {
			t.Fatalf("CI=%q NO_COLOR=%v: %+v", tc.ci, tc.noColor, env)
		}
	}
}

func TestSummaryAlignsRowsAndEscapesValues(t *testing.T) {
	for _, mode := range []Mode{Plain, Rich} {
		var output bytes.Buffer
		ui := New(strings.NewReader(""), &output, Policy{Mode: mode})
		if err := ui.Summary("Plan\x1b[2J", []Row{{Label: "Module", Value: "example.com/a"}, {Label: "Folder", Value: "/tmp/x\ny"}}); err != nil {
			t.Fatal(err)
		}
		text := output.String()
		if strings.Contains(text, "\x1b[2J") || strings.Contains(text, "/tmp/x\ny") {
			t.Fatalf("%s: control characters reached the terminal: %q", mode, text)
		}
		if !strings.Contains(text, "  Module  example.com/a\n") {
			t.Fatalf("%s: rows not aligned: %q", mode, text)
		}
	}
	for _, mode := range []Mode{Plain, Rich} {
		ui := New(strings.NewReader(""), brokenWriter{}, Policy{Mode: mode})
		if err := ui.Summary("Plan", []Row{{Label: "a", Value: "b"}}); err == nil {
			t.Fatalf("%s: summary output error hidden", mode)
		}
	}
}

func TestPlainPromptsRetryUntilValid(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("bad\ngood\nmaybe\nyes\nall\n9,1\n2\n"), &output, Policy{Mode: Plain})
	ctx := context.Background()
	value, err := ui.Input(ctx, "Name", "", func(value string) error {
		if value == "bad" {
			return errors.New("try again")
		}
		return nil
	})
	if err != nil || value != "good" {
		t.Fatalf("validated input: %q %v", value, err)
	}
	ok, err := ui.Confirm(ctx, "Apply?", false)
	if err != nil || !ok {
		t.Fatalf("confirm retry: %v %v", ok, err)
	}
	options := []Option{{Label: "One", Value: "one"}, {Label: "Two", Value: "two"}}
	values, err := ui.MultiSelect(ctx, "Pick", options, []string{"two"})
	if err != nil || strings.Join(values, ",") != "one,two" {
		t.Fatalf("all: %v %v", values, err)
	}
	values, err = ui.MultiSelect(ctx, "Pick", options, nil)
	if err != nil || strings.Join(values, ",") != "two" {
		t.Fatalf("invalid then valid checkbox: %v %v", values, err)
	}
	text := output.String()
	for _, want := range []string{"try again", "Please type y for yes", "[x] 2. Two (two)", "[ ] 1. One (one)", "Pick [two]", "Pick [none]", "not one of the listed choices"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %q", want, text)
		}
	}
}

// blockingReader reports when a prompt is waiting for input, then blocks like
// an idle terminal. Cancellation is triggered only after the read began.
type blockingReader struct {
	reading chan struct{}
	release chan struct{}
}

func newBlockingReader() *blockingReader {
	return &blockingReader{reading: make(chan struct{}), release: make(chan struct{})}
}
func (b *blockingReader) Read([]byte) (int, error) {
	select {
	case <-b.reading:
	default:
		close(b.reading)
	}
	<-b.release
	return 0, io.EOF
}

func TestPromptsStopWhenTheContextIsCancelledDuringARead(t *testing.T) {
	for _, mode := range []Mode{Plain, Rich} {
		reader := newBlockingReader()
		ui := New(reader, &bytes.Buffer{}, Policy{Mode: mode})
		ctx, cancel := context.WithCancel(context.Background())
		result := make(chan error, 1)
		go func() { _, err := ui.Input(ctx, "Name", "", nil); result <- err }()
		<-reader.reading
		cancel()
		if err := <-result; !errors.Is(err, context.Canceled) {
			t.Fatalf("%s: blocked read ignored cancellation: %v", mode, err)
		}
		close(reader.release)
	}
}

func TestPlainConfirmDefaultsAndRequestDefaults(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("\n"), &output, Policy{Mode: Plain})
	ok, err := ui.Confirm(context.Background(), "Apply?", true)
	if err != nil || !ok || !strings.Contains(output.String(), "Apply? (y/n) [y]") {
		t.Fatalf("default yes: %v %v %q", ok, err, output.String())
	}
	if policy, err := Resolve("", Environment{}); err != nil || policy.Mode != Plain {
		t.Fatalf("empty request is auto: %+v %v", policy, err)
	}
}

func TestPlainPromptOutputFailuresAreReturned(t *testing.T) {
	ctx := context.Background()
	options := []Option{{Label: "One", Value: "one"}}
	for name, call := range map[string]func(*UI) error{
		"select":       func(ui *UI) error { _, err := ui.Select(ctx, "Pick", options, ""); return err },
		"multi":        func(ui *UI) error { _, err := ui.MultiSelect(ctx, "Pick", options, nil); return err },
		"input":        func(ui *UI) error { _, err := ui.Input(ctx, "Name", "", nil); return err },
		"line":         func(ui *UI) error { return ui.Line("x") },
		"invalid-pick": func(ui *UI) error { _, err := ui.Select(ctx, "Pick", options, ""); return err },
	} {
		if err := call(New(strings.NewReader("x\n"), brokenWriter{}, Policy{Mode: Plain})); err == nil {
			t.Errorf("%s: output failure hidden", name)
		}
	}
	// Corrective help is also an output write that must not be ignored.
	for _, tc := range []struct {
		help string
		call func(*UI) error
	}{
		{"Please type one of the numbers", func(ui *UI) error { _, err := ui.Select(ctx, "Pick", options, ""); return err }},
		{"separated by commas", func(ui *UI) error { _, err := ui.MultiSelect(ctx, "Pick", options, nil); return err }},
		{"not one of the listed choices", func(ui *UI) error { _, err := ui.MultiSelect(ctx, "Pick", options, nil); return err }},
		{"Please type y for yes", func(ui *UI) error { _, err := ui.Confirm(ctx, "Apply?", false); return err }},
		{"rejected", func(ui *UI) error {
			_, err := ui.Input(ctx, "Name", "", func(string) error { return errors.New("rejected") })
			return err
		}},
	} {
		ui := New(strings.NewReader("zz\nzz\n"), failOn{tc.help}, Policy{Mode: Plain})
		if err := tc.call(ui); err == nil || err.Error() != "closed output" {
			t.Errorf("%s: help output failure hidden: %v", tc.help, err)
		}
	}
	for _, mode := range []Mode{Plain, Rich} {
		ui := New(strings.NewReader(""), failOn{"Plan"}, Policy{Mode: mode})
		if err := ui.Summary("Plan", nil); err == nil {
			t.Errorf("%s: summary title failure hidden", mode)
		}
	}
}

// failOn fails the write that would display the given text.
type failOn struct{ text string }

func (f failOn) Write(data []byte) (int, error) {
	if strings.Contains(string(data), f.text) {
		return 0, errors.New("closed output")
	}
	return len(data), nil
}

func TestHintsAndChoiceHelpExplainQuestionsInPlainMode(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("\n\n\n\n\n"), &output, Policy{Mode: Plain})
	ctx := context.Background()
	options := []Option{{Label: "Library", Value: "library", Help: "Reusable Go code for any project."}, {Label: "Tool", Value: "tool"}}
	if _, err := ui.WithHint("What kind of package is this?").Select(ctx, "Package type", options, ""); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.WithHint("Tick what you need.").MultiSelect(ctx, "Examples", options, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.WithHint("Leave blank to keep it.").Input(ctx, "Name", "x", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := ui.WithHint("Choose No if unsure.").Confirm(ctx, "Allow it?", false); err != nil {
		t.Fatal(err)
	}
	text := output.String()
	for _, want := range []string{"\nWhat kind of package is this?\n", "  1. Library (library)\n     Reusable Go code for any project.\n", "  [ ] 1. Library (library)\n         Reusable Go code", "\nTick what you need.\n", "\nLeave blank to keep it.\n", "\nChoose No if unsure.\n"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in %q", want, text)
		}
	}
	// The hint belongs only to the question it was attached to.
	output.Reset()
	if _, err := ui.Input(ctx, "Other", "y", nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(output.String(), "Choose No") {
		t.Fatal("a hint leaked into a later question")
	}
	for name, call := range map[string]func(*UI) error{
		"select":  func(ui *UI) error { _, err := ui.Select(ctx, "P", options, ""); return err },
		"multi":   func(ui *UI) error { _, err := ui.MultiSelect(ctx, "P", options, nil); return err },
		"input":   func(ui *UI) error { _, err := ui.Input(ctx, "P", "", nil); return err },
		"confirm": func(ui *UI) error { _, err := ui.Confirm(ctx, "P", false); return err },
		"help":    func(ui *UI) error { _, err := ui.Select(ctx, "P", options, ""); return err },
	} {
		failing := "explained"
		if name == "help" {
			failing = "Reusable Go code"
		}
		ui := New(strings.NewReader("\n"), failOn{failing}, Policy{Mode: Plain}).WithHint("explained")
		if err := call(ui); err == nil {
			t.Errorf("%s: hint output failure hidden", name)
		}
	}
}

func TestBannerSeparatesTheStudioFromEarlierTerminalOutput(t *testing.T) {
	for _, mode := range []Mode{Plain, Rich} {
		var output bytes.Buffer
		ui := New(strings.NewReader(""), &output, Policy{Mode: mode})
		if err := ui.Banner("GORAZANA · Package studio", "Nothing is written until you confirm."); err != nil {
			t.Fatal(err)
		}
		text := output.String()
		if !strings.HasPrefix(text, "\n") || !strings.HasSuffix(text, "\n\n") || !strings.Contains(text, "Nothing is written until you confirm.") {
			t.Fatalf("%s banner: %q", mode, text)
		}
		if hasRule := strings.Contains(text, "────"); hasRule != (mode == Rich) {
			// Decorative rules are noise for screen readers in plain mode.
			t.Fatalf("%s banner rule=%v", mode, hasRule)
		}
	}
	if err := New(strings.NewReader(""), brokenWriter{}, Policy{Mode: Plain}).Banner("x"); err == nil {
		t.Fatal("banner output failure hidden")
	}
}

func TestMultiLineHintsKeepLineBreaksButEscapeControls(t *testing.T) {
	var output bytes.Buffer
	ui := New(strings.NewReader("\n"), &output, Policy{Mode: Plain}).WithHint("Step 1.\nExplain\x1b[2J.")
	if _, err := ui.Input(context.Background(), "Name", "x", nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "\nStep 1.\n") || strings.Contains(output.String(), "\x1b[2J") {
		t.Fatalf("hint rendering: %q", output.String())
	}
}

func TestSummaryRowsFitNarrowScreensWithoutLosingPaths(t *testing.T) {
	path := "/tmp/" + strings.Repeat("界billing/", 12)
	for _, width := range []int{20, 60, 78, 98} {
		text := summaryRows([]Row{{Label: "Destination", Value: path}, {Label: "Note", Value: "No database changes are made during setup."}}, width)
		for _, line := range strings.Split(text, "\n") {
			if got := ansi.StringWidth(line); got > width {
				t.Errorf("width %d: line uses %d cells: %q", width, got, line)
			}
		}
		if !strings.Contains(strings.ReplaceAll(strings.ReplaceAll(text, "\n", ""), " ", ""), path) {
			t.Fatalf("path was lost: %q", text)
		}
	}
}

func TestSummaryPreservesSpacesInsideLongPaths(t *testing.T) {
	path := "/tmp/" + strings.Repeat("team  billing 界/", 12)
	text := summaryRows([]Row{{Label: "Destination", Value: path}}, 30)
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	var recovered strings.Builder
	for _, line := range lines[1:] {
		if !strings.HasPrefix(line, "    ") {
			t.Fatalf("value missing indentation: %q", line)
		}
		recovered.WriteString(strings.TrimPrefix(line, "    "))
	}
	if recovered.String() != path {
		t.Fatalf("path changed: got %q, want %q", recovered.String(), path)
	}
}
