package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

func executeCommand(ctx context.Context, invocation command) error {
	cmd := exec.CommandContext(ctx, invocation.name, invocation.args...)
	cmd.Dir, cmd.Env = invocation.dir, invocation.env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = invocation.stdin, invocation.stdout, invocation.stderr
	// The native server is the direct child, so cancellation cannot strand the
	// application behind a `go run` parent. Give Goravel a chance to shut down;
	// Windows does not support Process.Signal(os.Interrupt), so kill there.
	cmd.Cancel = func() error {
		if err := cmd.Process.Signal(os.Interrupt); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.WaitDelay = 5 * time.Second
	err := cmd.Run()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func currentGoBinary() (string, error) {
	name := "go"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	// A `go run` invocation may have selected a newer Go toolchain automatically.
	// Use that same toolchain instead of an older executable earlier on PATH.
	candidate := filepath.Join(runtime.GOROOT(), "bin", name)
	if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
		return candidate, nil
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("find Go executable: install Go 1.25 or newer and add it to PATH: %w", err)
	}
	return path, nil
}

func colorAllowed(environment []string) bool {
	_, disabled := environmentValue(environment, "NO_COLOR")
	terminal, _ := environmentValue(environment, "TERM")
	return !disabled && terminal != "dumb"
}

func (a application) message(message, style string) {
	if file, ok := a.stdout.(*os.File); ok && colorAllowed(a.environment) {
		if info, err := file.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprintf(a.stdout, "\x1b[%sm%s\x1b[0m\n", style, message)
			return
		}
	}
	fmt.Fprintln(a.stdout, message)
}
