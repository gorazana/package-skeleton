package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
)

// Defaults contains the editable metadata suggestions from the template.
type Defaults struct {
	Description string
	Author      string
}

// ReadDefaults reads the same validated manifest used by Generate. It does not
// inspect the user's Git configuration, environment, or other repositories.
func ReadDefaults(source string) (Defaults, error) {
	source, err := filepath.Abs(source)
	if err != nil {
		return Defaults{}, fmt.Errorf("source path: %w", err)
	}
	if err := noSymlinks(source); err != nil {
		return Defaults{}, fmt.Errorf("source: %w", err)
	}
	root, err := os.OpenRoot(source)
	if err != nil {
		return Defaults{}, fmt.Errorf("open template source: %w", err)
	}
	defer root.Close()
	config, err := readManifest(root)
	if err != nil {
		return Defaults{}, err
	}
	if err := validateText("description", config.Defaults.Description); err != nil {
		return Defaults{}, err
	}
	if err := validateText("author", config.Defaults.Author); err != nil {
		return Defaults{}, err
	}
	return Defaults{Description: config.Defaults.Description, Author: config.Defaults.Author}, nil
}
