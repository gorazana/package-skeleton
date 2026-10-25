package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gorazana/package-skeleton/internal/terminal"
)

// destinationPath is a read-only, early usability check. The generator still
// validates the complete plan and exclusively claims the destination on apply.
func destinationPath(source, value string) (string, error) {
	if value == "" {
		return "", errors.New("Enter a path for the new package folder.")
	}
	destination, err := filepath.Abs(value)
	if err != nil {
		return "", fmt.Errorf("Cannot resolve this path: %s", terminal.SafeText(err.Error()))
	}
	source, err = filepath.Abs(source)
	if err != nil {
		return "", fmt.Errorf("Cannot resolve the template folder: %s", terminal.SafeText(err.Error()))
	}
	relative, err := filepath.Rel(source, destination)
	if err == nil && (relative == "." || filepath.IsLocal(relative)) {
		return "", errors.New("Choose a location outside this template, such as ../billing.")
	}
	if _, err := os.Lstat(destination); err == nil {
		return "", errors.New("This path already exists. Choose a new folder name.")
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("Cannot access this path: %s", terminal.SafeText(err.Error()))
	}
	parent := filepath.Dir(destination)
	info, err := os.Stat(parent)
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("Parent folder does not exist: %s. Create it first, then try again.", terminal.SafeText(parent))
	}
	if err != nil {
		return "", fmt.Errorf("Cannot access the parent folder: %s", terminal.SafeText(err.Error()))
	}
	if !info.IsDir() {
		return "", fmt.Errorf("The parent path must be a folder: %s.", terminal.SafeText(parent))
	}
	for ancestor := parent; ; ancestor = filepath.Dir(ancestor) {
		entry, err := os.Lstat(ancestor)
		if err != nil {
			return "", fmt.Errorf("Cannot check the parent folder: %s", terminal.SafeText(err.Error()))
		}
		if entry.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Choose a path without symbolic links in its parent folders.")
		}
		if filepath.Dir(ancestor) == ancestor {
			break
		}
	}
	return destination, nil
}

func (p *formPresenter) destination(ctx context.Context, source, suggestion string) (string, error) {
	hint := "Setup creates this folder after confirmation."
	value, err := p.WithHint(hint).Input(ctx, "New package folder path", suggestion, func(value string) error {
		_, err := destinationPath(source, value)
		return err
	})
	if err != nil {
		return "", err
	}
	// Resolve the accepted value without a callback reading live form state.
	destination, err := filepath.Abs(value)
	if err != nil {
		return "", err
	}
	if err := p.Summary("Folder to create", []terminal.Row{{Label: "Path", Value: destination}}); err != nil {
		return "", err
	}
	return destination, nil
}
