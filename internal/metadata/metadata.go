// Package metadata contains the identity changed by the package configurator.
package metadata

const (
	Module         = "github.com/elcomware/goravel-package-skeleton"
	Name           = "skeleton"
	Provider       = "SkeletonServiceProvider"
	WithMigrations = false
	Binding        = Module + ".service"
	MigrationType  = "CreateSkeletonRecords"
	MigrationFile  = "create_skeleton_records.go"
)
