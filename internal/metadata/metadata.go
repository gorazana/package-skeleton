// Package metadata contains the identity changed by the package configurator.
package metadata

// Migration declares a bundled migration and its publishable source file.
// Preserve ordering and applied signatures; append a descriptor for each later
// schema change. Native consumers register constructors in database/migrations.
type Migration struct{ Type, File string }

// Stubs lists slash-separated names relative to resources/stubs. Add each
// publishable resource here; filenames are independent of package operations.
var Stubs = []string{"skeleton.stub"}

// Migrations is the ordered, authoritative registration/publication collection.
// An empty collection is valid. Published host files replace members separately.
var Migrations = []Migration{
	{Type: "CreateSkeletonRecords", File: "create_skeleton_records.go"},
}

const (
	WithExample          = true
	AllowSourceOwnership = true
	WithHTTP             = true
	WithDatabase         = true
	WithCommands         = true
	Family               = "framework"
	Delivery             = "hybrid"
	Module               = "github.com/gorazana/package-skeleton"
	Name                 = "skeleton"
	Provider             = "SkeletonServiceProvider"
	WithMigrations       = false
	PublishConfig        = true
	PublishProvider      = true
	PublishStubs         = true
	PublishMigrations    = true
	Binding              = Module + ".service"
	// Deprecated: use Migrations. These names describe the original example only.
	MigrationType = "CreateSkeletonRecords"
	MigrationFile = "create_skeleton_records.go"
)

// CanPublish returns whether the package author exposed a native Goravel
// vendor:publish resource group when scaffolding this package.
func CanPublish(group string) bool {
	switch group {
	case "config":
		return PublishConfig
	case "provider":
		return PublishProvider
	case "stubs":
		return PublishStubs
	case "migrations":
		return PublishMigrations
	default:
		return false
	}
}
