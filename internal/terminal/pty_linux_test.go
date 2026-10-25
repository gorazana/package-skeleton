//go:build linux

package terminal

import (
	"bytes"
	"context"
	"os"
	"strconv"
	"syscall"
	"testing"
	"unsafe"
)

// openPTY returns a real pseudo-terminal pair using only the standard library,
// so terminal detection and size handling are verified against the kernel.
func openPTY(t *testing.T, rows, cols uint16) (controller, terminal *os.File) {
	t.Helper()
	controller, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("pseudo-terminals unavailable: %v", err)
	}
	t.Cleanup(func() { controller.Close() })
	unlock := 0
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, controller.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		t.Skipf("unlock pseudo-terminal: %v", errno)
	}
	var number uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, controller.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&number))); errno != 0 {
		t.Skipf("pseudo-terminal number: %v", errno)
	}
	terminal, err = os.OpenFile("/dev/pts/"+strconv.FormatUint(uint64(number), 10), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("open pseudo-terminal: %v", err)
	}
	t.Cleanup(func() { terminal.Close() })
	resize(t, terminal, rows, cols)
	return controller, terminal
}

func resize(t *testing.T, terminal *os.File, rows, cols uint16) {
	t.Helper()
	size := struct{ rows, cols, x, y uint16 }{rows, cols, 0, 0}
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, terminal.Fd(), syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size))); errno != 0 {
		t.Fatalf("resize pseudo-terminal: %v", errno)
	}
}

func TestDetectRecognisesRealTerminalsButNotDevNull(t *testing.T) {
	_, tty := openPTY(t, 24, 80)
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("CI", "")
	os.Unsetenv("NO_COLOR")
	env := Detect(tty, tty, false)
	if !env.InputTTY || !env.OutputTTY || env.CI || env.NoColor || env.Term != "xterm-256color" {
		t.Fatalf("pseudo-terminal not detected: %+v", env)
	}
	policy, err := Resolve("auto", env)
	if err != nil || policy.Mode != Rich || !policy.Color {
		t.Fatalf("interactive terminal policy: %+v %v", policy, err)
	}
	null, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	// /dev/null is a character device but not a terminal.
	if env := Detect(null, null, false); env.InputTTY || env.OutputTTY {
		t.Fatalf("/dev/null treated as a terminal: %+v", env)
	}
}

func TestRichFormsFitSmallAndResizedTerminals(t *testing.T) {
	if isolateLibraryRaces(t) {
		return
	}
	controller, tty := openPTY(t, 6, 10)
	// Drain rendering so the form never blocks on a full terminal buffer.
	go func() { _, _ = bytes.NewBuffer(nil).ReadFrom(controller) }()
	for _, size := range [][2]uint16{{6, 10}, {40, 200}, {10, 30}} {
		resize(t, tty, size[0], size[1])
		ui := New(bytesReader(keyEnter), tty, Policy{Mode: Rich})
		value, err := ui.Input(context.Background(), "Package", "media", nil)
		if err != nil || value != "media" {
			t.Fatalf("terminal %dx%d: %q %v", size[0], size[1], value, err)
		}
	}
}

func bytesReader(value string) *bytes.Reader { return bytes.NewReader([]byte(value)) }
