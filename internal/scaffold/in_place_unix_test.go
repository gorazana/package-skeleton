//go:build unix

package scaffold

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

func TestInPlaceLateFailureRestoresDirectoryModesDespiteUmask(t *testing.T) {
	source := inPlaceFixture(t)
	removedName := "empty-template-directory-removed-before-failure"
	removedPath := filepath.Join(source, removedName)
	if err := os.Mkdir(removedPath, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(removedPath, 0777|os.ModeSticky); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "z"), 0755); err != nil {
		t.Fatal(err)
	}
	editInPlaceManifest(t, source, func(config map[string]any) {
		config["cleanup"] = append(config["cleanup"].([]any), removedName, "z")
	})
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	config, err := readManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := collect(root, config, Result{Module: "example.com/acme/parcel", Package: "parcel", Provider: "ParcelServiceProvider"})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planInPlace(root, config, files)
	if err != nil {
		t.Fatal(err)
	}
	// Replacing an empty cleanup directory after planning produces a real
	// identity-check failure late in cleanup, after other directories are gone.
	if err := os.Rename(filepath.Join(source, "z"), filepath.Join(source, "preserved-directory")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "z"), 0755); err != nil {
		t.Fatal(err)
	}
	before := snapshotTree(t, source)
	tx, err := stageInPlace(root, plan, files)
	if err != nil {
		t.Fatal(err)
	}
	// Umask is process-wide; this test deliberately does not run in parallel.
	originalMask := syscall.Umask(0077)
	defer syscall.Umask(originalMask)
	err = tx.commit()
	if err == nil || !strings.Contains(err.Error(), "original files restored") || len(tx.removedDirs) == 0 {
		t.Fatalf("wanted a late cleanup failure with rollback, got %v", err)
	}
	info, err := os.Stat(removedPath)
	if err != nil {
		t.Fatal(err)
	}
	if want := before[removedName].mode; info.Mode() != want {
		t.Errorf("rollback changed directory mode: got %v, want %v", info.Mode(), want)
	}
	if !reflect.DeepEqual(before, snapshotTree(t, source)) {
		t.Fatal("late rollback did not restore original paths, bytes, and modes")
	}
}
