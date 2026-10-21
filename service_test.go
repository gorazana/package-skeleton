package skeleton

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestServiceUsesBundledDefaultsAndConfiguredGreeting(t *testing.T) {
	opts := DefaultOptions()
	svc, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Greet(" Ada ")
	if err != nil || got != "Hello, Ada!" {
		t.Fatalf("greet = %q, %v", got, err)
	}
	opts.Greeting = "Bonjour"
	opts.DefaultName = "équipe"
	svc, err = New(opts)
	if err != nil {
		t.Fatal(err)
	}
	got, err = svc.Greet("")
	if err != nil || got != "Bonjour, équipe!" {
		t.Fatalf("configured greet = %q, %v", got, err)
	}
}

func TestServicePrefersPublishedStubAndReportsMalformedOverride(t *testing.T) {
	opts := DefaultOptions()
	opts.StubPath = t.TempDir()
	file := filepath.Join(opts.StubPath, "greeting.stub")
	if err := os.WriteFile(file, []byte("Welcome {{.Name}}"), 0600); err != nil {
		t.Fatal(err)
	}
	svc, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	got, err := svc.Greet("Ada")
	if err != nil || got != "Welcome Ada" {
		t.Fatalf("override = %q, %v", got, err)
	}
	if err := os.WriteFile(file, []byte("{{.Missing}}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = svc.Greet("Ada"); err == nil {
		t.Fatal("invalid override silently fell back")
	}
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	got, err = svc.Greet("Ada")
	if err != nil || got != "Hello, Ada!" {
		t.Fatalf("fallback = %q, %v", got, err)
	}
}

func TestServiceDisablementAndUnicodeNameLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.Enabled = false
	svc, err := New(opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Greet("Ada"); !errors.Is(err, ErrDisabled) {
		t.Fatalf("disabled service error = %v", err)
	}
	opts.Enabled = true
	opts.MaxNameLength = 2
	svc, err = New(opts)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Greet("éé"); err != nil {
		t.Fatalf("valid unicode name: %v", err)
	}
	if _, err := svc.Greet("ééé"); err == nil {
		t.Fatal("oversize name accepted")
	}
}
