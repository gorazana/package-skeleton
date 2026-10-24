package installation_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/ownership"
)

func TestPublicationPlanPreviewApplyAndSafeUpdates(t *testing.T) {
	if !metadata.PublishConfig {
		t.Skip("this profile exposes no config publication")
	}
	host, root := fixture(t, "modern")
	content := "package config\n// original\n"
	reader := func(string) ([]byte, error) { return []byte(content), nil }
	plan, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, ReadResource: reader})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(host.ConfigFile); !os.IsNotExist(err) {
		t.Fatal("preview wrote resources")
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read(t, host.ConfigFile) != content {
		t.Fatal("publication content mismatch")
	}
	content = "package config\n// updated\n"
	plan, err = host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, Update: true, ReadResource: reader})
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read(t, host.ConfigFile) != content {
		t.Fatal("unmodified tracked resource did not update")
	}
	write(t, host.ConfigFile, "package config\n// user edit\n")
	content = "package config\n// next\n"
	if _, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, Update: true, ReadResource: reader}); err == nil {
		t.Fatal("update accepted conflicting user edits")
	}
	plan, err = host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, ReadResource: reader})
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read(t, host.ConfigFile) != "package config\n// user edit\n" {
		t.Fatal("normal publish lost user edits")
	}
	if _, err := os.Stat(filepath.Join(root, ".gorazana", "transaction.json")); !os.IsNotExist(err) {
		t.Fatal("completed transaction remains")
	}
}
func TestPublicationDoesNotAcquirePreexistingFiles(t *testing.T) {
	if !metadata.PublishConfig {
		t.Skip("this profile exposes no config publication")
	}
	host, _ := fixture(t, "modern")
	content := "package config\n// user-owned before install\n"
	write(t, host.ConfigFile, content)
	plan, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, ReadResource: func(string) ([]byte, error) { return []byte(content), nil }})
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(plan.LedgerPath())
	if err != nil {
		t.Fatal(err)
	}
	var ledger ownership.Ledger
	if err := json.Unmarshal(data, &ledger); err != nil {
		t.Fatal(err)
	}
	if len(ledger.Resources) != 0 {
		t.Fatal("preexisting files became package-owned")
	}
}
func TestPublicationRejectsStalePreviewsAndInvalidOverrides(t *testing.T) {
	if !metadata.PublishConfig {
		t.Skip("this profile exposes no config publication")
	}
	host, _ := fixture(t, "modern")
	plan, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, ReadResource: func(string) ([]byte, error) { return []byte("package config\n"), nil }})
	if err != nil {
		t.Fatal(err)
	}
	write(t, host.ConfigFile, "package config\n// new external edit\n")
	if err := plan.Apply(context.Background()); err == nil {
		t.Fatal("stale preview applied")
	}
	if _, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"provider"}, ReadResource: func(string) ([]byte, error) { return []byte("package providers\nthis is not Go"), nil }}); err == nil {
		t.Fatal("invalid provider passed preflight")
	}
}
func TestPublicationReadFailureAndCancellationHaveNoEffects(t *testing.T) {
	if !metadata.PublishConfig {
		t.Skip("this profile exposes no config publication")
	}
	host, _ := fixture(t, "modern")
	sentinel := errors.New("source unavailable")
	if _, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, ReadResource: func(string) ([]byte, error) { return nil, sentinel }}); !errors.Is(err, sentinel) {
		t.Fatalf("error %v", err)
	}
	plan, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"config"}, ReadResource: func(string) ([]byte, error) { return []byte("package config\n"), nil }})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := plan.Apply(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("error %v", err)
	}
	if _, err := os.Stat(host.ConfigFile); !os.IsNotExist(err) {
		t.Fatal("cancelled apply wrote resources")
	}
}
