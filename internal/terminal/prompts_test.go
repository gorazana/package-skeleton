package terminal

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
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
	if !strings.Contains(output.String(), "Choose") {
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
