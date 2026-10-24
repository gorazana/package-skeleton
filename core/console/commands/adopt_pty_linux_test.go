//go:build linux

package commands

import (
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"unsafe"

	"github.com/goravel/framework/contracts/console"
	"github.com/urfave/cli/v3"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

// terminalContext attaches the command to a real pseudo-terminal, because
// adoption only asks for confirmation when both streams are terminals.
type terminalContext struct {
	*commandContext
	tty *os.File
}

func (c *terminalContext) Instance() *cli.Command { return &cli.Command{Reader: c.tty, Writer: c.tty} }

var _ console.Context = (*terminalContext)(nil)

func openTerminal(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	controller, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("pseudo-terminals unavailable: %v", err)
	}
	t.Cleanup(func() { controller.Close() })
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
	t.Cleanup(func() { tty.Close() })
	go func() { _, _ = io.Copy(io.Discard, controller) }()
	return controller, tty
}

func TestAdoptAsksOnATerminalAndHonoursTheAnswer(t *testing.T) {
	if !metadata.AllowSourceOwnership {
		t.Skip("source ownership is disabled for this package profile")
	}
	host, root := hostApplication(t)
	writeFile(t, filepath.Join(root, "go.mod"), "module example.com/host\n\ngo 1.25.0\n\nrequire "+metadata.Module+" v0.0.0\n")
	command := NewAdopt("demo:adopt", host)
	for _, tc := range []struct {
		answer  string
		adopted bool
		message string
	}{
		{"n\n", false, "Cancelled. No source files changed."},
		{"\n", false, "Cancelled. No source files changed."},
		{":cancel\n", false, "Cancelled. No source files changed."},
		{"y\n", true, "Source adopted"},
	} {
		controller, tty := openTerminal(t)
		if _, err := controller.Write([]byte(tc.answer)); err != nil {
			t.Fatal(err)
		}
		ctx := &terminalContext{commandContext: newCommandContext("", nil, map[string]string{"ui": "plain"}), tty: tty}
		err := command.Handle(ctx)
		if err != nil || !ctx.said(tc.message) {
			t.Fatalf("answer %q: %v %v", tc.answer, err, ctx.messages)
		}
		if got := exists(filepath.Join(root, "modules", metadata.Name, "go.mod")); got != tc.adopted {
			t.Fatalf("answer %q: adopted=%v", tc.answer, got)
		}
	}
	// A closed terminal is not interactive: refusal, never implicit consent.
	_, tty := openTerminal(t)
	ctx := &terminalContext{commandContext: newCommandContext("", nil, map[string]string{"ui": "plain", "path": "modules/other"}), tty: tty}
	tty.Close()
	if err := command.Handle(ctx); err == nil || exists(filepath.Join(root, "modules", "other")) {
		t.Fatalf("closed terminal adopted source: %v", err)
	}
}
