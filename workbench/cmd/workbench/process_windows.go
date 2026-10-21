package main

import (
	"os/exec"
	"strconv"
)

func stopCommand(cmd *exec.Cmd) error {
	// Killing only Air would leave its PowerShell/application descendants alive
	// and retain the listener. TASKKILL /T terminates the whole owned process tree.
	if err := exec.Command("taskkill", "/F", "/T", "/PID", strconv.Itoa(cmd.Process.Pid)).Run(); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
