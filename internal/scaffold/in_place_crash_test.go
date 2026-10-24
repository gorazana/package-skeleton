package scaffold

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// stagedInPlace prepares a real in-place transaction over a fresh fixture.
func stagedInPlace(t *testing.T) (*inPlaceTransaction, string, map[string]treeEntry) {
	t.Helper()
	source := inPlaceFixture(t)
	// Installing into a brand-new nested directory exercises directory
	// creation during apply and its removal during rollback.
	editInPlaceManifest(t, source, func(config map[string]any) {
		config["entries"] = append(config["entries"].([]any), map[string]any{"source": "resources/greeting.stub", "target": "extras/nested/greeting.stub"})
	})
	before := snapshotTree(t, source)
	root, err := os.OpenRoot(source)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	config, err := readManifest(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := collect(root, config, Result{Module: "example.com/acme/parcel/v2", Package: "parcel", Provider: "ParcelServiceProvider", WithMigrations: true})
	if err != nil {
		t.Fatal(err)
	}
	plan, err := planInPlace(root, config, files)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := stageInPlace(root, plan, files)
	if err != nil {
		t.Fatal(err)
	}
	return tx, source, before
}

var errInjected = errors.New("injected I/O failure")

// failAt fails exactly the steps whose index (in call order) is listed.
func failAt(indexes ...int) (func(string) error, *[]string) {
	steps := []string{}
	fail := map[int]bool{}
	for _, index := range indexes {
		fail[index] = true
	}
	return func(step string) error {
		steps = append(steps, step)
		if fail[len(steps)-1] {
			return errInjected
		}
		return nil
	}, &steps
}

func leftovers(t *testing.T, source string) []string {
	t.Helper()
	entries, err := os.ReadDir(source)
	if err != nil {
		t.Fatal(err)
	}
	found := []string{}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".goravel-configure-") {
			found = append(found, entry.Name())
		}
	}
	return found
}

// Every fallible step of an in-place configuration is failed in turn. Each
// failure must leave the checkout byte-for-byte as it was, with no backup left.
func TestInPlaceRestoresTheCheckoutAfterAFailureAtAnyStep(t *testing.T) {
	tx, _, _ := stagedInPlace(t)
	record, steps := failAt()
	tx.fault = record
	if err := tx.commit(); err != nil {
		t.Fatalf("baseline transaction: %v", err)
	}
	all := append([]string(nil), (*steps)...)
	applySteps := 0
	for _, step := range all {
		if step != "remove backup" {
			applySteps++
		}
	}
	if applySteps < 5 || !strings.HasPrefix(all[0], "back up ") || !strings.Contains(strings.Join(all, "\n"), "create directory extras/nested") {
		t.Fatalf("too few steps to be meaningful: %v", all)
	}
	for index := 0; index < applySteps; index++ {
		t.Run(all[index], func(t *testing.T) {
			tx, source, before := stagedInPlace(t)
			fault, _ := failAt(index)
			tx.fault = fault
			err := tx.commit()
			if !errors.Is(err, errInjected) || !strings.Contains(err.Error(), "original files restored") {
				t.Fatalf("got %v", err)
			}
			if after := snapshotTree(t, source); !reflect.DeepEqual(before, after) {
				t.Fatal("checkout not restored byte-for-byte")
			}
			if rest := leftovers(t, source); len(rest) != 0 {
				t.Fatalf("transaction directory left behind: %v", rest)
			}
		})
	}
}

func TestInPlaceReportsAFailedBackupCleanupWithoutUndoingSuccess(t *testing.T) {
	tx, source, _ := stagedInPlace(t)
	tx.fault = func(step string) error {
		if step == "remove backup" {
			return errInjected
		}
		return nil
	}
	err := tx.commit()
	if !errors.Is(err, errInjected) || !strings.Contains(err.Error(), "package configured, but could not remove temporary backup") {
		t.Fatalf("got %v", err)
	}
	if !strings.Contains(read(t, filepath.Join(source, "go.mod")), "example.com/acme/parcel/v2") {
		t.Fatal("successful configuration was undone")
	}
}

// When the rollback itself is interrupted, nothing is deleted: the error
// names the retained backup so the owner can finish restoring by hand.
func TestInPlaceRetainsBackupsWhenRollbackIsInterrupted(t *testing.T) {
	tx, _, _ := stagedInPlace(t)
	record, steps := failAt()
	tx.fault = record
	if err := tx.commit(); err != nil {
		t.Fatal(err)
	}
	// Fail the last install, then each kind of rollback step in turn.
	lastInstall := -1
	for i, step := range *steps {
		if strings.HasPrefix(step, "install ") {
			lastInstall = i
		}
	}
	for _, kind := range []string{"rollback remove ", "rollback remove directory ", "rollback restore "} {
		t.Run(strings.TrimSpace(kind), func(t *testing.T) {
			tx, source, _ := stagedInPlace(t)
			calls := 0
			failedRollback := false
			tx.fault = func(step string) error {
				calls++
				if calls-1 == lastInstall {
					return errInjected
				}
				if !failedRollback && strings.HasPrefix(step, kind) && (kind != "rollback remove " || !strings.HasPrefix(step, "rollback remove directory ")) {
					failedRollback = true
					return errInjected
				}
				return nil
			}
			err := tx.commit()
			if !failedRollback {
				t.Skipf("this fixture has no %q step", kind)
			}
			if err == nil || !strings.Contains(err.Error(), "rollback incomplete") || !strings.Contains(err.Error(), "originals retained in") {
				t.Fatalf("got %v", err)
			}
			if rest := leftovers(t, source); len(rest) != 1 {
				t.Fatalf("backup must be retained for manual recovery, found %v", rest)
			}
		})
	}
}
