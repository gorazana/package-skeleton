package installation_test

import (
	"context"
	"github.com/goravel/framework/packages"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gorazana/package-skeleton/internal/installation"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

const fixtureMigrationType = "CreateAccounts"
const fixtureMigrationFile = "create_accounts.go"

func resourceCollection(t *testing.T) {
	t.Helper()
	beforeStubs, beforeMigrations := metadata.Stubs, metadata.Migrations
	metadata.Stubs = []string{"message.stub", "nested/options.stub"}
	metadata.Migrations = []metadata.Migration{
		{Type: fixtureMigrationType, File: fixtureMigrationFile},
		{Type: "AddAccountStatus", File: "add_account_status.go"},
	}
	t.Cleanup(func() { metadata.Stubs, metadata.Migrations = beforeStubs, beforeMigrations })
}

func TestMultipleResourcesUseAuthorDeclarations(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	groups := host.Groups()
	want := map[string]string{
		"resources/stubs/message.stub":        filepath.Join(root, "stubs/skeleton/message.stub"),
		"resources/stubs/nested/options.stub": filepath.Join(root, "stubs/skeleton/nested/options.stub"),
	}
	if !reflect.DeepEqual(groups["stubs"], want) {
		t.Fatalf("stub group = %#v", groups["stubs"])
	}
	if len(groups["migrations"]) != 2 {
		t.Fatalf("migration group = %#v", groups["migrations"])
	}
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "bootstrap/migrations.go")
	for _, name := range []string{"CreateAccounts", "AddAccountStatus"} {
		assertCount(t, file, metadata.Module+"/database/migrations", name, 1)
	}
	original := read(t, file)
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	if read(t, file) != original {
		t.Fatal("repeated install changed migration collection")
	}
	// One published migration replaces only its bundled counterpart.
	published := filepath.Join(root, "database/migrations/add_account_status.go")
	write(t, published, "package migrations\ntype AddAccountStatus struct{}\n")
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, metadata.Module+"/database/migrations", "CreateAccounts", 1)
	assertCount(t, file, metadata.Module+"/database/migrations", "AddAccountStatus", 0)
	assertCount(t, file, hostModule+"/database/migrations", "AddAccountStatus", 1)
	if err := host.Sync(false); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, metadata.Module+"/database/migrations", "CreateAccounts", 0)
	assertCount(t, file, hostModule+"/database/migrations", "AddAccountStatus", 1)
	for range 2 {
		if err := host.Uninstall(); err != nil {
			t.Fatal(err)
		}
	}
	assertCount(t, file, hostModule+"/database/migrations", "AddAccountStatus", 0)
	if _, err := os.Stat(published); err != nil {
		t.Fatal("uninstall removed migration", err)
	}
}

func TestCollectionPublicationValidatesEveryMigrationBeforeWriting(t *testing.T) {
	if !metadata.PublishMigrations {
		t.Skip("profile does not publish migrations")
	}
	resourceCollection(t)
	host, root := fixture(t, "modern")
	before := read(t, filepath.Join(root, "bootstrap/providers.go"))
	reader := func(name string) ([]byte, error) {
		if strings.HasSuffix(name, "create_accounts.go") {
			return []byte("package migrations\ntype CreateAccounts struct{}\n"), nil
		}
		return []byte("package migrations\ntype Wrong struct{}\n"), nil
	}
	if _, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"migrations"}, ReadResource: reader}); err == nil {
		t.Fatal("invalid second migration accepted")
	}
	if _, err := os.Stat(filepath.Join(root, "database/migrations/create_accounts.go")); !os.IsNotExist(err) {
		t.Fatal("preflight wrote first migration")
	}
	if read(t, filepath.Join(root, "bootstrap/providers.go")) != before {
		t.Fatal("invalid collection changed providers")
	}
	reader = func(name string) ([]byte, error) {
		typ := "CreateAccounts"
		if strings.HasSuffix(name, "add_account_status.go") {
			typ = "AddAccountStatus"
		}
		return []byte("package migrations\ntype " + typ + " struct{}\n"), nil
	}
	plan, err := host.PreparePublication(installation.PublicationOptions{Tags: []string{"migrations"}, ReadResource: reader})
	if err != nil {
		t.Fatal(err)
	}
	// Every collection member read during preflight must guard the transaction.
	write(t, filepath.Join(root, "database/migrations/add_account_status.go"), "package migrations\ntype AddAccountStatus struct{}\n// externally created\n")
	if err := plan.Apply(context.Background()); err == nil {
		t.Fatal("stale collection preview accepted")
	}
	if _, err := os.Stat(filepath.Join(root, "database/migrations/create_accounts.go")); !os.IsNotExist(err) {
		t.Fatal("failed transaction wrote first migration")
	}
}

func TestMigrationCollectionsRemoveDuplicatesAndKeepOtherHostRegistrations(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	write(t, filepath.Join(root, "bootstrap/app.go"), strings.Replace(modernApp, ".Start()", ".WithMigrations(Migrations).Start()", 1))
	file := filepath.Join(root, "bootstrap/migrations.go")
	write(t, file, `package bootstrap
import (
 "github.com/goravel/framework/contracts/database/schema"
 bundled "`+metadata.Module+`/database/migrations"
 local "example.com/host/database/migrations"
)
func Migrations() []schema.Migration {return []schema.Migration{
 &bundled.CreateAccounts{}, &bundled.CreateAccounts{}, &bundled.AddAccountStatus{},
 &local.AddAccountStatus{}, &local.OtherApplicationChange{},
}}
`)
	write(t, filepath.Join(root, "database/migrations/add_account_status.go"), "package migrations\ntype AddAccountStatus struct{}\n")
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, metadata.Module+"/database/migrations", "CreateAccounts", 1)
	assertCount(t, file, metadata.Module+"/database/migrations", "AddAccountStatus", 0)
	assertCount(t, file, hostModule+"/database/migrations", "AddAccountStatus", 1)
	assertCount(t, file, hostModule+"/database/migrations", "OtherApplicationChange", 1)
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, metadata.Module+"/database/migrations", "CreateAccounts", 0)
	assertCount(t, file, hostModule+"/database/migrations", "OtherApplicationChange", 1)
}

func TestEmptyResourceCollectionsHaveNoImplicitExample(t *testing.T) {
	resourceCollection(t)
	metadata.Stubs, metadata.Migrations = []string{}, []metadata.Migration{}
	for _, shape := range []string{"modern", "legacy"} {
		t.Run(shape, func(t *testing.T) {
			host, root := fixture(t, shape)
			if len(host.Groups()["stubs"]) != 0 || len(host.Groups()["migrations"]) != 0 {
				t.Fatal("empty resources inherited sample")
			}
			if err := host.Sync(true); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(root, "bootstrap/migrations.go")); !os.IsNotExist(err) {
				t.Fatal("empty collection created migration helper")
			}
			if err := host.Uninstall(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestResourceDeclarationsRejectUnsafeOrAmbiguousEntries(t *testing.T) {
	resourceCollection(t)
	for _, tc := range []struct {
		name       string
		stubs      []string
		migrations []metadata.Migration
	}{
		{name: "stub traversal", stubs: []string{"../secret"}},
		{name: "duplicate stub", stubs: []string{"one.stub", "ONE.stub"}},
		{name: "duplicate type", migrations: []metadata.Migration{{Type: "CreateAccounts", File: "first.go"}, {Type: "CreateAccounts", File: "second.go"}}},
		{name: "duplicate file", migrations: []metadata.Migration{{Type: "First", File: "one.go"}, {Type: "Second", File: "one.go"}}},
		{name: "migration traversal", migrations: []metadata.Migration{{Type: "First", File: "../one.go"}}},
		{name: "unexported migration", migrations: []metadata.Migration{{Type: "first", File: "one.go"}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			metadata.Stubs, metadata.Migrations = tc.stubs, tc.migrations
			root := nativeRoot(t)
			if _, err := installation.New(packages.Paths(hostModule), "stubs/package"); err == nil {
				t.Fatal("invalid resources accepted")
			}
			if _, err := os.Stat(filepath.Join(root, "bootstrap")); !os.IsNotExist(err) {
				t.Fatal("invalid declaration wrote sources")
			}
		})
	}
}

func TestCollectionPublicationAppliesAndPreservesAllMembers(t *testing.T) {
	if !metadata.PublishMigrations || !metadata.PublishStubs {
		t.Skip("profile does not publish these resources")
	}
	resourceCollection(t)
	host, root := fixture(t, "modern")
	reader := func(name string) ([]byte, error) {
		if strings.HasSuffix(name, ".stub") {
			return []byte("resource-marker:" + name), nil
		}
		typ := "CreateAccounts"
		if strings.HasSuffix(name, "add_account_status.go") {
			typ = "AddAccountStatus"
		}
		return []byte("package migrations\ntype " + typ + " struct{}\n"), nil
	}
	options := installation.PublicationOptions{Tags: []string{"migrations", "stubs"}, ReadResource: reader}
	plan, err := host.PreparePublication(options)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"message.stub", "nested/options.stub"} {
		path := filepath.Join(host.StubDirectory, filepath.FromSlash(name))
		if read(t, path) != "resource-marker:resources/stubs/"+name {
			t.Fatalf("resource not published: %s", name)
		}
		write(t, path, "host-owned-marker")
	}
	file := filepath.Join(root, "bootstrap/migrations.go")
	assertCount(t, file, hostModule+"/database/migrations", "CreateAccounts", 1)
	assertCount(t, file, hostModule+"/database/migrations", "AddAccountStatus", 1)
	before := read(t, file)
	plan, err = host.PreparePublication(options)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	if read(t, file) != before {
		t.Fatal("repeated publication changed migration registration")
	}
	for _, name := range []string{"message.stub", "nested/options.stub"} {
		if read(t, filepath.Join(host.StubDirectory, filepath.FromSlash(name))) != "host-owned-marker" {
			t.Fatalf("customized resource lost: %s", name)
		}
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	for _, migration := range host.Migrations {
		if _, err := os.Stat(migration.File); err != nil {
			t.Fatal("uninstall removed published migration", err)
		}
	}
}

func TestSourceAdoptionPreservesMigrationCollectionAndPublishedSelection(t *testing.T) {
	resourceCollection(t)
	host, root, source := ownedFixture(t)
	for _, declaration := range metadata.Migrations {
		write(t, filepath.Join(source, "database/migrations", declaration.File), "package migrations\ntype "+declaration.Type+" struct{}\n")
	}
	published := filepath.Join(root, "database/migrations/add_account_status.go")
	write(t, published, "package migrations\ntype AddAccountStatus struct{}\n// host override\n")
	plan, err := host.PrepareAdoption(installation.AdoptionOptions{Source: source, Target: "modules/owned"})
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(context.Background()); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "bootstrap/migrations.go")
	assertCount(t, file, hostModule+"/database/migrations", "AddAccountStatus", 1)
	for _, declaration := range metadata.Migrations {
		if _, err := os.Stat(filepath.Join(root, "modules/owned/database/migrations", declaration.File)); err != nil {
			t.Fatal("adoption missed migration", err)
		}
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, published), "host override") {
		t.Fatal("uninstall lost published override")
	}
}

func TestCollectionUpgradeKeepsExistingPublishedImportAlias(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	write(t, filepath.Join(root, "bootstrap/app.go"), strings.Replace(modernApp, ".Start()", ".WithMigrations(Migrations).Start()", 1))
	file := filepath.Join(root, "bootstrap/migrations.go")
	write(t, file, `package bootstrap
import (
 "github.com/goravel/framework/contracts/database/schema"
 skeletonmigrations "example.com/host/database/migrations"
)
func Migrations()[]schema.Migration{return []schema.Migration{&skeletonmigrations.CreateAccounts{}}}
`)
	write(t, filepath.Join(root, "database/migrations/create_accounts.go"), "package migrations\ntype CreateAccounts struct{}\n")
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	assertCount(t, file, hostModule+"/database/migrations", "CreateAccounts", 1)
	assertCount(t, file, metadata.Module+"/database/migrations", "AddAccountStatus", 1)
	if importAlias(t, file, hostModule+"/database/migrations") != "skeletonmigrations" {
		t.Fatal("host import alias was changed")
	}
}

func TestMigrationCollectionSupportsInlineNativeBootstrap(t *testing.T) {
	resourceCollection(t)
	host, root := fixture(t, "modern")
	file := filepath.Join(root, "bootstrap/app.go")
	app := strings.Replace(modernApp, "import (", "import (\n\"github.com/goravel/framework/contracts/database/schema\"", 1)
	app = strings.Replace(app, ".Start()", ".WithMigrations(func() []schema.Migration {return []schema.Migration{}}).Start()", 1)
	write(t, file, app)
	if err := host.Sync(true); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"CreateAccounts", "AddAccountStatus"} {
		assertCount(t, file, metadata.Module+"/database/migrations", name, 1)
	}
	if err := host.Uninstall(); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"CreateAccounts", "AddAccountStatus"} {
		assertCount(t, file, metadata.Module+"/database/migrations", name, 0)
	}
	if _, err := os.Stat(filepath.Join(root, "bootstrap/migrations.go")); !os.IsNotExist(err) {
		t.Fatal("inline registration created a helper")
	}
}
