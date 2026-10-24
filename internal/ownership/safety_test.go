package ownership

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreviouslyApplicationOwnedCannotBeReclaimed(t *testing.T) {
	for _, same := range []bool{false, true} {
		root := t.TempDir()
		old, next := []byte("host owns this"), []byte("new upstream")
		if same {
			next = old
		}
		before, desired := fixture(old), fixture(next)
		before.Resources[0].Mode = ApplicationOwned
		if err := os.MkdirAll(filepath.Join(root, "config"), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, "config/media.go"), old, 0644); err != nil {
			t.Fatal(err)
		}
		decisions, err := Plan(root, desired, &before, map[string][]byte{"templates/config.go": next})
		if err != nil {
			t.Fatal(err)
		}
		if decisions[0].Action != Conflict {
			t.Fatalf("reclaimed application-owned file: %+v", decisions[0])
		}
	}
}

func TestOwnershipRejectsNonPortableAndVersionControlTargets(t *testing.T) {
	for _, target := range []string{".git/config", "app/.git/hooks/post-checkout", "a\x00b", "a\nb", "CON", "dir/NUL.txt", "dir/file.", "dir/file ", "dir/LPT1.log"} {
		l := fixture([]byte("data"))
		l.Resources[0].Target = target
		if err := l.Validate(); err == nil {
			t.Errorf("accepted unsafe target %q", target)
		}
	}
}

func TestOwnershipRejectsRootSymlink(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "app")
	if err := os.Symlink(t.TempDir(), root); err != nil {
		t.Skip(err)
	}
	l := fixture([]byte("data"))
	if _, err := Plan(root, l, nil, map[string][]byte{"templates/config.go": []byte("data")}); err == nil {
		t.Fatal("accepted a symbolic-link host root")
	}
}

func TestRemovalOrderIsStable(t *testing.T) {
	l := fixture([]byte("data"))
	one := l.Resources[0]
	two := one
	two.Target = "config/aaa.go"
	l.Resources = []Resource{one, two}
	plan, err := PlanRemoval(t.TempDir(), l)
	if err != nil {
		t.Fatal(err)
	}
	if plan[0].Resource.Target != "config/aaa.go" {
		t.Fatalf("unstable removal plan: %+v", plan)
	}
}
