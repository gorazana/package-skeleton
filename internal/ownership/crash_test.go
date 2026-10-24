package ownership

import (
	"errors"

	"strings"
	"testing"
)

var errInjected = errors.New("injected I/O failure")

// crashFixture is an application with an edited file, a new file and a newly
// claimed directory: every kind of transactional write.
func crashFixture(t *testing.T) (string, []Change) {
	t.Helper()
	root := t.TempDir()
	writeHost(t, root, "config/app.go", "before")
	writeHost(t, root, "go.mod", "module host\n")
	changes, err := Changes(root, map[string][]byte{
		"config/app.go":       []byte("after"),
		"go.mod":              []byte("module host\nreplace x => ./modules/demo\n"),
		"modules/demo/go.mod": []byte("module x\n"),
	})
	if err != nil {
		t.Fatal(err)
	}
	return root, changes
}

func recordSteps(t *testing.T) []string {
	t.Helper()
	root, changes := crashFixture(t)
	steps := []string{}
	err := applyWithFaults(root, changes, nil, []string{"modules/demo"}, func(step string) error {
		steps = append(steps, step)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return steps
}

func assertOriginal(t *testing.T, root string) {
	t.Helper()
	if readHost(t, root, "config/app.go") != "before" || readHost(t, root, "go.mod") != "module host\n" || !absent(t, root, "modules/demo") {
		t.Fatal("application not restored to its original state")
	}
}

func assertApplied(t *testing.T, root string) {
	t.Helper()
	if readHost(t, root, "config/app.go") != "after" || readHost(t, root, "modules/demo/go.mod") != "module x\n" {
		t.Fatal("committed changes were lost")
	}
}

// A failure at any forward step before the commit point rolls everything back:
// original bytes, no claimed directory, no journal and no lock remain.
func TestApplyRollsBackAfterAFailureAtAnyStep(t *testing.T) {
	steps := recordSteps(t)
	if strings.Join(steps, "|") != "save journal|claim modules/demo|save claim modules/demo|write config/app.go|write go.mod|write modules/demo/go.mod|commit journal|remove committed journal" {
		t.Fatalf("unexpected step sequence: %v", steps)
	}
	for _, step := range steps[:len(steps)-1] {
		t.Run(step, func(t *testing.T) {
			root, changes := crashFixture(t)
			err := applyWithFaults(root, changes, nil, []string{"modules/demo"}, func(current string) error {
				if current == step {
					return errInjected
				}
				return nil
			})
			if !errors.Is(err, errInjected) {
				t.Fatalf("got %v", err)
			}
			assertOriginal(t, root)
			if !absent(t, root, journalPath) || !absent(t, root, lockPath) {
				t.Fatal("journal or lock left after a completed rollback")
			}
		})
	}
}

// After the commit point the changes stand: a journal that cannot be removed
// is reported and later cleaned by Recover without undoing anything.
func TestCommittedTransactionSurvivesAFailedJournalCleanup(t *testing.T) {
	root, changes := crashFixture(t)
	err := applyWithFaults(root, changes, nil, []string{"modules/demo"}, func(step string) error {
		if step == "remove committed journal" {
			return errInjected
		}
		return nil
	})
	if !errors.Is(err, errInjected) || !strings.Contains(err.Error(), "changes committed") {
		t.Fatalf("got %v", err)
	}
	assertApplied(t, root)
	if absent(t, root, journalPath) {
		t.Fatal("committed journal was not retained for cleanup")
	}
	if err := Recover(root); err != nil {
		t.Fatal(err)
	}
	assertApplied(t, root)
	if !absent(t, root, journalPath) {
		t.Fatal("recovery did not clean the committed journal")
	}
}

// If the rollback itself is interrupted, the journal is retained and a later
// Recover (for example after a restart) restores the original state exactly.
func TestInterruptedRollbackIsRecoverable(t *testing.T) {
	for _, rollbackStep := range []string{"restore go.mod", "restore config/app.go", "release claim modules/demo", "remove journal after rollback"} {
		t.Run(rollbackStep, func(t *testing.T) {
			root, changes := crashFixture(t)
			err := applyWithFaults(root, changes, nil, []string{"modules/demo"}, func(step string) error {
				if step == "commit journal" || step == rollbackStep {
					return errInjected
				}
				return nil
			})
			if !errors.Is(err, errInjected) {
				t.Fatalf("got %v", err)
			}
			if rollbackStep == "remove journal after rollback" {
				// Rollback finished; only the cleanup failed.
				assertOriginal(t, root)
			} else if !strings.Contains(err.Error(), "recovery required; journal retained") || absent(t, root, journalPath) {
				t.Fatalf("interrupted rollback must retain the journal: %v", err)
			}
			if err := Recover(root); err != nil {
				t.Fatalf("recover: %v", err)
			}
			assertOriginal(t, root)
			if !absent(t, root, journalPath) || !absent(t, root, lockPath) {
				t.Fatal("recovery left state behind")
			}
		})
	}
}
