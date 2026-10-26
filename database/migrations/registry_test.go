package migrations

import (
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/metadata"
)

func TestBundledRegistryUsesDeclaredMigrations(t *testing.T) {
	before := metadata.Migrations
	t.Cleanup(func() { metadata.Migrations = before })
	metadata.Migrations = nil
	all, err := All()
	if err != nil || len(all) != 0 {
		t.Fatalf("empty declaration = %v, %v", all, err)
	}
	metadata.Migrations = []metadata.Migration{{Type: "UnregisteredChange", File: "unregistered.go"}}
	if _, err := All(); err == nil || !strings.Contains(err.Error(), "UnregisteredChange") {
		t.Fatalf("missing constructor not identified: %v", err)
	}
	metadata.Migrations = before
	all, err = All()
	if err != nil || len(all) != len(before) {
		t.Fatalf("registry = %v, %v", all, err)
	}
}
