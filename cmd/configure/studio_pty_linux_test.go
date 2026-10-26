//go:build linux

package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/gorazana/package-skeleton/internal/scaffold"
	"github.com/gorazana/package-skeleton/internal/terminal"
)

// screen records everything the studio renders to a real pseudo-terminal and
// answers the terminal-capability queries a real emulator would.
type screen struct {
	mu   sync.Mutex
	data bytes.Buffer
	seen int
}

func (s *screen) consume(t *testing.T, controller *os.File) {
	buffer := make([]byte, 4096)
	for {
		n, err := controller.Read(buffer)
		if n > 0 {
			s.mu.Lock()
			s.data.Write(buffer[:n])
			s.mu.Unlock()
			// Background-colour (OSC 11) and cursor-position queries.
			if bytes.Contains(buffer[:n], []byte("\x1b]11;?")) {
				_, _ = controller.Write([]byte("\x1b]11;rgb:0000/0000/0000\x1b\\"))
			}
			if bytes.Contains(buffer[:n], []byte("\x1b[6n")) {
				_, _ = controller.Write([]byte("\x1b[1;1R"))
			}
		}
		if err != nil {
			return
		}
	}
}

// await blocks until text is rendered after the previous match. It is driven
// by terminal output events; the deadline only bounds a broken interaction.
func (s *screen) await(t *testing.T, text string) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		s.mu.Lock()
		rendered := s.data.String()
		index := strings.Index(rendered[s.seen:], text)
		if index >= 0 {
			s.seen += index + len(text)
			s.mu.Unlock()
			return
		}
		s.mu.Unlock()
		time.Sleep(5 * time.Millisecond)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t.Fatalf("terminal never rendered %q; last output:\n%q", text, tail(s.data.String(), 2000))
}

func tail(value string, n int) string {
	if len(value) > n {
		return value[len(value)-n:]
	}
	return value
}

func openStudioTerminal(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	controller, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("pseudo-terminals unavailable: %v", err)
	}
	unlock := 0
	var number uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, controller.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		t.Skipf("unlock pseudo-terminal: %v", errno)
	}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, controller.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&number))); errno != 0 {
		t.Skipf("pseudo-terminal number: %v", errno)
	}
	tty, err := os.OpenFile("/dev/pts/"+strconv.FormatUint(uint64(number), 10), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("open pseudo-terminal: %v", err)
	}
	size := struct{ rows, cols, x, y uint16 }{40, 110, 0, 0}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, tty.Fd(), syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size))); errno != 0 {
		t.Fatalf("size pseudo-terminal: %v", errno)
	}
	return controller, tty
}

func TestRichStudioCollectsEveryAnswerThroughTheKeyboard(t *testing.T) {
	if isolateLibraryRaces(t) {
		return
	}
	controller, tty := openStudioTerminal(t)
	view := &screen{}
	go view.consume(t, controller)
	// The terminal side stays open: Bubble Tea's input goroutine may outlive
	// the program and still be reading it.
	t.Cleanup(func() { controller.Close() })
	// Keep the real keyboard and generation flow without processing the full
	// distribution under the race detector's per-question deadline. Full
	// manifest acceptance and terminal_smoke.py exercise the complete template.
	source := wizardFixture(t)
	for _, name := range []string{"internal/metadata/metadata.go", "internal/scaffold/templates/selected_README.md.tmpl"} {
		data, err := os.ReadFile(filepath.Join(repositoryRoot(t), name))
		if err != nil {
			t.Fatal(err)
		}
		// Keep the copied metadata aligned with wizardFixture's module identity.
		data = bytes.ReplaceAll(data, []byte("github.com/gorazana/package-skeleton"), []byte("example.com/acme/skeleton"))
		if err := os.MkdirAll(filepath.Dir(filepath.Join(source, name)), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(source, name), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(source)

	result := make(chan error, 1)
	go func() {
		options := scaffold.Options{DryRun: true, InPlace: true}
		result <- runExperience(context.Background(), source, options, identityInput{repository: "example"}, tty, tty, terminal.Policy{Mode: terminal.Rich})
	}()
	enter, down := "\r", "\x1b[B"
	for _, step := range []struct{ title, keys string }{
		{"Name your package", "-studio" + enter + enter}, // owner becomes gorazana-studio
		{"Describe it", enter + enter + enter},
		{"What kind of package is this?", enter},
		{"How should apps install it?", down + enter}, // Go dependency only
		{"Include examples", enter},
		{"Which Goravel services will your package use?", enter},
		{"Enable example migrations", enter},
		{"Allow full-source copying", enter},
		{"Where should your package be created?", enter},
		{"Ready?", down + down + enter},
	} {
		view.await(t, step.title)
		if _, err := controller.Write([]byte(step.keys)); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("studio: %v", err)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("studio did not finish")
	}
	view.await(t, "Preview finished. No files were changed.")
	view.mu.Lock()
	defer view.mu.Unlock()
	rendered := view.data.String()
	// The banner is separated from earlier terminal output and precedes the
	// first question; each family choice carries its explanation.
	banner := strings.Index(rendered, "GORAZANA · Package studio")
	first := strings.Index(rendered, "Name your package")
	if banner < 0 || first < banner || !strings.Contains(rendered[:banner], "────") {
		t.Errorf("banner missing or not separated (banner=%d first=%d)", banner, first)
	}
	for _, want := range []string{"github.com/gorazana-studio/example", "Go dependency only", "Plain Go library — Standalone Go code; no Goravel required"} {
		if !strings.Contains(rendered, want) {
			t.Errorf("plan omitted %q", want)
		}
	}
	if strings.Contains(rendered, "Which files may apps copy") {
		t.Error("embedded delivery offered publishable resources")
	}
}

func TestRichStudioCancellationLeavesNothingChanged(t *testing.T) {
	if isolateLibraryRaces(t) {
		return
	}
	controller, tty := openStudioTerminal(t)
	view := &screen{}
	go view.consume(t, controller)
	// The terminal side stays open: Bubble Tea's input goroutine may outlive
	// the program and still be reading it.
	t.Cleanup(func() { controller.Close() })
	t.Chdir(repositoryRoot(t))
	result := make(chan error, 1)
	go func() {
		result <- runExperience(context.Background(), repositoryRoot(t), scaffold.Options{DryRun: true, InPlace: true}, identityInput{repository: "example"}, tty, tty, terminal.Policy{Mode: terminal.Rich})
	}()
	view.await(t, "Name your package")
	if _, err := controller.Write([]byte("\x03")); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err != terminal.ErrCancelled {
			t.Fatalf("Ctrl+C returned %v", err)
		}
	case <-time.After(60 * time.Second):
		t.Fatal("studio ignored Ctrl+C")
	}
}
