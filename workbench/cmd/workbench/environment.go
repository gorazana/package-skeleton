package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func validateWorkspace(workbench string) error {
	for _, path := range []string{filepath.Join(filepath.Dir(workbench), "go.mod"), filepath.Join(workbench, "go.mod")} {
		if _, err := regularFile(path); err != nil {
			return fmt.Errorf("run inside workbench/, or from the package root with go run -C workbench ./cmd/workbench setup: %w", err)
		}
	}
	info, err := os.Lstat(workbench)
	if err != nil {
		return fmt.Errorf("inspect %s: %w", workbench, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("%s must be a directory, not a symlink or special file", workbench)
	}
	return nil
}

func regularFile(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, fmt.Errorf("inspect %s: %w", path, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s must be a regular file; symlinks and special files are refused", path)
	}
	return info, nil
}

func readRegularFile(path string) (string, error) {
	if _, err := regularFile(path); err != nil {
		return "", err
	}
	contents, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return string(contents), nil
}

func validateEnvironment(directory string) error {
	if _, err := regularFile(filepath.Join(directory, ".env")); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_, err := regularFile(filepath.Join(directory, ".env.example"))
	return err
}

func ensureEnvironment(directory string) (string, bool, error) {
	path := filepath.Join(directory, ".env")
	if contents, err := readRegularFile(path); err == nil {
		return contents, false, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", false, err
	}
	contents, err := readRegularFile(filepath.Join(directory, ".env.example"))
	if err != nil {
		return "", false, err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		// Another setup process may have created it after the initial inspection.
		contents, err := readRegularFile(path)
		return contents, false, err
	}
	if err != nil {
		return "", false, fmt.Errorf("create %s: %w", path, err)
	}
	_, writeErr := file.WriteString(contents)
	closeErr := file.Close()
	if writeErr != nil {
		return "", false, fmt.Errorf("write %s: %w", path, writeErr)
	}
	if closeErr != nil {
		return "", false, fmt.Errorf("close %s: %w", path, closeErr)
	}
	return contents, true, nil
}

// prepareKey keeps nonempty keys untouched. Goravel's key command replaces the
// first literal APP_KEY=<configured value>, so empty quoted values and absent
// entries need a canonical APP_KEY= line before that command runs.
func prepareKey(contents string) (prepared string, hasKey bool, err error) {
	bom := ""
	if strings.HasPrefix(contents, "\ufeff") {
		bom = "\ufeff"
	}
	lines := strings.SplitAfter(strings.TrimPrefix(contents, bom), "\n")
	keyLine := -1
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "export ") || strings.HasPrefix(trimmed, "export\t") {
			trimmed = strings.TrimSpace(strings.TrimPrefix(trimmed, "export"))
		}
		separator := strings.IndexAny(trimmed, "=:")
		if separator < 0 || strings.TrimSpace(trimmed[:separator]) != "APP_KEY" {
			continue
		}
		if keyLine >= 0 {
			return "", false, fmt.Errorf("multiple APP_KEY entries; keep a single APP_KEY entry before running setup")
		}
		keyLine = i
		value := strings.TrimSpace(trimmed[separator+1:])
		comment := ""
		if strings.HasPrefix(value, "#") {
			comment, value = value, ""
		} else if strings.HasPrefix(value, "\"\"") || strings.HasPrefix(value, "''") {
			rest := strings.TrimSpace(value[2:])
			if rest == "" || strings.HasPrefix(rest, "#") {
				comment, value = rest, ""
			}
		}
		if value != "" {
			hasKey = true
			continue
		}
		ending := ""
		if strings.HasSuffix(line, "\r\n") {
			ending = "\r\n"
		} else if strings.HasSuffix(line, "\n") {
			ending = "\n"
		}
		if comment != "" {
			comment = " " + comment
		}
		prefix := line[:strings.Index(line, "APP_KEY")]
		lines[i] = prefix + "APP_KEY=" + comment + ending
	}
	if hasKey {
		return contents, true, nil
	}
	if keyLine < 0 {
		ending := "\n"
		if strings.Contains(contents, "\r\n") {
			ending = "\r\n"
		}
		if contents != "" && !strings.HasSuffix(contents, "\n") {
			lines[len(lines)-1] += ending
		}
		keyLine = len(lines)
		lines = append(lines, "APP_KEY="+ending)
	}
	// A comment or unrelated value can contain APP_KEY= before the active line.
	// Move the empty key ahead of it so Goravel cannot replace that other text.
	if strings.Contains(strings.Join(lines[:keyLine], ""), "APP_KEY=") {
		key := lines[keyLine]
		if !strings.HasSuffix(key, "\n") {
			key += "\n"
		}
		lines = append([]string{key}, append(lines[:keyLine], lines[keyLine+1:]...)...)
	}
	return bom + strings.Join(lines, ""), false, nil
}

func stageEnvironment(directory, contents string) (string, error) {
	file, err := os.CreateTemp(directory, ".env.workbench-*")
	if err != nil {
		return "", fmt.Errorf("prepare temporary environment in %s: %w", directory, err)
	}
	_, writeErr := file.WriteString(contents)
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		removeStagedEnvironment(file.Name())
		return "", fmt.Errorf("write temporary environment in %s: %w", directory, errors.Join(writeErr, closeErr))
	}
	return file.Name(), nil
}

// Goravel 1.18 inserts exactly 32 random characters. Also verify all surrounding
// bytes: upstream can return success after a partial write, and a key alone
// would not prove that the user's other settings survived.
func keyGenerationComplete(prepared, generated string) bool {
	prefix, suffix, ok := strings.Cut(prepared, "APP_KEY=")
	prefix += "APP_KEY="
	if !ok || len(generated) != len(prepared)+32 || !strings.HasPrefix(generated, prefix) || !strings.HasSuffix(generated, suffix) {
		return false
	}
	key := generated[len(prefix) : len(prefix)+32]
	return !strings.ContainsAny(key, "\r\n\t \"'")
}

func replaceEnvironment(staged, path, original string) error {
	info, err := regularFile(path)
	if err != nil {
		return err
	}
	current, err := readRegularFile(path)
	if err != nil {
		return err
	}
	if current != original {
		return fmt.Errorf("%s changed while setup was running; its new contents were preserved, rerun setup", path)
	}
	if _, err := regularFile(staged); err != nil {
		return err
	}
	file, err := os.OpenFile(staged, os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open prepared environment: %w", err)
	}
	modeErr := file.Chmod(info.Mode().Perm())
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(modeErr, syncErr, closeErr); err != nil {
		return fmt.Errorf("save prepared environment for %s: %w", path, err)
	}
	// Both files are in the same directory. Rename replaces only after the
	// complete native result has been checked, written, synced, and closed.
	if err := os.Rename(staged, path); err != nil {
		return fmt.Errorf("replace %s with its prepared environment: %w", path, err)
	}
	return nil
}

func removeStagedEnvironment(path string) {
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		// Windows will not remove a read-only temporary file after a failed
		// replacement. Restore owner-write permission only on our staged file.
		_ = os.Chmod(path, 0600)
		_ = os.Remove(path)
	}
}

func environmentValue(environment []string, key string) (string, bool) {
	for i := len(environment) - 1; i >= 0; i-- {
		name, value, ok := strings.Cut(environment[i], "=")
		if ok && name == key {
			return value, true
		}
	}
	return "", false
}
