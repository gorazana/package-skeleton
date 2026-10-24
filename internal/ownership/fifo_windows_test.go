//go:build windows

package ownership

import "errors"

// Named pipes are not filesystem entries on Windows; callers skip the case.
func makeFIFO(string) error { return errors.New("named pipes are not filesystem entries on Windows") }
