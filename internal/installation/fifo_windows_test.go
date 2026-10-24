//go:build windows

package installation_test

import "errors"

// Named pipes are not filesystem entries on Windows; callers skip the case.
func makeFIFO(string) error { return errors.New("named pipes are not filesystem entries on Windows") }
