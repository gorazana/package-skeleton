package ownership

import (
	"os"
	"path/filepath"
	"testing"
)

func fixture(b []byte) Ledger {
	return Ledger{Schema: 1, Module: "example.com/acme/media", Version: "v1", Resources: []Resource{{Group: "config", Source: "templates/config.go", Target: "config/media.go", Mode: Publishable, Hash: Digest(b)}}}
}

func TestPlanIsNonDestructive(t *testing.T) {
	root := t.TempDir()
	old := []byte("old")
	desired := fixture(old)
	contents := map[string][]byte{"templates/config.go": old}
	check := func(want Action, previous *Ledger) {
		t.Helper()
		got, err := Plan(root, desired, previous, contents)
		if err != nil || len(got) != 1 || got[0].Action != want {
			t.Fatalf("want %s got %+v error %v", want, got, err)
		}
	}
	check(Create, nil)
	target := filepath.Join(root, "config", "media.go")
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, old, 0644); err != nil {
		t.Fatal(err)
	}
	check(Preserve, nil)
	if err := os.WriteFile(target, []byte("custom"), 0644); err != nil {
		t.Fatal(err)
	}
	check(Conflict, nil)
	check(Conflict, &desired)
}

func TestUpgradeRequiresUnmodifiedPreviousVersion(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
		t.Fatal(err)
	}
	old, newContent := []byte("old"), []byte("new")
	if err := os.WriteFile(filepath.Join(root, "config", "media.go"), old, 0644); err != nil {
		t.Fatal(err)
	}
	before, after := fixture(old), fixture(newContent)
	got, err := Plan(root, after, &before, map[string][]byte{"templates/config.go": newContent})
	if err != nil || got[0].Action != Update {
		t.Fatalf("upgrade: %+v %v", got, err)
	}
	removed, err := PlanRemoval(root, before)
	if err != nil || removed[0].Action != Remove {
		t.Fatalf("remove: %+v %v", removed, err)
	}
	before.Resources[0].Mode = ApplicationOwned
	removed, err = PlanRemoval(root, before)
	if err != nil || removed[0].Action != Preserve {
		t.Fatalf("host-owned removal: %+v %v", removed, err)
	}
}

func TestRejectTraversalAndSymlinks(t *testing.T) {
	for _, target := range []string{"../secret", "/tmp/escape", "a/../../escape", "C:thing", `a\b`, "."} {
		l := fixture([]byte("safe"))
		l.Resources[0].Target = target
		if err := l.Validate(); err == nil {
			t.Errorf("accepted invalid target %q", target)
		}
	}
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "config")); err != nil {
		t.Skip(err)
	}
	l := fixture([]byte("safe"))
	if _, err := Plan(root, l, nil, map[string][]byte{"templates/config.go": []byte("safe")}); err == nil {
		t.Fatal("followed symlink")
	}
}
