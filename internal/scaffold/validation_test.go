package scaffold

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

// Every incompatible option combination is rejected before any file is read
// or written, so a generated package never claims a profile it cannot deliver.
func TestGenerateRejectsIncompatibleProfiles(t *testing.T) {
	source := fixture(t)
	output := filepath.Join(tempDir(t), "new")
	base := Options{Module: "example.com/acme/parcel", Package: "parcel", Output: output}
	with := func(change func(*Options)) Options { o := base; change(&o); return o }
	for _, tc := range []struct {
		name    string
		options Options
		want    string
	}{
		{"unknown family", with(func(o *Options) { o.Profile.Family = "plugin" }), "unsupported package family"},
		{"unknown delivery", with(func(o *Options) { o.Profile.Delivery = "vendored" }), "unsupported delivery"},
		{"library hybrid", with(func(o *Options) { o.Profile = Profile{Family: FamilyLibrary, Delivery: DeliveryHybrid} }), "embedded delivery"},
		{"library owned", with(func(o *Options) { o.Profile = Profile{Family: FamilyLibrary, Delivery: DeliveryApplicationOwned} }), "application-owned"},
		{"owned without ownership", with(func(o *Options) {
			o.Profile.Delivery = DeliveryApplicationOwned
			o.SourceOwnershipSelected = true
		}), "requires source ownership"},
		{"library ownership", with(func(o *Options) {
			o.Profile.Family = FamilyLibrary
			o.SourceOwnershipSelected, o.AllowSourceOwnership = true, true
		}), "source installer"},
		{"unknown component", with(func(o *Options) { o.ComponentsSelected, o.Components = true, []string{"grpc"} }), "unknown component"},
		{"library component", with(func(o *Options) {
			o.Profile.Family = FamilyLibrary
			o.ComponentsSelected, o.Components = true, []string{"http"}
		}), "cannot include Goravel components"},
		{"unknown native", with(func(o *Options) { o.Native = []string{"warp"} }), "unknown native"},
		{"library native", with(func(o *Options) { o.Profile.Family, o.Native = FamilyLibrary, []string{"log"} }), "mandatory Goravel contracts"},
		{"invalid publish", with(func(o *Options) { o.PublishSelected, o.PublishGroups = true, []string{"secrets"} }), "invalid publish group"},
		{"library publish", with(func(o *Options) {
			o.Profile.Family = FamilyLibrary
			o.PublishSelected, o.PublishGroups = true, []string{"config"}
		}), "cannot publish"},
		{"embedded publish", with(func(o *Options) {
			o.Profile.Delivery = DeliveryEmbedded
			o.PublishSelected, o.PublishGroups = true, []string{"config"}
		}), "use hybrid"},
		{"migrations without database", with(func(o *Options) {
			o.ComponentsSelected, o.Components, o.WithMigrations = true, []string{"http"}, true
		}), "requires the database component"},
		{"publish migrations without database", with(func(o *Options) {
			o.ComponentsSelected, o.Components = true, []string{"http"}
			o.PublishSelected, o.PublishGroups = true, []string{"migrations"}
		}), "publishing migrations requires"},
		{"in-place and output", with(func(o *Options) { o.InPlace = true }), "mutually exclusive"},
		{"no output", with(func(o *Options) { o.Output = "" }), "output is required"},
		{"invalid UTF-8 description", with(func(o *Options) { o.Description = string([]byte{0xff}) }), "valid UTF-8"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := Generate(source, tc.options); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
			if _, err := os.Lstat(output); !os.IsNotExist(err) {
				t.Fatal("rejected options wrote output")
			}
		})
	}
	if _, err := Generate(filepath.Join(source, "missing"), base); err == nil {
		t.Fatal("missing template source accepted")
	}
}

func TestDefaultsAreValidatedAfterSubstitution(t *testing.T) {
	source := fixture(t)
	rewriteManifest(t, source, func(m map[string]any) {
		m["defaults"] = map[string]any{"description": "line\nbreak", "author": "Acme"}
	})
	_, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: filepath.Join(tempDir(t), "new")})
	if err == nil || !strings.Contains(err.Error(), "description") {
		t.Fatalf("invalid manifest default: %v", err)
	}
	if _, err := ReadDefaults(source); err == nil {
		t.Fatal("ReadDefaults accepted a control character")
	}
	rewriteManifest(t, source, func(m map[string]any) { m["defaults"] = map[string]any{"description": "ok", "author": "bad\x00"} })
	if _, err := ReadDefaults(source); err == nil {
		t.Fatal("ReadDefaults accepted an invalid author")
	}
	if _, err := ReadDefaults(filepath.Join(source, "missing")); err == nil {
		t.Fatal("ReadDefaults accepted a missing source")
	}
	if err := os.Remove(filepath.Join(source, "template.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadDefaults(source); err == nil {
		t.Fatal("ReadDefaults accepted a missing manifest")
	}
}

func rewriteManifest(t *testing.T, source string, change func(map[string]any)) {
	t.Helper()
	var manifest map[string]any
	if err := json.Unmarshal([]byte(read(t, filepath.Join(source, "template.json"))), &manifest); err != nil {
		t.Fatal(err)
	}
	change(manifest)
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(source, "template.json"), string(data))
}

func TestManifestHeaderAndEntriesAreValidated(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(map[string]any)
		raw    string
		want   string
	}{
		{name: "two objects", raw: `{"version":1} {}`, want: "one JSON object"},
		{name: "version", change: func(m map[string]any) { m["version"] = 2 }, want: "unsupported template manifest version"},
		{name: "source module", change: func(m map[string]any) { m["source"].(map[string]any)["module"] = "nodomain" }, want: "template source"},
		{name: "source package", change: func(m map[string]any) { m["source"].(map[string]any)["package"] = "Bad" }, want: "template source"},
		{name: "provider", change: func(m map[string]any) { m["source"].(map[string]any)["provider"] = "OtherProvider" }, want: "provider must match"},
		{name: "no entries", change: func(m map[string]any) { m["entries"] = []any{} }, want: "no entries"},
		{name: "cleanup escape", change: func(m map[string]any) { m["cleanup"] = []any{"../x"} }, want: "manifest cleanup"},
		{name: "missing metadata", change: func(m map[string]any) {
			m["entries"] = []any{map[string]any{"source": "go.mod"}}
		}, want: "internal/metadata/metadata.go"},
		{name: "excluded target", change: func(m map[string]any) {
			m["entries"] = append(m["entries"].([]any), map[string]any{"source": "resources/greeting.stub", "target": "template.json"})
		}, want: "manifest target is excluded"},
		{name: "file under file", change: func(m map[string]any) {
			m["entries"] = append(m["entries"].([]any), map[string]any{"source": "resources/greeting.stub", "target": "go.mod/x"})
		}, want: "conflicting generated destination"},
		{name: "generated module", change: func(m map[string]any) {
			m["entries"] = append(m["entries"].([]any), map[string]any{"source": "resources/greeting.stub", "target": "tools/go.mod"})
		}, want: "generated module"},
		{name: "package declaration", change: func(m map[string]any) {
			m["entries"] = append(m["entries"].([]any), map[string]any{"source": "resources/greeting.stub", "target": "package.gorazana.json"})
		}, want: "package declaration"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := fixture(t)
			if tc.raw != "" {
				write(t, filepath.Join(source, "template.json"), tc.raw)
			} else {
				rewriteManifest(t, source, tc.change)
			}
			_, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: filepath.Join(tempDir(t), "new"), DryRun: true})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want %q", err, tc.want)
			}
		})
	}
	source := fixture(t)
	if err := os.Remove(filepath.Join(source, "template.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(source, "template.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: filepath.Join(tempDir(t), "new"), DryRun: true}); err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("directory manifest: %v", err)
	}
}

func TestOptionalEntriesMayBeAbsentButRequiredOnesMayNot(t *testing.T) {
	source := fixture(t)
	rewriteManifest(t, source, func(m map[string]any) {
		m["entries"] = append(m["entries"].([]any), map[string]any{"source": "docs/OPTIONAL.md", "optional": true})
	})
	if _, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: filepath.Join(tempDir(t), "new"), DryRun: true}); err != nil {
		t.Fatalf("optional entry: %v", err)
	}
	rewriteManifest(t, source, func(m map[string]any) {
		m["entries"] = append(m["entries"].([]any), map[string]any{"source": "docs/REQUIRED.md"})
	})
	if _, err := Generate(source, Options{Module: "example.com/acme/parcel", Package: "parcel", Output: filepath.Join(tempDir(t), "new"), DryRun: true}); err == nil {
		t.Fatal("missing required entry accepted")
	}
}

func TestMetadataRewritingRequiresOneMigrationFlag(t *testing.T) {
	for _, source := range []string{
		"package metadata\nconst Name = \"x\"\n",
		"package metadata\nconst (WithMigrations = false; Other = 1)\nvar WithMigrations = true\n",
		"package metadata\nvar WithMigrations, Other bool\n",
		"package metadata\nfunc (",
	} {
		if _, err := setMigrations([]byte(source), true); err == nil {
			t.Errorf("accepted %q", source)
		}
	}
	out, err := setMigrations([]byte("package metadata\nconst WithMigrations = false\n"), true)
	if err != nil || !strings.Contains(string(out), "WithMigrations = true") {
		t.Fatalf("rewrite: %s %v", out, err)
	}
}

func TestDestinationAndSourcePathRules(t *testing.T) {
	parent := tempDir(t)
	write(t, filepath.Join(parent, "file"), "x")
	if err := validateDestination(filepath.Join(parent, "file", "child")); err == nil {
		t.Fatal("output below a file accepted")
	}
	if err := validateDestination(filepath.Join(parent, "missing", "child")); err == nil || !strings.Contains(err.Error(), "must already exist") && !strings.Contains(err.Error(), "no such file") {
		t.Fatalf("missing parent: %v", err)
	}
	if err := validateDestination(filepath.Join(parent, "file")); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("existing output: %v", err)
	}
	if err := noSymlinks(filepath.Join(parent, "missing")); err == nil {
		t.Fatal("missing path accepted")
	}
	for _, name := range []string{".", "../a", "a\\b", "a:b", "a\x00", "dir./x", "trailing ", "CON", "x/com3.txt"} {
		if portablePath(name) == nil {
			t.Errorf("portable path accepted %q", name)
		}
	}
	if !within("/a/b", "/a/b") || !within("/a/b", "/a/b/c") || within("/a/b", "/a/bc") || within("/a/b", "/a") {
		t.Fatal("within")
	}
}

func TestModuleValidationRejectsHostileOrNonPortablePaths(t *testing.T) {
	for _, module := range []string{
		string([]byte{0xff, '.', 'c'}), "example.com/a b", "example.com/ä", "-x.com/a", "example.com/a~1", "example.com/a/v0", "example.com/a/v02", "example.com//a", "example.com/.hidden", "example.com/trailing.", "ex_ample.com/a",
	} {
		if validateModule(module) == nil {
			t.Errorf("accepted %q", module)
		}
	}
	for _, module := range []string{"example.com/a~b", "example.com/a/v2", "example.com/a/v10", "example.com/team/v2x", "example.com/A_b.c~d"} {
		if err := validateModule(module); err != nil {
			t.Errorf("rejected %q: %v", module, err)
		}
	}
}

func TestGeneratedEvidenceIsExcludedButTheCoverageToolkitIsNot(t *testing.T) {
	for name, want := range map[string]bool{
		"coverage":                          true,
		"coverage/index.html":               true,
		"coverage/coverage.out":             true,
		"scripts/coverage/run.sh":           false,
		"scripts/coverage/report.py":        false,
		"docs/TESTING_AND_COVERAGE.md":      false,
		"scripts/coverage/__pycache__/x.py": true,
		"template.json":                     true,
		"docs/RESEARCH.md":                  true,
		"docs/IMPLEMENTATION_STATUS.md":     true,
		".gorazana/transaction.json":        true,
		"workbench/database/app.sqlite3":    true,
		"workbench/.env.example":            false,
		"workbench/storage/framework/views": true,
		"internal/scaffold/scaffold.go":     true,
		"internal/installation/sync.go":     false,
	} {
		if got := excluded(name); got != want {
			t.Errorf("excluded(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestIdentityRenamingHandlesCamelCaseAndUnrelatedWords(t *testing.T) {
	for input, want := range map[string]string{
		"skeletonRecords":         "parcelRecords",
		"skeletons":               "skeletons",
		"SKELETON_ENABLED":        "PARCEL_ENABLED",
		"SkeletonServiceProvider": "ParcelServiceProvider",
		"skeleton_records":        "parcel_records",
	} {
		if got := renameIdentity(input, "skeleton", "parcel"); got != want {
			t.Errorf("renameIdentity(%q) = %q, want %q", input, got, want)
		}
	}
	if fixLocalRequirement("require example.com/a/v1 v0.0.0\n", "example.com/a/v1") != "require example.com/a/v1 v0.0.0\n" {
		t.Fatal("v1 suffix must not be rewritten")
	}
	if got := fixLocalRequirement("require example.com/a/v3 v0.0.0\n", "example.com/a/v3"); got != "require example.com/a/v3 v3.0.0\n" {
		t.Fatalf("v3 requirement: %q", got)
	}
}

// FuzzModuleAndPackageValidation checks invariants of the identity validators
// that guard every generated path and Go identifier.
func FuzzModuleAndPackageValidation(f *testing.F) {
	for _, seed := range []string{"example.com/acme/parcel", "github.com/a/b/v2", "../x", "example.com/NUL", "a", "x.y/z~1", "\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		if validateModule(value) == nil {
			if !utf8.ValidString(value) || strings.Contains(value, "..") && strings.Contains(value, "/../") || strings.ContainsAny(value, " \\:\x00") {
				t.Fatalf("unsafe module accepted: %q", value)
			}
			if RepositoryName(value) == "" {
				t.Fatalf("accepted module without a repository name: %q", value)
			}
		}
		if validatePackage(value) == nil && !packageName.MatchString(value) {
			t.Fatalf("invalid package accepted: %q", value)
		}
		if portablePath(value) == nil && (strings.HasPrefix(value, "/") || strings.Contains(value, "\\") || strings.Contains("/"+value+"/", "/../")) {
			t.Fatalf("non-portable path accepted: %q", value)
		}
	})
}
