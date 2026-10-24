package ownership

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func readHost(t *testing.T, root, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func absent(t *testing.T, root, name string) bool {
	t.Helper()
	_, err := os.Lstat(filepath.Join(root, name))
	return errors.Is(err, os.ErrNotExist)
}

func TestLedgerValidationRejectsEveryMalformedRecord(t *testing.T) {
	valid := Resource{Group: "config", Source: "a.go", Target: "config/a.go", Mode: Publishable, Hash: Digest([]byte("a"))}
	for _, tc := range []struct {
		name   string
		ledger Ledger
		want   string
	}{
		{"schema", Ledger{Schema: 2, Module: "m"}, "header"},
		{"module", Ledger{Schema: 1}, "header"},
		{"module newline", Ledger{Schema: 1, Module: "m\nx"}, "header"},
		{"source traversal", Ledger{Schema: 1, Module: "m", Resources: []Resource{{Group: "g", Source: "../a", Target: "a", Mode: Embedded}}}, "invalid resource paths"},
		{"empty group", Ledger{Schema: 1, Module: "m", Resources: []Resource{{Source: "a", Target: "a", Mode: Embedded}}}, "invalid resource paths"},
		{"mode", Ledger{Schema: 1, Module: "m", Resources: []Resource{{Group: "g", Source: "a", Target: "a", Mode: "vendored"}}}, "unknown resource mode"},
		{"short hash", Ledger{Schema: 1, Module: "m", Resources: []Resource{{Group: "g", Source: "a", Target: "a", Mode: Publishable, Hash: "abc"}}}, "missing sha256"},
		{"non-hex hash", Ledger{Schema: 1, Module: "m", Resources: []Resource{{Group: "g", Source: "a", Target: "a", Mode: ApplicationOwned, Hash: strings.Repeat("z", 64)}}}, "invalid sha256"},
		{"case-insensitive duplicate", Ledger{Schema: 1, Module: "m", Resources: []Resource{valid, {Group: "g", Source: "b", Target: "CONFIG/A.go", Mode: Embedded}}}, "duplicate target"},
		{"file and directory overlap", Ledger{Schema: 1, Module: "m", Resources: []Resource{valid, {Group: "g", Source: "b", Target: "config/a.go/x", Mode: Embedded}}}, "overlapping target"},
	} {
		if err := tc.ledger.Validate(); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if err := (Ledger{Schema: 1, Module: "m", Resources: []Resource{valid, {Group: "g", Source: "b", Target: "config/b.go", Mode: Disabled}}}).Validate(); err != nil {
		t.Fatalf("valid ledger rejected: %v", err)
	}
}

func TestPortablePathsExcludeVersionControlReservedAndControlNames(t *testing.T) {
	for _, name := range []string{"", ".", "/abs", "a\\b", "c:x", "a/.HG/b", "x/.svn", "trail.", "trail ", "COM1.txt", "lpt9", "aux.go", "bad\x01", string([]byte{0xff})} {
		if portable(name) {
			t.Errorf("accepted %q", name)
		}
	}
	for _, name := range []string{"config/a.go", "COM10", "LPT0", "a/b.c/d"} {
		if !portable(name) {
			t.Errorf("rejected %q", name)
		}
	}
}

func TestInspectRefusesUnsafeRootsParentsAndTargets(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "file", "x")
	if err := os.Mkdir(filepath.Join(root, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ root, name, want string }{
		{root, "../x", "invalid target"},
		{filepath.Join(root, "missing"), "a", "inspect application root"},
		{filepath.Join(root, "file"), "a", "real directory"},
		{root, "file/child", "parent is not directory"},
		{root, "dir", "target is not file"},
	} {
		if _, err := inspect(tc.root, tc.name); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %s: %v", tc.root, tc.name, err)
		}
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Skip(err)
	}
	if _, err := inspect(link, "a"); err == nil {
		t.Fatal("symlinked application root accepted")
	}
}

func TestPlanValidatesInputsAndReportsOwnershipConflicts(t *testing.T) {
	root := t.TempDir()
	data := []byte("v1")
	desired := fixture(data)
	contents := map[string][]byte{"templates/config.go": data}
	if _, err := Plan(root, Ledger{}, nil, contents); err == nil {
		t.Fatal("invalid desired ledger accepted")
	}
	broken := Ledger{Schema: 3, Module: desired.Module}
	if _, err := Plan(root, desired, &broken, contents); err == nil {
		t.Fatal("invalid previous ledger accepted")
	}
	other := fixture(data)
	other.Module = "example.com/other"
	if _, err := Plan(root, desired, &other, contents); err == nil || !strings.Contains(err.Error(), "another module") {
		t.Fatalf("foreign ledger: %v", err)
	}
	if _, err := Plan(root, desired, nil, map[string][]byte{"templates/config.go": []byte("tampered")}); err == nil || !strings.Contains(err.Error(), "not verified") {
		t.Fatalf("tampered bundle: %v", err)
	}
	skipped := desired
	skipped.Resources = []Resource{{Group: "config", Source: "templates/config.go", Target: "config/media.go", Mode: Embedded}, {Group: "stubs", Source: "s", Target: "stubs/a", Mode: Disabled}}
	decisions, err := Plan(root, skipped, nil, nil)
	if err != nil || len(decisions) != 2 || decisions[0].Action != Skip || decisions[1].Action != Skip {
		t.Fatalf("embedded/disabled: %+v %v", decisions, err)
	}
	// A tracked, unmodified publishable file must not silently become owned.
	writeHost(t, root, "config/media.go", "v1")
	owned := fixture([]byte("v2"))
	owned.Resources[0].Mode = ApplicationOwned
	decisions, err = Plan(root, owned, &desired, map[string][]byte{"templates/config.go": []byte("v2")})
	if err != nil || decisions[0].Action != Conflict || !strings.Contains(decisions[0].Reason, "not automatically updated") {
		t.Fatalf("ownership change: %+v %v", decisions, err)
	}
	if err := os.Remove(filepath.Join(root, "config/media.go")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "config/media.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Plan(root, desired, nil, contents); err == nil {
		t.Fatal("directory accepted as a resource target")
	}
}

func TestPlanRemovalOnlyDeletesUnmodifiedPublishedFiles(t *testing.T) {
	root := t.TempDir()
	installed := Ledger{Schema: 1, Module: "m", Resources: []Resource{
		{Group: "config", Source: "a", Target: "config/a.go", Mode: Publishable, Hash: Digest([]byte("a"))},
		{Group: "config", Source: "b", Target: "config/b.go", Mode: Publishable, Hash: Digest([]byte("b"))},
		{Group: "config", Source: "c", Target: "config/c.go", Mode: Publishable, Hash: Digest([]byte("c"))},
		{Group: "source", Source: "d", Target: "modules/d.go", Mode: ApplicationOwned, Hash: Digest([]byte("d"))},
	}}
	writeHost(t, root, "config/a.go", "a")
	writeHost(t, root, "config/b.go", "edited")
	writeHost(t, root, "modules/d.go", "d")
	decisions, err := PlanRemoval(root, installed)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]Action{"config/a.go": Remove, "config/b.go": Preserve, "config/c.go": Skip, "modules/d.go": Preserve}
	for _, decision := range decisions {
		if want[decision.Resource.Target] != decision.Action {
			t.Errorf("%s: %s (%s)", decision.Resource.Target, decision.Action, decision.Reason)
		}
	}
	if readHost(t, root, "config/a.go") != "a" {
		t.Fatal("removal planning wrote files")
	}
	if _, err := PlanRemoval(root, Ledger{}); err == nil {
		t.Fatal("invalid ledger accepted")
	}
	if err := os.Mkdir(filepath.Join(root, "config/c.go"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := PlanRemoval(root, installed); err == nil {
		t.Fatal("directory accepted as an installed file")
	}
}

func TestChangesRejectUnsafeOrOversizedTargets(t *testing.T) {
	root := t.TempDir()
	if _, err := Changes(filepath.Join(root, "missing"), map[string][]byte{"a": nil}); err == nil {
		t.Fatal("missing root accepted")
	}
	// A sparse file proves the 64 MiB read limit without allocating it.
	large, err := os.Create(filepath.Join(root, "large.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if err := large.Truncate(64<<20 + 1); err != nil {
		t.Fatal(err)
	}
	large.Close()
	if _, err := Changes(root, map[string][]byte{"large.bin": []byte("x")}); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversized file: %v", err)
	}
	if _, err := Changes(root, map[string][]byte{"a.go": []byte("x"), "A.GO": []byte("y")}); err == nil || !strings.Contains(err.Error(), "conflicting") {
		t.Fatalf("case-insensitive collision: %v", err)
	}
	// Identical content produces no write at all.
	writeHost(t, root, "same.go", "same")
	changes, err := Changes(root, map[string][]byte{"same.go": []byte("same")})
	if err != nil || len(changes) != 0 {
		t.Fatalf("unchanged file planned a write: %+v %v", changes, err)
	}
	if err := Apply(root, changes); err != nil || !absent(t, root, ".gorazana") {
		t.Fatalf("empty plan touched state: %v", err)
	}
}

func TestApplyValidatesHandBuiltPlans(t *testing.T) {
	root := t.TempDir()
	good := Image{Exists: true, Data: []byte("x"), Mode: 0o644, Hash: Digest([]byte("x"))}
	for name, change := range map[string]Change{
		"unsafe":          {Path: "../x", After: good},
		"hash mismatch":   {Path: "a", After: Image{Exists: true, Data: []byte("x"), Mode: 0o644, Hash: Digest([]byte("y"))}},
		"setuid mode":     {Path: "a", After: Image{Exists: true, Data: []byte("x"), Mode: 0o4755, Hash: Digest([]byte("x"))}},
		"absent has data": {Path: "a", After: Image{Data: []byte("x")}},
		"absent has hash": {Path: "a", Before: Image{Hash: "x"}, After: good},
	} {
		if err := Apply(root, []Change{change}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if err := Apply(root, []Change{{Path: "a", After: good}, {Path: "a/b", After: good}}); err == nil {
		t.Fatal("file/directory conflict accepted")
	}
	if !absent(t, root, "a") {
		t.Fatal("invalid plan wrote files")
	}
}

func TestApplyDeletesFilesAndRestoresThemOnRollback(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "obsolete.go", "old")
	before, err := Snapshot(root, "obsolete.go")
	if err != nil {
		t.Fatal(err)
	}
	add, err := Changes(root, map[string][]byte{"new.go": []byte("new")})
	if err != nil {
		t.Fatal(err)
	}
	plan := append([]Change{{Path: "obsolete.go", Before: before}}, add...)
	stop := errors.New("stop after delete")
	err = applyWithHook(root, plan, func(index int) error {
		if index == 1 {
			return stop
		}
		return nil
	})
	if !errors.Is(err, stop) || readHost(t, root, "obsolete.go") != "old" || !absent(t, root, "new.go") {
		t.Fatalf("rollback after deletion: %v", err)
	}
	if err := Apply(root, plan); err != nil || !absent(t, root, "obsolete.go") || readHost(t, root, "new.go") != "new" {
		t.Fatalf("delete and create: %v", err)
	}
	// Deleting an already-absent file is idempotent at the filesystem level.
	if err := writeImage(mustRoot(t, root), "obsolete.go", Image{}, false); err != nil {
		t.Fatal(err)
	}
}

func mustRoot(t *testing.T, directory string) *os.Root {
	t.Helper()
	root, err := os.OpenRoot(directory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { root.Close() })
	return root
}

func TestApplyDetectsEditsMadeDuringTheTransaction(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "a.go", "a0")
	writeHost(t, root, "b.go", "b0")
	changes, err := Changes(root, map[string][]byte{"a.go": []byte("a1"), "b.go": []byte("b1")})
	if err != nil {
		t.Fatal(err)
	}
	err = applyWithHook(root, changes, func(index int) error {
		if index == 1 {
			writeHost(t, root, "b.go", "edited by another process")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "changed during transaction") || !strings.Contains(err.Error(), "journal retained") {
		t.Fatalf("concurrent edit: %v", err)
	}
	// Rollback is all-or-nothing: an unrecognised file blocks it entirely, so
	// a.go keeps its verified after-image and the foreign edit is untouched.
	if readHost(t, root, "a.go") != "a1" || readHost(t, root, "b.go") != "edited by another process" || absent(t, root, journalPath) {
		t.Fatal("conservative rollback changed files or discarded its journal")
	}
	writeHost(t, root, "b.go", "b0")
	if err := Recover(root); err != nil || readHost(t, root, "a.go") != "a0" || !absent(t, root, journalPath) {
		t.Fatalf("recovery after reconciliation: %v", err)
	}
	// A cancelled context also rolls back before the first write.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	changes, _ = Changes(root, map[string][]byte{"a.go": []byte("a1")})
	if err := ApplyContext(ctx, root, changes); !errors.Is(err, context.Canceled) || readHost(t, root, "a.go") != "a0" {
		t.Fatalf("cancelled apply: %v", err)
	}
}

func TestStateLockAndUnfinishedJournalBlockNewTransactions(t *testing.T) {
	root := t.TempDir()
	changes, err := Changes(root, map[string][]byte{"a.go": []byte("a")})
	if err != nil {
		t.Fatal(err)
	}
	writeHost(t, root, lockPath, "pid=1\n")
	if err := Apply(root, changes); err == nil || !strings.Contains(err.Error(), "locked") {
		t.Fatalf("concurrent setup: %v", err)
	}
	if err := Recover(root); err == nil {
		t.Fatal("recovery ignored the lock")
	}
	if err := os.Remove(filepath.Join(root, lockPath)); err != nil {
		t.Fatal(err)
	}
	writeHost(t, root, journalPath, `{"schema":1,"committed":false,"changes":[]}`)
	if err := Apply(root, changes); err == nil || !strings.Contains(err.Error(), "unfinished") {
		t.Fatalf("unfinished journal: %v", err)
	}
	if !absent(t, root, "a.go") {
		t.Fatal("wrote despite an unfinished journal")
	}
	if !absent(t, root, lockPath) {
		t.Fatal("lock was not released")
	}
	other := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(other, stateDirectory)); err != nil {
		t.Skip(err)
	}
	if err := Apply(other, changes); err == nil {
		t.Fatal("symlinked state directory accepted")
	}
}

func TestRecoverValidatesJournalsBeforeTouchingFiles(t *testing.T) {
	good := Image{Exists: true, Data: []byte("x"), Mode: 0o644, Hash: Digest([]byte("x"))}
	encode := func(record journal) string {
		data, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	for name, content := range map[string]string{
		"syntax":        "{",
		"unknown field": `{"schema":1,"surprise":true}`,
		"trailing":      `{"schema":1,"changes":[]} {}`,
		"schema":        `{"schema":9,"changes":[]}`,
		"claims":        encode(journal{Schema: 1, Directories: []directoryClaim{{Path: ".gorazana/x"}}}),
		"overlap":       encode(journal{Schema: 1, Directories: []directoryClaim{{Path: "a"}, {Path: "a/b"}}}),
		"changes":       encode(journal{Schema: 1, Changes: []Change{{Path: "../x", After: good}}}),
	} {
		root := t.TempDir()
		writeHost(t, root, journalPath, content)
		if err := Recover(root); err == nil {
			t.Errorf("%s: corrupt journal accepted", name)
		}
		if absent(t, root, journalPath) {
			t.Errorf("%s: corrupt journal discarded", name)
		}
	}
	root := t.TempDir()
	if err := Recover(root); err != nil {
		t.Fatalf("no journal: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, journalPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := Recover(root); err == nil {
		t.Fatal("journal directory accepted")
	}
	// A committed journal only needs cleanup; the committed files remain.
	root = t.TempDir()
	writeHost(t, root, "a.go", "x")
	writeHost(t, root, journalPath, encode(journal{Schema: 1, Committed: true, Changes: []Change{{Path: "a.go", After: good}}}))
	if err := Recover(root); err != nil || readHost(t, root, "a.go") != "x" || !absent(t, root, journalPath) {
		t.Fatalf("committed journal: %v", err)
	}
}

func TestRecoverRollsBackAnInterruptedDirectoryClaim(t *testing.T) {
	root := t.TempDir()
	changes, err := Changes(root, map[string][]byte{"modules/demo/go.mod": []byte("module demo\n"), "go.mod": []byte("module host\n")})
	if err != nil {
		t.Fatal(err)
	}
	// Simulate termination: write the first file, then keep the journal.
	interrupted := errors.New("killed")
	err = applyWithClaims(root, changes, func(index int) error {
		if index == 1 {
			// Make rollback impossible so the journal is retained.
			writeHost(t, root, "go.mod", "edited")
			return interrupted
		}
		return nil
	}, []string{"modules/demo"})
	if !errors.Is(err, interrupted) || absent(t, root, journalPath) {
		t.Fatalf("interruption: %v", err)
	}
	if err := Recover(root); err == nil {
		t.Fatal("recovery overwrote a later edit")
	}
	if err := os.Remove(filepath.Join(root, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if err := Recover(root); err != nil {
		t.Fatal(err)
	}
	if !absent(t, root, "modules/demo") || !absent(t, root, journalPath) {
		t.Fatal("recovery left the claimed directory or journal")
	}
}

func TestRollbackRetainsAClaimedDirectoryContainingLaterFiles(t *testing.T) {
	root := t.TempDir()
	changes, err := Changes(root, map[string][]byte{"modules/demo/go.mod": []byte("module demo\n")})
	if err != nil {
		t.Fatal(err)
	}
	stop := errors.New("stop")
	err = applyWithClaims(root, changes, func(int) error {
		writeHost(t, root, "modules/demo/notes/user.txt", "keep me")
		return stop
	}, []string{"modules/demo"})
	if !errors.Is(err, stop) || !strings.Contains(err.Error(), "owned directory retained") {
		t.Fatalf("rollback: %v", err)
	}
	if readHost(t, root, "modules/demo/notes/user.txt") != "keep me" {
		t.Fatal("rollback deleted a later user file")
	}
}

func TestDirectoryClaimsAreValidated(t *testing.T) {
	root := t.TempDir()
	changes, err := Changes(root, map[string][]byte{"modules/demo/go.mod": []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	for _, claims := range [][]string{{".gorazana"}, {"../x"}, {"modules", "modules/demo"}, {"modules/demo", "modules/demo"}} {
		if err := ApplyWithDirectories(context.Background(), root, changes, claims); err == nil {
			t.Errorf("claims %v accepted", claims)
		}
	}
	writeHost(t, root, "modules/file", "x")
	if err := ApplyWithDirectories(context.Background(), root, changes, []string{"modules/file/demo"}); err == nil {
		t.Fatal("claim below a file accepted")
	}
}

func TestSnapshotIsReadOnlyAndConfined(t *testing.T) {
	root := t.TempDir()
	if _, err := Snapshot(root, ".gorazana/transaction.json"); err == nil {
		t.Fatal("state files are not snapshot targets")
	}
	if _, err := Snapshot(filepath.Join(root, "missing"), "a"); err == nil {
		t.Fatal("missing root accepted")
	}
	image, err := Snapshot(root, "absent.go")
	if err != nil || image.Exists {
		t.Fatalf("absent file: %+v %v", image, err)
	}
	if err := syscall.Mkfifo(filepath.Join(root, "pipe"), 0o644); err != nil {
		t.Skip(err)
	}
	if _, err := Snapshot(root, "pipe"); err == nil {
		t.Fatal("named pipe accepted as a source file")
	}
}

func TestReadGuardsAbortWithoutRewritingTheirFiles(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "bootstrap/app.go", "app")
	guard, err := Snapshot(root, "bootstrap/app.go")
	if err != nil {
		t.Fatal(err)
	}
	add, err := Changes(root, map[string][]byte{"config/a.go": []byte("a")})
	if err != nil {
		t.Fatal(err)
	}
	plan := append([]Change{{Path: "bootstrap/app.go", Before: guard, After: guard}}, add...)
	if err := Apply(root, plan); err != nil || readHost(t, root, "config/a.go") != "a" {
		t.Fatalf("guarded apply: %v", err)
	}
	writeHost(t, root, "bootstrap/app.go", "changed")
	plan[1].Before, plan[1].After = plan[1].After, plan[1].Before
	if err := Apply(root, plan); err == nil || !strings.Contains(err.Error(), "changed after preview") {
		t.Fatalf("stale guard: %v", err)
	}
	if readHost(t, root, "config/a.go") != "a" {
		t.Fatal("stale guard did not prevent writes")
	}
}
