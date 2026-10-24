// Package metadata contains the identity changed by the package configurator.
package metadata

const (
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
	MigrationType        = "CreateSkeletonRecords"
	MigrationFile        = "create_skeleton_records.go"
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
