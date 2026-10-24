package ownership

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"
)

const stateDirectory = ".gorazana"
const journalPath = stateDirectory + "/transaction.json"
const lockPath = stateDirectory + "/setup.lock"

// Image is a verified file snapshot. Absent and empty files are distinct.
// Journal images contain source, so journals are private (0700/0600) and ignored
// by Git. Successful operations remove the journal; ledgers contain hashes only.
type Image struct {
	Exists bool   `json:"exists"`
	Data   []byte `json:"data,omitempty"`
	Mode   uint32 `json:"mode,omitempty"`
	Hash   string `json:"sha256,omitempty"`
}
type Change struct {
	Path   string `json:"path"`
	Before Image  `json:"before"`
	After  Image  `json:"after"`
}
type directoryClaim struct {
	Path    string `json:"path"`
	Created bool   `json:"created"`
}

type journal struct {
	Directories []directoryClaim `json:"directories,omitempty"`
	Schema      int              `json:"schema"`
	Committed   bool             `json:"committed"`
	Changes     []Change         `json:"changes"`
}

func transactionPath(name string) bool {
	return portable(name) && name != journalPath && name != lockPath && name != stateDirectory+"/.gitignore" && !strings.HasPrefix(name, stateDirectory+"/.write-")
}

// Changes builds a stable, read-only write plan and captures exact before-images.
// A later Apply refuses to write if any before-image changed after this preview.
func Changes(directory string, desired map[string][]byte) ([]Change, error) {
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	changes := make([]Change, 0, len(desired))
	for name, data := range desired {
		if !transactionPath(name) {
			return nil, fmt.Errorf("unsafe transaction target %q", name)
		}
		if _, err := inspect(directory, name); err != nil {
			return nil, err
		}
		before, err := readImage(root, name)
		if err != nil {
			return nil, err
		}
		after := Image{Exists: true, Data: append([]byte{}, data...), Mode: 0644, Hash: Digest(data)}
		if before.Exists {
			after.Mode = before.Mode
		}
		if !equalImage(before, after) {
			changes = append(changes, Change{Path: name, Before: before, After: after})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	return changes, validateChanges(changes)
}
func readImage(root *os.Root, name string) (Image, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return Image{}, nil
	}
	if err != nil {
		return Image{}, err
	}
	if !info.Mode().IsRegular() {
		return Image{}, fmt.Errorf("not a regular transaction file: %s", name)
	}
	file, err := root.Open(name)
	if err != nil {
		return Image{}, err
	}
	defer file.Close()
	current, err := file.Stat()
	if err != nil {
		return Image{}, err
	}
	if !os.SameFile(info, current) {
		return Image{}, fmt.Errorf("transaction file changed while reading: %s", name)
	}
	data, err := io.ReadAll(io.LimitReader(file, 64<<20))
	if err != nil {
		return Image{}, err
	}
	if int64(len(data)) != current.Size() {
		return Image{}, fmt.Errorf("file too large or changed while reading: %s", name)
	}
	return Image{Exists: true, Data: data, Mode: uint32(info.Mode().Perm()), Hash: Digest(data)}, nil
}
func equalImage(a, b Image) bool {
	return a.Exists == b.Exists && (!a.Exists || (a.Hash == b.Hash && a.Mode == b.Mode))
}
func validateChanges(changes []Change) error {
	seen := map[string]bool{}
	for _, change := range changes {
		if !transactionPath(change.Path) {
			return fmt.Errorf("unsafe transaction target %q", change.Path)
		}
		key := strings.ToLower(change.Path)
		for previous := range seen {
			if key == previous || strings.HasPrefix(key, previous+"/") || strings.HasPrefix(previous, key+"/") {
				return fmt.Errorf("conflicting transaction path %s", change.Path)
			}
		}
		seen[key] = true
		for _, image := range []Image{change.Before, change.After} {
			if image.Exists && (image.Hash != Digest(image.Data) || image.Mode&^0777 != 0) {
				return fmt.Errorf("invalid transaction image for %s", change.Path)
			}
			if !image.Exists && (len(image.Data) != 0 || image.Hash != "") {
				return fmt.Errorf("absent image contains data: %s", change.Path)
			}
		}
	}
	return nil
}
func openState(directory string) (*os.Root, func(), error) {
	if _, err := inspect(directory, lockPath); err != nil {
		return nil, nil, err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return nil, nil, err
	}
	fail := func(e error) (*os.Root, func(), error) { root.Close(); return nil, nil, e }
	if err := root.MkdirAll(stateDirectory, 0700); err != nil {
		return fail(err)
	}
	if err := root.Chmod(stateDirectory, 0700); err != nil {
		return fail(err)
	}
	lock, err := root.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fail(fmt.Errorf("package setup is locked; do not remove %s until all setup processes have stopped: %w", lockPath, err))
	}
	closeState := func() { lock.Close(); root.Remove(lockPath); root.Close() }
	if _, err := fmt.Fprintf(lock, "pid=%d\n", os.Getpid()); err != nil {
		closeState()
		return nil, nil, err
	}
	ignore, err := root.OpenFile(stateDirectory+"/.gitignore", os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err == nil {
		_, err = io.WriteString(ignore, "*\n!.gitignore\n")
		err = errors.Join(err, ignore.Close())
	} else if errors.Is(err, fs.ErrExist) {
		err = nil
	}
	if err != nil {
		closeState()
		return nil, nil, err
	}
	return root, closeState, nil
}

// Apply executes a checked plan under an exclusive setup lock. Each file is
// replaced atomically; ordinary failures roll the entire plan back. A private
// durable journal permits explicit recovery after process termination. This is
// an exclusive source-maintenance operation, not a live database transaction.
// Snapshot reads a validated source file without following symlinks.
func Snapshot(directory, name string) (Image, error) {
	if !transactionPath(name) {
		return Image{}, fmt.Errorf("unsafe snapshot target %q", name)
	}
	if _, err := inspect(directory, name); err != nil {
		return Image{}, err
	}
	root, err := os.OpenRoot(directory)
	if err != nil {
		return Image{}, err
	}
	defer root.Close()
	return readImage(root, name)
}

func ApplyContext(ctx context.Context, directory string, changes []Change) error {
	return applyWithHook(directory, changes, func(int) error { return ctx.Err() })
}

func Apply(directory string, changes []Change) error { return applyWithHook(directory, changes, nil) }
func ApplyWithDirectories(ctx context.Context, directory string, changes []Change, directories []string) error {
	return applyWithClaims(directory, changes, func(int) error { return ctx.Err() }, directories)
}
func applyWithHook(directory string, changes []Change, hook func(int) error) error {
	return applyWithClaims(directory, changes, hook, nil)
}
func validateDirectoryClaims(claims []directoryClaim) error {
	seen := map[string]bool{}
	for _, claim := range claims {
		if !portable(claim.Path) || claim.Path == stateDirectory || strings.HasPrefix(claim.Path, stateDirectory+"/") {
			return fmt.Errorf("invalid owned directory %q", claim.Path)
		}
		for previous := range seen {
			if claim.Path == previous || strings.HasPrefix(previous, claim.Path+"/") || strings.HasPrefix(claim.Path, previous+"/") {
				return errors.New("overlapping owned directory claims")
			}
		}
		seen[claim.Path] = true
	}
	return nil
}

// fault, when set by crash-consistency tests, fails the named step as if the
// operating system had refused it. It is nil in normal operation.
type fault func(step string) error

func (f fault) at(step string) error {
	if f == nil {
		return nil
	}
	return f(step)
}

// run performs op unless the step is failed first, like a refused system call.
func (f fault) run(step string, op func() error) error {
	if err := f.at(step); err != nil {
		return err
	}
	return op()
}

func applyWithClaims(directory string, changes []Change, hook func(int) error, directories []string) error {
	return applyWithFaults(directory, changes, hook, directories, nil)
}

func applyWithFaults(directory string, changes []Change, hook func(int) error, directories []string, inject fault) error {
	if err := validateChanges(changes); err != nil {
		return err
	}
	if len(changes) == 0 {
		return nil
	}
	root, done, err := openState(directory)
	if err != nil {
		return err
	}
	defer done()
	if _, err := root.Lstat(journalPath); err == nil {
		return errors.New("unfinished package transaction; run the package recovery command before retrying")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	// Validate every target before the first write. This also prevents partial
	// application when a different file was edited during the preview.
	for _, change := range changes {
		if _, err := inspect(directory, change.Path); err != nil {
			return err
		}
		current, err := readImage(root, change.Path)
		if err != nil {
			return err
		}
		if !equalImage(current, change.Before) {
			return fmt.Errorf("file changed after preview: %s", change.Path)
		}
	}
	record := journal{Schema: 1, Changes: changes}
	for _, name := range directories {
		record.Directories = append(record.Directories, directoryClaim{Path: name})
	}
	if err := validateDirectoryClaims(record.Directories); err != nil {
		return err
	}
	for _, claim := range record.Directories {
		if _, err := inspect(directory, claim.Path+"/.claim-probe"); err != nil {
			return err
		}
		if _, err := root.Lstat(claim.Path); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("owned source directory must not exist: %s", claim.Path)
		}
	}
	if err := inject.run("save journal", func() error { return saveJournal(root, record) }); err != nil {
		return err
	}
	fail := func(cause error) error {
		if rollbackErr := rollbackWithFaults(directory, root, record, inject); rollbackErr != nil {
			return errors.Join(cause, fmt.Errorf("recovery required; journal retained: %w", rollbackErr))
		}
		if err := inject.run("remove journal after rollback", func() error { return root.Remove(journalPath) }); err != nil {
			return errors.Join(cause, err)
		}
		return cause
	}
	for index := range record.Directories {
		claim := &record.Directories[index]
		if err := root.MkdirAll(path.Dir(claim.Path), 0755); err != nil {
			return fail(err)
		}
		if err := inject.run("claim "+claim.Path, func() error { return root.Mkdir(claim.Path, 0755) }); err != nil {
			return fail(err)
		}
		claim.Created = true
		if err := inject.run("save claim "+claim.Path, func() error { return saveJournal(root, record) }); err != nil {
			return fail(err)
		}
	}
	for i, change := range changes {
		if hook != nil {
			if err := hook(i); err != nil {
				return fail(err)
			}
		}
		if _, err := inspect(directory, change.Path); err != nil {
			return fail(err)
		}
		current, err := readImage(root, change.Path)
		if err != nil {
			return fail(err)
		}
		if !equalImage(current, change.Before) {
			return fail(fmt.Errorf("file changed during transaction: %s", change.Path))
		}
		if equalImage(change.Before, change.After) {
			continue
		}
		if err := inject.at("write " + change.Path); err != nil {
			return fail(err)
		}
		if err := writeImage(root, change.Path, change.After, !change.Before.Exists); err != nil {
			return fail(err)
		}
	}
	record.Committed = true
	if err := inject.run("commit journal", func() error { return saveJournal(root, record) }); err != nil {
		return fail(err)
	}
	if err := inject.run("remove committed journal", func() error { return root.Remove(journalPath) }); err != nil {
		return fmt.Errorf("changes committed; recovery can safely clean the completed journal: %w", err)
	}
	return nil
}
func saveJournal(root *os.Root, record journal) error {
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	return writeImage(root, journalPath, Image{Exists: true, Data: data, Mode: 0600, Hash: Digest(data)}, false)
}
func writeImage(root *os.Root, name string, image Image, exclusive bool) error {
	if !image.Exists {
		err := root.Remove(name)
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	parent := path.Dir(name)
	if err := root.MkdirAll(parent, 0755); err != nil {
		return err
	}
	var nonce [12]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	temporary := path.Join(parent, ".gorazana-write-"+hex.EncodeToString(nonce[:]))
	file, err := root.OpenFile(temporary, os.O_WRONLY|os.O_CREATE|os.O_EXCL, fs.FileMode(image.Mode))
	if err != nil {
		return err
	}
	defer root.Remove(temporary)
	if err := file.Chmod(fs.FileMode(image.Mode)); err != nil {
		file.Close()
		return err
	}
	_, writeErr := file.Write(image.Data)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if exclusive {
		// Hard-linking a staged file claims a new target without replacing a file
		// another editor created after preflight. Supported on Linux/macOS/NTFS.
		return root.Link(temporary, name)
	}
	return root.Rename(temporary, name)
}
func rollback(directory string, root *os.Root, record journal) error {
	return rollbackWithFaults(directory, root, record, nil)
}

func rollbackWithFaults(directory string, root *os.Root, record journal, inject fault) error {
	// Preflight the entire rollback before touching any user file.
	for _, change := range record.Changes {
		if _, err := inspect(directory, change.Path); err != nil {
			return err
		}
		current, err := readImage(root, change.Path)
		if err != nil {
			return err
		}
		if !equalImage(current, change.Before) && !equalImage(current, change.After) {
			return fmt.Errorf("external changes prevent recovery of %s; reconcile it with the retained journal", change.Path)
		}
	}
	for i := len(record.Changes) - 1; i >= 0; i-- {
		change := record.Changes[i]
		current, err := readImage(root, change.Path)
		if err != nil {
			return err
		}
		if equalImage(current, change.Before) {
			continue
		}
		if err := inject.at("restore " + change.Path); err != nil {
			return err
		}
		if err := writeImage(root, change.Path, change.Before, !current.Exists); err != nil {
			return err
		}
	}
	for i := len(record.Directories) - 1; i >= 0; i-- {
		claim := record.Directories[i]
		if claim.Created {
			if err := inject.run("release claim "+claim.Path, func() error { return removeEmptyClaim(root, claim.Path) }); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("owned directory retained (possibly contains later files): %s: %w", claim.Path, err)
			}
		}
	}
	return nil
}

// Recover rolls back an interrupted operation only when current files still
// match a verified before- or after-image. It never overwrites unrelated edits.
func Recover(directory string) error {
	root, done, err := openState(directory)
	if err != nil {
		return err
	}
	defer done()
	image, err := readImage(root, journalPath)
	if err != nil {
		return err
	}
	if !image.Exists {
		return nil
	}
	var record journal
	decoder := json.NewDecoder(bytes.NewReader(image.Data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&record); err != nil {
		return fmt.Errorf("invalid recovery journal: %w", err)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("recovery journal has trailing content")
	}
	if err := validateDirectoryClaims(record.Directories); err != nil {
		return err
	}
	if record.Schema != 1 {
		return errors.New("unsupported recovery journal schema")
	}
	if err := validateChanges(record.Changes); err != nil {
		return err
	}
	if !record.Committed {
		if err := rollback(directory, root, record); err != nil {
			return err
		}
	}
	return root.Remove(journalPath)
}

func removeEmptyClaim(root *os.Root, base string) error {
	directories := []string{}
	err := fs.WalkDir(root.FS(), base, func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			directories = append(directories, name)
		}
		return nil
	})
	if err != nil {
		return err
	}
	sort.Slice(directories, func(i, j int) bool { return len(directories[i]) > len(directories[j]) })
	for _, name := range directories {
		if err := root.Remove(name); err != nil {
			return err
		}
	}
	return nil
}
