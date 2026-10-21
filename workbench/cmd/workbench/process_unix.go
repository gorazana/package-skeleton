//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func stopCommand(cmd *exec.Cmd) error {
	if err := cmd.Process.Signal(os.Interrupt); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
