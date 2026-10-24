package scaffold

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

type originalPath struct {
	name string
	info fs.FileInfo
}

type inPlacePlan struct {
	originals   []originalPath
	directories []originalPath
	removed     []string
}

// Cleanup is an explicit authoring manifest, not the inverse of the generated
// file list. Git metadata and local workbench state must never become cleanup.
func validateCleanup(name string) error {
	if err := portablePath(name); err != nil {
		return err
	}
	for _, component := range strings.Split(strings.ToLower(name), "/") {
		switch component {
		case ".git", ".hg", ".svn":
			return errors.New("version-control metadata must be preserved")
		}
	}
	lower := strings.ToLower(name)
	if lower == "workbench" || (strings.HasPrefix(lower, "workbench/") && excluded(lower)) {
		return errors.New("local workbench state must be preserved")
	}
	return nil
}

func planInPlace(root *os.Root, config manifest, files []file) (inPlacePlan, error) {
	plan := inPlacePlan{}
	originals := map[string]fs.FileInfo{}
	directories := map[string]fs.FileInfo{}
	removed := map[string]bool{}
	generated := map[string]bool{}
	for _, f := range files {
		generated[f.name] = true
		info, err := inspectSource(root, f.source)
		if err != nil {
			return plan, fmt.Errorf("inspect original %s: %w", f.source, err)
		}
		if !sameSnapshot(f.sourceInfo, info) {
			return plan, fmt.Errorf("source changed during configuration: %s", f.source)
		}
		originals[f.source] = f.sourceInfo
	}
	for _, name := range config.Cleanup {
		info, err := inspectSource(root, name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return plan, fmt.Errorf("inspect cleanup %s: %w", name, err)
		}
		if info.IsDir() {
			for target := range generated {
				if target == name || strings.HasPrefix(target, name+"/") {
					return plan, fmt.Errorf("cleanup directory %s contains generated destination %s", name, target)
				}
			}
		}
		err = fs.WalkDir(root.FS(), name, func(current string, item fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if err := validateCleanup(current); err != nil {
				return fmt.Errorf("cleanup %s: %w", current, err)
			}
			if item.Type()&fs.ModeSymlink != 0 {
				return fmt.Errorf("symlink in cleanup path: %s", current)
			}
			info, err := item.Info()
			if err != nil {
				return err
			}
			if info.IsDir() {
				directories[current] = info
			} else if info.Mode().IsRegular() {
				if originals[current] == nil {
					originals[current] = info
				}
			} else {
				return fmt.Errorf("non-regular cleanup file: %s", current)
			}
			return nil
		})
		if err != nil {
			return plan, err
		}
		if !generated[name] {
			removed[name] = true
		}
	}
	for name, info := range originals {
		plan.originals = append(plan.originals, originalPath{name, info})
		if !generated[name] {
			removed[name] = true
		}
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if _, exists := directories[parent]; exists {
				break
			}
			info, err := inspectSource(root, parent)
			if err != nil {
				return plan, err
			}
			directories[parent] = info
		}
	}
	for _, f := range files {
		if err := checkInPlaceDestination(root, f.name, originals); err != nil {
			return plan, err
		}
	}
	for name, info := range directories {
		plan.directories = append(plan.directories, originalPath{name, info})
	}
	sort.Slice(plan.originals, func(i, j int) bool { return plan.originals[i].name < plan.originals[j].name })
	// Prune children before parents; never remove the source directory itself.
	sort.Slice(plan.directories, func(i, j int) bool {
		return len(plan.directories[i].name) > len(plan.directories[j].name)
	})
	for name := range removed {
		covered := false
		for parent := path.Dir(name); parent != "."; parent = path.Dir(parent) {
			if removed[parent] {
				covered = true
				break
			}
		}
		if !covered {
			plan.removed = append(plan.removed, name)
		}
	}
	sort.Strings(plan.removed)
	return plan, nil
}

func sameSnapshot(before, after fs.FileInfo) bool {
	return os.SameFile(before, after) && before.Size() == after.Size() && before.Mode() == after.Mode() && before.ModTime().Equal(after.ModTime())
}

// Inspect only affected destination ancestors. Unrelated trees, including .git
// and ignored runtime directories, are neither traversed nor copied.
func checkInPlaceDestination(root *os.Root, name string, originals map[string]fs.FileInfo) error {
	parent := "."
	components := strings.Split(name, "/")
	for i, component := range components {
		entries, err := readDirectory(root, parent)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.Name() != component && strings.EqualFold(entry.Name(), component) {
				return fmt.Errorf("in-place destination %s conflicts with existing path %s", name, path.Join(parent, entry.Name()))
			}
		}
		current := path.Join(parent, component)
		info, err := root.Lstat(filepath.FromSlash(current))
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink in in-place destination: %s", current)
		}
		if i == len(components)-1 {
			if !info.Mode().IsRegular() || originals[current] == nil {
				return fmt.Errorf("in-place destination already exists outside the selected template files: %s", current)
			}
		} else if !info.IsDir() {
			return fmt.Errorf("in-place destination parent is not a directory: %s", current)
		}
		parent = current
	}
	return nil
}

func readDirectory(root *os.Root, name string) ([]fs.DirEntry, error) {
	if name != "." {
		if _, err := inspectSource(root, name); err != nil {
			return nil, err
		}
	}
	handle, err := root.Open(filepath.FromSlash(name))
	if err != nil {
		return nil, err
	}
	entries, readErr := handle.ReadDir(-1)
	return entries, errors.Join(readErr, handle.Close())
}

type inPlaceTransaction struct {
	root        *os.Root
	directory   string
	plan        inPlacePlan
	files       []file
	backedUp    []originalPath
	installed   []originalPath
	createdDirs []originalPath
	removedDirs []originalPath
	// fault, when set by crash-consistency tests, fails the named step as if
	// the operating system had refused it. It is nil in normal operation.
	fault func(step string) error
}

func (tx *inPlaceTransaction) step(name string) error {
	if tx.fault == nil {
		return nil
	}
	return tx.fault(name)
}

func publishInPlace(root *os.Root, plan inPlacePlan, files []file) error {
	transaction, err := stageInPlace(root, plan, files)
	if err != nil {
		return err
	}
	return transaction.commit()
}

// Stage on the same filesystem as the checkout so every original can be moved
// into backup without copying it or changing its permissions. The root remains
// at the same path throughout, including when it is the running process's cwd.
func stageInPlace(root *os.Root, plan inPlacePlan, files []file) (_ *inPlaceTransaction, err error) {
	directory := ".goravel-configure-" + rand.Text()
	if err := root.Mkdir(directory, 0700); err != nil {
		return nil, fmt.Errorf("create in-place transaction: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, root.RemoveAll(directory))
		}
	}()
	for _, original := range plan.originals {
		if err := root.MkdirAll(filepath.FromSlash(path.Join(directory, "backup", path.Dir(original.name))), 0700); err != nil {
			return nil, err
		}
	}
	for _, f := range files {
		name := filepath.FromSlash(path.Join(directory, "stage", f.name))
		if err := root.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return nil, err
		}
		handle, err := root.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, f.mode)
		if err != nil {
			return nil, err
		}
		_, writeErr := handle.Write(f.data)
		if err := errors.Join(writeErr, handle.Close()); err != nil {
			return nil, err
		}
	}
	return &inPlaceTransaction{root: root, directory: directory, plan: plan, files: files}, nil
}

func (tx *inPlaceTransaction) commit() error {
	if err := tx.apply(); err != nil {
		if rollbackErr := tx.rollback(); rollbackErr != nil {
			return fmt.Errorf("in-place configuration failed: %w; rollback incomplete: %w; originals retained in %s", err, rollbackErr, filepath.Join(tx.root.Name(), tx.directory, "backup"))
		}
		return errors.Join(fmt.Errorf("in-place configuration failed; original files restored: %w", err), tx.root.RemoveAll(tx.directory))
	}
	err := tx.step("remove backup")
	if err == nil {
		err = tx.root.RemoveAll(tx.directory)
	}
	if err != nil {
		return fmt.Errorf("package configured, but could not remove temporary backup %s: %w", filepath.Join(tx.root.Name(), tx.directory), err)
	}
	return nil
}

func (tx *inPlaceTransaction) apply() error {
	for _, original := range tx.plan.originals {
		current, err := inspectSource(tx.root, original.name)
		if err != nil {
			return err
		}
		if !sameSnapshot(original.info, current) {
			return fmt.Errorf("source changed during configuration: %s", original.name)
		}
		if err := tx.step("back up " + original.name); err != nil {
			return fmt.Errorf("back up %s: %w", original.name, err)
		}
		if err := tx.root.Rename(filepath.FromSlash(original.name), filepath.FromSlash(path.Join(tx.directory, "backup", original.name))); err != nil {
			return fmt.Errorf("back up %s: %w", original.name, err)
		}
		tx.backedUp = append(tx.backedUp, original)
	}
	for _, f := range tx.files {
		if err := tx.makeParents(path.Dir(f.name)); err != nil {
			return err
		}
		if err := checkInPlaceDestination(tx.root, f.name, nil); err != nil {
			return err
		}
		staged := filepath.FromSlash(path.Join(tx.directory, "stage", f.name))
		info, err := inspectSource(tx.root, filepath.ToSlash(staged))
		if err != nil {
			return err
		}
		if err := tx.step("install " + f.name); err != nil {
			return fmt.Errorf("install %s: %w", f.name, err)
		}
		if err := tx.root.Rename(staged, filepath.FromSlash(f.name)); err != nil {
			return fmt.Errorf("install %s: %w", f.name, err)
		}
		tx.installed = append(tx.installed, originalPath{f.name, info})
	}
	for _, directory := range tx.plan.directories {
		if err := tx.step("remove directory " + directory.name); err != nil {
			return err
		}
		removed, err := removeEmptyDirectory(tx.root, directory)
		if err != nil {
			return err
		}
		if removed {
			tx.removedDirs = append(tx.removedDirs, directory)
		}
	}
	return nil
}

func (tx *inPlaceTransaction) makeParents(name string) error {
	if name == "." {
		return nil
	}
	parent := "."
	for _, component := range strings.Split(name, "/") {
		parent = path.Join(parent, component)
		info, err := inspectSource(tx.root, parent)
		if errors.Is(err, fs.ErrNotExist) {
			if err := tx.step("create directory " + parent); err != nil {
				return err
			}
			if err := tx.root.Mkdir(filepath.FromSlash(parent), 0755); err != nil {
				return err
			}
			info, err = tx.root.Lstat(filepath.FromSlash(parent))
			if err == nil {
				tx.createdDirs = append(tx.createdDirs, originalPath{parent, info})
			}
		}
		if err != nil {
			return err
		}
		if !info.IsDir() {
			return fmt.Errorf("destination parent is not a directory: %s", parent)
		}
	}
	return nil
}

func removeEmptyDirectory(root *os.Root, directory originalPath) (bool, error) {
	current, err := inspectSource(root, directory.name)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !os.SameFile(directory.info, current) {
		return false, fmt.Errorf("directory changed during configuration: %s", directory.name)
	}
	entries, err := readDirectory(root, directory.name)
	if err != nil || len(entries) != 0 {
		return false, err
	}
	if err := root.Remove(filepath.FromSlash(directory.name)); err != nil {
		return false, err
	}
	return true, nil
}

func (tx *inPlaceTransaction) rollback() error {
	var failures []error
	for i := len(tx.installed) - 1; i >= 0; i-- {
		installed := tx.installed[i]
		current, err := inspectSource(tx.root, installed.name)
		if err == nil && !os.SameFile(installed.info, current) {
			err = fmt.Errorf("installed path changed during rollback: %s", installed.name)
		}
		if err == nil {
			err = tx.step("rollback remove " + installed.name)
		}
		if err == nil {
			err = tx.root.Remove(filepath.FromSlash(installed.name))
		}
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			failures = append(failures, err)
		}
	}
	for i := len(tx.createdDirs) - 1; i >= 0; i-- {
		if err := tx.step("rollback remove directory " + tx.createdDirs[i].name); err != nil {
			failures = append(failures, err)
			continue
		}
		if _, err := removeEmptyDirectory(tx.root, tx.createdDirs[i]); err != nil {
			failures = append(failures, err)
		}
	}
	// These directories were removed child-first, so restore them parent-first.
	for i := len(tx.removedDirs) - 1; i >= 0; i-- {
		directory := tx.removedDirs[i]
		parent := path.Dir(directory.name)
		if parent != "." {
			if _, err := inspectSource(tx.root, parent); err != nil {
				failures = append(failures, err)
				continue
			}
		}
		if err := tx.step("rollback restore directory " + directory.name); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := tx.root.Mkdir(filepath.FromSlash(directory.name), directory.info.Mode().Perm()); err != nil {
			failures = append(failures, err)
			continue
		}
		// Mkdir applies the process umask and accepts only permission bits.
		// Restore the saved mode explicitly, including sticky/setgid bits.
		if err := tx.root.Chmod(filepath.FromSlash(directory.name), directory.info.Mode()); err != nil {
			failures = append(failures, err)
		}
	}
	for _, original := range tx.backedUp {
		if err := checkInPlaceDestination(tx.root, original.name, nil); err != nil {
			failures = append(failures, err)
			continue
		}
		if err := tx.step("rollback restore " + original.name); err != nil {
			failures = append(failures, fmt.Errorf("restore %s: %w", original.name, err))
			continue
		}
		if err := tx.root.Rename(filepath.FromSlash(path.Join(tx.directory, "backup", original.name)), filepath.FromSlash(original.name)); err != nil {
			failures = append(failures, fmt.Errorf("restore %s: %w", original.name, err))
		}
	}
	return errors.Join(failures...)
}
