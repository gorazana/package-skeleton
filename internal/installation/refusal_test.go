package installation_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/goravel/framework/packages"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
	"github.com/gorazana/package-skeleton/internal/ownership"
)

func expectError(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("got %v, want an error containing %q", err, want)
	}
}

func TestNewRequiresApplicationPathsAndDefaultsStubDirectory(t *testing.T) {
	if _, err := installation.New(nil, ""); err == nil {
		t.Fatal("nil paths accepted")
	}
	root := nativeRoot(t)
	host, err := installation.New(packages.Paths(hostModule), "")
	if err != nil || host.StubDirectory != filepath.Join(root, "stubs", metadata.Name) || host.Root() != root {
		t.Fatalf("default stubs: %+v %v", host, err)
	}
	absolute := filepath.Join(t.TempDir(), "stubs")
	if host, _ := installation.New(packages.Paths(hostModule), absolute); host.StubDirectory != absolute {
		t.Fatalf("absolute stub directory changed: %s", host.StubDirectory)
	}
}

func TestValidateMigrationsRequiresModernBootstrap(t *testing.T) {
	host, _ := fixture(t, "modern")
	if err := host.ValidateMigrations(); err != nil {
		t.Fatalf("modern: %v", err)
	}
	legacy, _ := fixture(t, "legacy")
	expectError(t, legacy.ValidateMigrations(), "modern Goravel")
}

func TestAdoptionRefusesHostsThatAreNotTheApplication(t *testing.T) {
	host, root, source := ownedFixture(t)
	if err := os.Remove(filepath.Join(root, "go.mod")); err != nil {
		t.Fatal(err)
	}
	_, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	expectError(t, err, "requires a consuming application go.mod")
	write(t, filepath.Join(root, "go.mod"), "module example.com/other\n")
	_, err = host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	expectError(t, err, "does not match the native Goravel application")
	write(t, filepath.Join(root, "go.mod"), "this is not a go.mod")
	if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source}); err == nil {
		t.Fatal("malformed host go.mod accepted")
	}
	write(t, filepath.Join(root, "go.mod"), "module "+hostModule+"\n\ngo 1.25.0\n")
	_, err = host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	expectError(t, err, "package:install")
}

func TestAdoptionRefusesUnverifiableSources(t *testing.T) {
	host, root, source := ownedFixture(t)
	for name, prepare := range map[string]func() string{
		"missing":    func() string { return filepath.Join(source, "missing") },
		"file":       func() string { return filepath.Join(source, "LICENSE") },
		"no go.mod":  func() string { dir := t.TempDir(); write(t, filepath.Join(dir, "x.go"), "package x"); return dir },
		"bad go.mod": func() string { dir := t.TempDir(); write(t, filepath.Join(dir, "go.mod"), "garbage"); return dir },
		"identity": func() string {
			dir := t.TempDir()
			write(t, filepath.Join(dir, "go.mod"), "module example.com/impostor\n")
			return dir
		},
	} {
		if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: prepare()}); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(source, link); err == nil {
		_, err := host.PrepareAdoption(installation.AdoptionOptions{Source: link})
		expectError(t, err, "real directory")
	}
	if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Roots: []string{"package.go"}}); err == nil || !strings.Contains(err.Error(), "must include go.mod") {
		t.Fatalf("roots without go.mod: %v", err)
	}
	if _, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Roots: []string{"../escape"}}); err == nil {
		t.Fatal("escaping root accepted")
	}
	if err := os.MkdirAll(filepath.Join(root, "modules", metadata.Name), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	expectError(t, err, "must be a new directory")
}

func TestAdoptionExportLimitsAndExclusions(t *testing.T) {
	host, _, source := ownedFixture(t)
	for name, text := range map[string]string{
		"tools/go.mod":           "module example.com/tools\n", // nested development module
		"tools/main.go":          "package main",
		"core/key.pem":           "secret",
		"core/notes.md~":         "backup",
		"core/old.go.bak":        "backup",
		"coverage/coverage.out":  "evidence",
		"internal/scaffold/x.go": "authoring tool",
	} {
		write(t, filepath.Join(source, name), text)
	}
	plan, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Roots: []string{"go.mod", "go.mod", "core", "tools", "coverage", "internal", "absent"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range plan.Files {
		for _, forbidden := range []string{"tools/", ".pem", "~", ".bak", "coverage", "scaffold", ".env"} {
			if strings.Contains(file, forbidden) {
				t.Errorf("exported %s", file)
			}
		}
	}
	if err := syscall.Mkfifo(filepath.Join(source, "core", "pipe"), 0o644); err == nil {
		_, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source})
		expectError(t, err, "regular files")
		os.Remove(filepath.Join(source, "core", "pipe"))
	}
	// Sparse files prove the size limits without allocating them.
	large := filepath.Join(source, "core", "large.go")
	file, err := os.Create(large)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Truncate(16<<20 + 1); err != nil {
		t.Fatal(err)
	}
	file.Close()
	_, err = host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	expectError(t, err, "16 MiB")
	os.Remove(large)
	for i := range 5 {
		file, err := os.Create(filepath.Join(source, "core", "chunk"+string(rune('a'+i))+".go"))
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Truncate(15 << 20); err != nil {
			t.Fatal(err)
		}
		file.Close()
	}
	_, err = host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	expectError(t, err, "64 MiB")
}

func TestAdoptionRecordIsValidatedBeforeTrustingExistingOwnership(t *testing.T) {
	host, root, source := ownedFixture(t)
	plan, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(root, ".gorazana", "packages", metadata.Name+".source.json")
	original := read(t, record)
	owned := filepath.Join(root, "modules", metadata.Name, "go.mod")
	ownedModule := read(t, owned)
	hostMod := read(t, filepath.Join(root, "go.mod"))
	for _, tc := range []struct {
		name  string
		setup func()
		want  string
	}{
		{"corrupt record", func() { write(t, record, "{") }, "read source ownership record"},
		{"trailing data", func() { write(t, record, original+"{}") }, "trailing data"},
		{"other target", func() { write(t, record, strings.Replace(original, "modules/"+metadata.Name, "modules/other", 1)) }, "automatic relocation is refused"},
		{"identity changed", func() { write(t, owned, "module example.com/fork\n") }, "identity changed"},
		{"replacement removed", func() { write(t, filepath.Join(root, "go.mod"), "module "+hostModule+"\n\ngo 1.25.0\n") }, "no longer selects it"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(t, record, original)
			write(t, owned, ownedModule)
			write(t, filepath.Join(root, "go.mod"), hostMod)
			tc.setup()
			_, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source})
			expectError(t, err, tc.want)
		})
	}
}

func TestAdoptionReplacesADevelopmentReplacement(t *testing.T) {
	host, root, source := ownedFixture(t)
	write(t, filepath.Join(root, "go.mod"), read(t, filepath.Join(root, "go.mod"))+"\nreplace "+metadata.Module+" => ../checkout\n")
	plan, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source})
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	mod := read(t, filepath.Join(root, "go.mod"))
	if strings.Contains(mod, "../checkout") || !strings.Contains(mod, "./modules/"+metadata.Name) {
		t.Fatalf("replacement: %s", mod)
	}
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if err := plan.Apply(cancelled); err == nil {
		t.Fatal("cancelled adoption applied")
	}
}

func publishable(t *testing.T) string {
	t.Helper()
	for _, group := range []string{"config", "stubs", "provider"} {
		if metadata.CanPublish(group) {
			return group
		}
	}
	t.Skip("this profile publishes no resources")
	return ""
}

func TestPublicationValidatesSelectionAndLedger(t *testing.T) {
	group := publishable(t)
	host, root := fixture(t, "modern")
	reader := func(name string) ([]byte, error) {
		if strings.HasSuffix(name, ".go.stub") {
			return []byte("package x\n"), nil
		}
		return []byte("text\n"), nil
	}
	_, err := host.PreparePublication(installation.PublicationOptions{ReadResource: reader})
	expectError(t, err, "at least one publication group")
	_, err = host.PreparePublication(installation.PublicationOptions{Tags: []string{"secrets"}, ReadResource: reader})
	expectError(t, err, "not enabled")
	_, err = installation.Host{}.PreparePublication(installation.PublicationOptions{Tags: []string{group}})
	expectError(t, err, "source root")
	// Repeated tags are planned once.
	plan, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{group, group}, ReadResource: reader})
	if err != nil || len(plan.Decisions) != 1 {
		t.Fatalf("duplicate tag: %+v %v", plan.Decisions, err)
	}
	ledger := filepath.Join(root, ".gorazana", "packages", metadata.Name+".json")
	for name, content := range map[string]string{
		"syntax":   "{",
		"trailing": `{"schema":1,"module":"` + metadata.Module + `","resources":[]} {}`,
		"invalid":  `{"schema":7,"module":"` + metadata.Module + `","resources":[]}`,
		"foreign":  `{"schema":1,"module":"example.com/other","resources":[]}`,
	} {
		write(t, ledger, content)
		if _, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{group}, ReadResource: reader}); err == nil {
			t.Errorf("%s ledger accepted", name)
		}
	}
	if err := os.Remove(ledger); err != nil {
		t.Fatal(err)
	}
	// Records from source adoption are application-owned and never reclaimed.
	target := plan.Decisions[0].Resource.Target
	owned := ownership.Ledger{Schema: 1, Module: metadata.Module, Resources: []ownership.Resource{{Group: group, Source: plan.Decisions[0].Resource.Source, Target: target, Mode: ownership.ApplicationOwned, Hash: ownership.Digest([]byte("mine"))}}}
	data, _ := json.Marshal(owned)
	write(t, ledger, string(data))
	write(t, filepath.Join(root, filepath.FromSlash(target)), "mine")
	if _, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{group}, Force: true, ReadResource: reader}); err == nil {
		t.Fatal("application-owned resource reclaimed")
	}
}

func TestPublicationForceAndUpdateSemantics(t *testing.T) {
	if !metadata.PublishConfig {
		t.Skip("this profile exposes no config publication")
	}
	host, _ := fixture(t, "modern")
	version := "package config\n// v1\n"
	reader := func(string) ([]byte, error) { return []byte(version), nil }
	apply := func(options installation.PublicationOptions) installation.PublicationPlan {
		t.Helper()
		options.Tags, options.ReadResource = []string{"config"}, reader
		plan, err := host.PreparePublication(options)
		if err != nil {
			t.Fatal(err)
		}
		if err := plan.Apply(context.Background()); err != nil {
			t.Fatal(err)
		}
		return plan
	}
	apply(installation.PublicationOptions{})
	version = "package config\n// v2\n"
	if plan := apply(installation.PublicationOptions{}); plan.Decisions[0].Action != ownership.Preserve || !strings.Contains(plan.Decisions[0].Reason, "--update") {
		t.Fatalf("unmodified resource updated without --update: %+v", plan.Decisions)
	}
	if read(t, host.ConfigFile) != "package config\n// v1\n" {
		t.Fatal("resource changed without --update")
	}
	write(t, host.ConfigFile, "package config\n// mine\n")
	if plan := apply(installation.PublicationOptions{Force: true}); plan.Decisions[0].Action != ownership.Update || !strings.Contains(plan.Decisions[0].Reason, "force") {
		t.Fatalf("force: %+v", plan.Decisions)
	}
	if read(t, host.ConfigFile) != version {
		t.Fatal("explicit force did not replace the file")
	}
}
