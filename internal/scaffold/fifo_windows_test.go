//go:build windows

package scaffold

import "errors"

// Named pipes are not filesystem entries on Windows; callers skip the case.
func makeFIFO(string) error { return errors.New("named pipes are not filesystem entries on Windows") }
