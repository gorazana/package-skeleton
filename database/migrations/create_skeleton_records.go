package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"
)

// CreateSkeletonRecords is an optional, real Goravel migration example.
// Keep its signature and applied schema history stable after distribution.
// Publishing/registering this migration never executes it automatically.
type CreateSkeletonRecords struct{}

func (*CreateSkeletonRecords) Signature() string {
	return "2026_10_21_000001_create_skeleton_records_table"
}

func (*CreateSkeletonRecords) Up() error {
	return facades.Schema().Create("skeleton_records", func(table schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	})
}

func (*CreateSkeletonRecords) Down() error {
	return facades.Schema().DropIfExists("skeleton_records")
}
