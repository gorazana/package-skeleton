// Package resources loads application overrides and bundled package resources.
package resources

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"

	packageresources "github.com/elcomware/goravel-package-skeleton/resources"
)

// Loader reads resources from an optional application override directory.
type Loader struct {
	overrideDir string
}

// New creates a resource loader. An empty overrideDir selects bundled defaults.
func New(overrideDir string) *Loader {
	return &Loader{overrideDir: overrideDir}
}

// Read reads one resource by its portable, slash-separated relative name.
// Published files take precedence; a missing file or override directory falls
// back to the embedded resource. Other filesystem errors are returned unchanged.
func (l *Loader) Read(name string) ([]byte, error) {
	// fs.ValidPath permits backslashes and colons. Reject them as well so a
	// resource name cannot become a separator, drive path, or stream on Windows.
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, `\:`) {
		return nil, &fs.PathError{Op: "read", Path: name, Err: fs.ErrInvalid}
	}

	if l.overrideDir != "" {
		root, err := os.OpenRoot(l.overrideDir)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		} else {
			defer root.Close()

			// Root.Open permits contained symlinks and rejects symlink escapes.
			file, err := root.Open(name)
			if err == nil {
				defer file.Close()
				return io.ReadAll(file)
			}
			if !errors.Is(err, fs.ErrNotExist) {
				return nil, err
			}
		}
	}

	return packageresources.ReadStub(name)
}
