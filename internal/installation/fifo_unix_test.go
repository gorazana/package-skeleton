//go:build !windows

package installation_test

import "syscall"

// makeFIFO creates a named pipe: a special file the code must never read as
// source or delete as cleanup.
func makeFIFO(name string) error { return syscall.Mkfifo(name, 0o644) }
