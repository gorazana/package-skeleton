package generation_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/scaffold"
)

func TestNoExampleRejectsBusinessSelections(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(*scaffold.Options)
		want   string
	}{
		{"components", func(o *scaffold.Options) { o.ComponentsSelected = true; o.Components = []string{"http"} }, "no-example"},
		{"migrations", func(o *scaffold.Options) { o.WithMigrations = true }, "no-example"},
		{"publish stubs", func(o *scaffold.Options) { o.PublishSelected = true; o.PublishGroups = []string{"stubs"} }, "no-example"},
		{"publish migrations", func(o *scaffold.Options) { o.PublishSelected = true; o.PublishGroups = []string{"migrations"} }, "no-example"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := scaffold.Options{Module: "example.com/acme/foundation", Package: "parcel", Output: filepath.Join(t.TempDir(), "package"), NoExample: true}
			tc.change(&o)
			if _, err := scaffold.Generate(templateRoot(t), o); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("invalid no-example selection accepted: %v", err)
			}
			if _, err := os.Stat(o.Output); !os.IsNotExist(err) {
				t.Fatal("invalid selection wrote output")
			}
		})
	}
}

func TestNoExampleSupportsDeliveryModesAndPlainLibrary(t *testing.T) {
	for _, profile := range []scaffold.Profile{
		{Family: scaffold.FamilyFramework, Delivery: scaffold.DeliveryHybrid},
		{Family: scaffold.FamilyAPI, Delivery: scaffold.DeliveryEmbedded},
		{Family: scaffold.FamilyAdapter, Delivery: scaffold.DeliveryApplicationOwned},
		{Family: scaffold.FamilyLibrary, Delivery: scaffold.DeliveryEmbedded},
	} {
		t.Run(profile.String(), func(t *testing.T) {
			result, err := scaffold.Generate(templateRoot(t), scaffold.Options{
				Module: "example.com/acme/foundation", Package: "parcel", Output: filepath.Join(t.TempDir(), "package"),
				NoExample: true, ComponentsSelected: true, Components: []string{}, Profile: profile, DryRun: true,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.WithExample || len(result.Components) != 0 || result.WithMigrations {
				t.Fatalf("unexpected foundation: %+v", result)
			}
			if profile.Delivery == scaffold.DeliveryEmbedded && len(result.PublishGroups) != 0 {
				t.Fatalf("embedded foundation publishes resources: %v", result.PublishGroups)
			}
			if profile.Delivery == scaffold.DeliveryApplicationOwned && !result.AllowSourceOwnership {
				t.Fatal("application-owned foundation lost source ownership")
			}
		})
	}
}

func TestNoExampleWorkbenchPublicationSelections(t *testing.T) {
	if testing.Short() {
		t.Skip("boots real native workbenches for publication selections")
	}
	for _, tc := range []struct {
		name     string
		delivery scaffold.DeliveryMode
		groups   []string
	}{
		{"embedded", scaffold.DeliveryEmbedded, nil},
		{"no-publication", scaffold.DeliveryHybrid, []string{}},
		{"provider-only", scaffold.DeliveryHybrid, []string{"provider"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "package")
			options := scaffold.Options{Module: "example.com/acme/foundation-" + tc.name, Package: "parcel", Output: output, NoExample: true, Profile: scaffold.Profile{Family: scaffold.FamilyFramework, Delivery: tc.delivery}}
			if tc.groups != nil {
				options.PublishSelected = true
				options.PublishGroups = tc.groups
			}
			if _, err := scaffold.Generate(templateRoot(t), options); err != nil {
				t.Fatal(err)
			}
			goCommand(t, filepath.Join(output, "workbench"), "test", "-count=1", "-run=^TestFoundationWorkbench$", ".")
		})
	}
}

func TestGeneratedProfileDependenciesStayTidy(t *testing.T) {
	if testing.Short() {
		t.Skip("asks Go to verify each generated dependency projection")
	}
	for _, tc := range []struct {
		name      string
		family    scaffold.PackageFamily
		noExample bool
	}{
		{"full", scaffold.FamilyFramework, false},
		{"api", scaffold.FamilyAPI, false},
		{"adapter", scaffold.FamilyAdapter, false},
		{"tool", scaffold.FamilyTool, false},
		{"foundation", scaffold.FamilyFramework, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "package")
			if _, err := scaffold.Generate(templateRoot(t), scaffold.Options{Module: "example.com/acme/tidy-" + tc.name, Package: "parcel", Output: output, NoExample: tc.noExample, Profile: scaffold.Profile{Family: tc.family}}); err != nil {
				t.Fatal(err)
			}
			beforeMod, beforeSum := read(t, output, "go.mod"), read(t, output, "go.sum")
			goCommand(t, output, "mod", "tidy")
			if got := read(t, output, "go.mod"); got != beforeMod {
				t.Errorf("generated %s go.mod was not tidy:\nbefore:\n%s\nafter:\n%s", tc.name, beforeMod, got)
			}
			if got := read(t, output, "go.sum"); got != beforeSum {
				t.Errorf("generated %s go.sum was not tidy", tc.name)
			}
		})
	}
}

func TestNoExampleInPlaceRemovesDomainAndAuthoringFiles(t *testing.T) {
	if testing.Short() {
		t.Skip("copies and configures a real template checkout")
	}
	source := filepath.Join(t.TempDir(), "template")
	copyTemplate(t, templateRoot(t), source)
	result, err := scaffold.Generate(source, scaffold.Options{Module: "example.com/acme/foundation", Package: "parcel", NoExample: true, InPlace: true})
	if err != nil {
		t.Fatal(err)
	}
	if result.WithExample || !result.InPlace {
		t.Fatalf("unexpected result: %+v", result)
	}
	for _, name := range []string{"foundation_test.go", "parcel_service_provider.go", "config/options.go"} {
		read(t, source, name)
	}
	for _, name := range []string{"template.json", "internal/scaffold", "contracts", "core/services", "facades", "resources/stubs", "database", "tests/unit/service_test.go", "workbench/app"} {
		if _, err := os.Lstat(filepath.Join(source, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("in-place foundation retained %s (%v)", name, err)
		}
	}
	goCommand(t, source, "test", "-count=1", "-run=^TestFoundation", ".")
}

func TestGeneratedNoExampleNativeFoundation(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles clean foundation and boots native consumers")
	}
	output := filepath.Join(t.TempDir(), "foundation")
	var result scaffold.Result
	if err := json.Unmarshal([]byte(goCommand(t, templateRoot(t), "run", "./cmd/configure", "--yes", "--module", "example.com/acme/foundation", "--package", "parcel", "--no-example", "--native", "cache,log", "--output", output)), &result); err != nil {
		t.Fatal(err)
	}
	if result.WithExample || len(result.Components) != 0 || strings.Join(result.PublishGroups, ",") != "config,provider" {
		t.Fatalf("incorrect foundation selection: %+v", result)
	}
	for _, name := range []string{"package.go", "parcel_service_provider.go", "foundation_test.go", "config/options.go", "config/parcel.go.stub", "resources/publish/provider.go.stub", "setup/setup.go", "internal/testsupport/application.go", "internal/installation/installation.go", "internal/ownership/ledger.go", "tests/unit/distribution_test.go", "workbench/routes/web.go", "workbench/workbench_test.go", "scripts/coverage/report.py", ".github/workflows/ci.yml"} {
		read(t, output, name)
	}
	for _, name := range []string{"contracts", "facades", "core/services", "core/providers", "core/http", "core/models", "database", "routes", "resources/stubs", "resources/embed.go", "internal/container", "internal/resources", "internal/testapp", "tests/feature", "tests/unit/service_test.go", "workbench/app", "core/console/commands/parcel_greet.go"} {
		if _, err := os.Lstat(filepath.Join(output, filepath.FromSlash(name))); !os.IsNotExist(err) {
			t.Errorf("foundation retained example %s (%v)", name, err)
		}
	}
	for _, dependency := range []string{"goravel.cache", "goravel.config", "goravel.log"} {
		if !strings.Contains(read(t, output, "parcel_service_provider.go"), strconv.Quote(dependency)) {
			t.Errorf("native dependency %s absent from provider", dependency)
		}
	}
	metadata, err := parser.ParseFile(token.NewFileSet(), "metadata.go", read(t, output, "internal/metadata/metadata.go"), 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(metadata, func(n ast.Node) bool {
		value, ok := n.(*ast.ValueSpec)
		if !ok {
			return true
		}
		for i, name := range value.Names {
			switch name.Name {
			case "WithExample", "WithHTTP", "WithDatabase", "WithCommands", "PublishStubs", "PublishMigrations":
				if flag, ok := value.Values[i].(*ast.Ident); !ok || flag.Name != "false" {
					t.Errorf("%s must be false", name.Name)
				}
			case "Stubs", "Migrations":
				if list, ok := value.Values[i].(*ast.CompositeLit); !ok || len(list.Elts) != 0 {
					t.Errorf("%s must be empty", name.Name)
				}
			}
		}
		return true
	})
	for _, name := range []string{"package.go", "config/options.go", "config/parcel.go.stub", "parcel_service_provider.go", "resources/publish/provider.go.stub", "workbench/routes/web.go", "workbench/config/parcel.go", "workbench/.env.example"} {
		if strings.Contains(strings.ToLower(read(t, output, name)), "greet") {
			t.Errorf("foundation retained greeting API/config in %s", name)
		}
	}
	goCommand(t, output, "test", "-count=1", "./...")
	goCommand(t, filepath.Join(output, "workbench"), "test", "-run=^$", "./...")
	goCommand(t, filepath.Join(output, "workbench"), "test", "-count=1", "-run=^TestFoundationWorkbench$", ".")
	goCommand(t, output, "test", "-tags=integration", "-count=1", "./tests/e2e")
}
