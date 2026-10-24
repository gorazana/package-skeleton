// Package ownership plans resource publishing without modifying host files.
// Goravel's native vendor:publish performs publication; this planner prevents
// overwrites of application-owned or user-modified files.
package ownership

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Mode string

const (
	Embedded         Mode = "embedded"
	Publishable      Mode = "publishable"
	ApplicationOwned Mode = "application-owned"
	Disabled         Mode = "disabled"
)

type Resource struct {
	Group  string `json:"group"`
	Source string `json:"source"`
	Target string `json:"target"`
	Mode   Mode   `json:"mode"`
	Hash   string `json:"sha256"`
}
type Ledger struct {
	Schema    int        `json:"schema"`
	Module    string     `json:"module"`
	Version   string     `json:"version"`
	Resources []Resource `json:"resources"`
}
type Action string

const (
	Create   Action = "create"
	Preserve Action = "preserve"
	Update   Action = "update"
	Conflict Action = "conflict"
	Skip     Action = "skip"
	Remove   Action = "remove"
)

type Decision struct {
	Resource Resource `json:"resource"`
	Action   Action   `json:"action"`
	Reason   string   `json:"reason,omitempty"`
}

func Digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
func portable(name string) bool {
	if !utf8.ValidString(name) || !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, `\:`) || filepath.IsAbs(name) || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return false
	}
	for _, part := range strings.Split(name, "/") {
		lower := strings.ToLower(part)
		if lower == ".git" || lower == ".hg" || lower == ".svn" || strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return false
		}
		stem := strings.ToUpper(strings.SplitN(part, ".", 2)[0])
		if stem == "CON" || stem == "PRN" || stem == "AUX" || stem == "NUL" {
			return false
		}
		if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) && stem[3] >= '1' && stem[3] <= '9' {
			return false
		}
	}
	return true
}
func (l Ledger) Validate() error {
	if l.Schema != 1 || l.Module == "" || strings.ContainsAny(l.Module, "\r\n\x00") {
		return errors.New("invalid ownership ledger header")
	}
	seen := map[string]bool{}
	for _, r := range l.Resources {
		if !portable(r.Source) || !portable(r.Target) || r.Group == "" {
			return fmt.Errorf("invalid resource paths or group for %q", r.Target)
		}
		switch r.Mode {
		case Embedded, Publishable, ApplicationOwned, Disabled:
		default:
			return fmt.Errorf("unknown resource mode %q", r.Mode)
		}
		if r.Mode == Publishable || r.Mode == ApplicationOwned {
			if len(r.Hash) != 64 {
				return fmt.Errorf("missing sha256 for %s", r.Target)
			}
			if _, err := hex.DecodeString(r.Hash); err != nil {
				return fmt.Errorf("invalid sha256 for %s: %w", r.Target, err)
			}
		}
		key := strings.ToLower(r.Target)
		if seen[key] {
			return fmt.Errorf("duplicate target %s", r.Target)
		}
		for old := range seen {
			if strings.HasPrefix(key, old+"/") || strings.HasPrefix(old, key+"/") {
				return fmt.Errorf("overlapping target %s", r.Target)
			}
		}
		seen[key] = true
	}
	return nil
}

// inspect performs read-only preflight. All writers must independently use
// os.OpenRoot on Go 1.25+ to prevent symlink-swap races during execution.
func inspect(root, relative string) (string, error) {
	if !portable(relative) {
		return "", fmt.Errorf("invalid target %q", relative)
	}
	base, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	rootInfo, err := os.Lstat(base)
	if err != nil {
		return "", fmt.Errorf("inspect application root: %w", err)
	}
	if !rootInfo.IsDir() || rootInfo.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("application root must be a real directory, not a symlink")
	}
	current := base
	parts := strings.Split(relative, "/")
	for i, part := range parts {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", fmt.Errorf("symlink in resource path %s", current)
		}
		if i < len(parts)-1 && !info.IsDir() {
			return "", fmt.Errorf("resource parent is not directory: %s", current)
		}
		if i == len(parts)-1 && !info.Mode().IsRegular() {
			return "", fmt.Errorf("resource target is not file: %s", current)
		}
	}
	return current, nil
}

// Plan never makes writes; callers must abort on Conflict or error.
// Existing user edits are never implicitly overwritten.
func Plan(root string, desired Ledger, previous *Ledger, contents map[string][]byte) ([]Decision, error) {
	if err := desired.Validate(); err != nil {
		return nil, err
	}
	known := map[string]Resource{}
	if previous != nil {
		if err := previous.Validate(); err != nil {
			return nil, err
		}
		if previous.Module != desired.Module {
			return nil, errors.New("previous ledger belongs to another module")
		}
		for _, r := range previous.Resources {
			known[r.Target] = r
		}
	}
	out := make([]Decision, 0, len(desired.Resources))
	for _, r := range desired.Resources {
		decision := Decision{Resource: r, Action: Skip}
		if r.Mode == Disabled || r.Mode == Embedded {
			out = append(out, decision)
			continue
		}
		src, ok := contents[r.Source]
		if !ok || Digest(src) != r.Hash {
			return nil, fmt.Errorf("bundled resource not verified: %s", r.Source)
		}
		target, err := inspect(root, r.Target)
		if err != nil {
			return nil, err
		}
		current, err := os.ReadFile(target)
		original, tracked := known[r.Target]
		switch {
		case errors.Is(err, fs.ErrNotExist):
			decision.Action = Create
		case err != nil:
			return nil, err
		case tracked && original.Mode == ApplicationOwned && r.Mode != ApplicationOwned:
			decision.Action = Conflict
			decision.Reason = "application-owned resources cannot be reclaimed by an upstream release"
		case Digest(current) == r.Hash:
			decision.Action = Preserve
		default:
			switch {
			case !tracked:
				decision.Action = Conflict
				decision.Reason = "untracked application file"
			case Digest(current) != original.Hash:
				decision.Action = Conflict
				decision.Reason = "user-modified application file"
			case r.Mode == ApplicationOwned || original.Mode == ApplicationOwned:
				decision.Action = Conflict
				decision.Reason = "application-owned files are not automatically updated"
			default:
				decision.Action = Update
			}
		}
		out = append(out, decision)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Resource.Target < out[j].Resource.Target })
	return out, nil
}

// PlanRemoval preserves application-owned and modified resources.
func PlanRemoval(root string, installed Ledger) ([]Decision, error) {
	if err := installed.Validate(); err != nil {
		return nil, err
	}
	out := make([]Decision, 0, len(installed.Resources))
	for _, r := range installed.Resources {
		d := Decision{Resource: r, Action: Preserve}
		if r.Mode == Publishable {
			target, err := inspect(root, r.Target)
			if err != nil {
				return nil, err
			}
			data, err := os.ReadFile(target)
			switch {
			case errors.Is(err, fs.ErrNotExist):
				d.Action = Skip
			case err != nil:
				return nil, err
			case Digest(data) == r.Hash:
				d.Action = Remove
			default:
				d.Reason = "user-modified application file"
			}
		}
		out = append(out, d)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Resource.Target < out[j].Resource.Target })
	return out, nil
}
