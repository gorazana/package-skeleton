// Package migrations contains the optional native schema migration for the
// skeleton record example. The host chooses when to register and run it through
// Goravel's migrator after configuring Schema and a database driver.
package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

// CreateSkeletonRecords is an optional, real Goravel migration example.
// Keep its signature and applied schema history stable after distribution.
// Publishing/registering this migration never executes it automatically.
// The zero value is ready for registration with the host migrator.
type CreateSkeletonRecords struct{}

// Signature returns the migration's stable ordering and history identifier.
// Preserve it after the migration has been applied; later changes need a new
// migration instead of a rewritten history entry.
func (*CreateSkeletonRecords) Signature() string {
	return "2026_10_21_000001_create_skeleton_records_table"
}

// Up creates skeleton_records with an ID, name and creation/update timestamps
// through the host's Schema facade. It returns the schema operation's error and
// requires the host to have configured a database connection and schema driver.
func (*CreateSkeletonRecords) Up() error {
	return facades.Schema().Create("skeleton_records", func(table schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	})
}

// Down drops skeleton_records if it exists, removing its records. It returns
// the schema operation's error. This is the migration's destructive rollback;
// package uninstallation does not call it.
func (*CreateSkeletonRecords) Down() error {
	return facades.Schema().DropIfExists("skeleton_records")
}
