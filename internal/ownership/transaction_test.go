package ownership

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTransactionChecksSnapshotsAndPreservesUserEdits(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "config/demo.go", "before")
	changes, err := Changes(root, map[string][]byte{"config/demo.go": []byte("after"), "app/new.go": []byte("new")})
	if err != nil {
		t.Fatal(err)
	}
	writeHost(t, root, "config/demo.go", "edited during preview")
	if err := Apply(root, changes); err == nil {
		t.Fatal("overwrote post-preview edit")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "config/demo.go")); string(data) != "edited during preview" {
		t.Fatal("lost edit")
	}
	if _, err := os.Stat(filepath.Join(root, "app/new.go")); !os.IsNotExist(err) {
		t.Fatal("partially applied stale plan")
	}
}
func TestTransactionAppliesAllChangesAndRemovesJournal(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "config/demo.go", "before")
	changes, err := Changes(root, map[string][]byte{"config/demo.go": []byte("after"), "app/new.go": []byte("new")})
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(root, changes); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"config/demo.go": "after", "app/new.go": "new"} {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err != nil || string(b) != want {
			t.Fatalf("%s: %s %v", name, b, err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, ".gorazana", "transaction.json")); !os.IsNotExist(err) {
		t.Fatal("completed journal remains")
	}
}
func TestTransactionRollsBackOnOrdinaryFailure(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "a.go", "before")
	changes, err := Changes(root, map[string][]byte{"a.go": []byte("after"), "z.go": []byte("new")})
	if err != nil {
		t.Fatal(err)
	}
	sentinel := errors.New("simulated I/O error")
	err = applyWithHook(root, changes, func(index int) error {
		if index == 1 {
			return sentinel
		}
		return nil
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("error %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "a.go"))
	if string(b) != "before" {
		t.Fatalf("failed rollback: %s", b)
	}
	if _, err := os.Stat(filepath.Join(root, "z.go")); !os.IsNotExist(err) {
		t.Fatal("failed create left file")
	}
}
func TestTransactionRecoveryRefusesToDestroyLaterEdits(t *testing.T) {
	root := t.TempDir()
	writeHost(t, root, "a.go", "before")
	changes, err := Changes(root, map[string][]byte{"a.go": []byte("after"), "z.go": []byte("new")})
	if err != nil {
		t.Fatal(err)
	}
	err = applyWithHook(root, changes, func(index int) error {
		if index == 1 {
			writeHost(t, root, "a.go", "external edit")
			return errors.New("stop")
		}
		return nil
	})
	if err == nil || !strings.Contains(err.Error(), "recovery") {
		t.Fatalf("expected retained recovery journal: %v", err)
	}
	if err := Recover(root); err == nil {
		t.Fatal("recovered over external changes")
	}
	b, _ := os.ReadFile(filepath.Join(root, "a.go"))
	if string(b) != "external edit" {
		t.Fatal("lost external edits")
	}
	// Owner explicitly restores the known after-image, then rollback is safe.
	writeHost(t, root, "a.go", "after")
	if err := Recover(root); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(root, "a.go"))
	if string(b) != "before" {
		t.Fatal("did not restore original")
	}
}
func TestTransactionRejectsSymlinksAndControlPaths(t *testing.T) {
	for _, target := range []string{"../escape", ".git/config", ".gorazana/transaction.json", "nested/NUL"} {
		if _, err := Changes(t.TempDir(), map[string][]byte{target: []byte("no")}); err == nil {
			t.Errorf("accepted %s", target)
		}
	}
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, "config")); err != nil {
		t.Skip(err)
	}
	if _, err := Changes(root, map[string][]byte{"config/x.go": []byte("no")}); err == nil {
		t.Fatal("accepted symlink")
	}
}
func writeHost(t *testing.T, root, name, data string) {
	t.Helper()
	target := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestTransactionClaimsAnEntireNewOwnedDirectory(t *testing.T) {
	root := t.TempDir()
	changes, err := Changes(root, map[string][]byte{"modules/demo/go.mod": []byte("module example.com/demo\n")})
	if err != nil {
		t.Fatal(err)
	}
	if err := ApplyWithDirectories(context.Background(), root, changes, []string{"modules/demo"}); err != nil {
		t.Fatal(err)
	}
	if err := ApplyWithDirectories(context.Background(), root, changes, []string{"modules/demo"}); err == nil {
		t.Fatal("reclaimed an existing directory")
	}
}
func TestDirectoryClaimRefusesAConcurrentCreator(t *testing.T) {
	root := t.TempDir()
	changes, err := Changes(root, map[string][]byte{"modules/demo/go.mod": []byte("module example.com/demo\n")})
	if err != nil {
		t.Fatal(err)
	}
	writeHost(t, root, "modules/demo/user.go", "package user")
	if err := ApplyWithDirectories(context.Background(), root, changes, []string{"modules/demo"}); err == nil {
		t.Fatal("adopted an existing application directory")
	}
	b, _ := os.ReadFile(filepath.Join(root, "modules/demo/user.go"))
	if string(b) != "package user" {
		t.Fatal("lost user file")
	}
}
