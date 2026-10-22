// Package models contains the package-owned native Goravel ORM models.
package models

import "github.com/goravel/framework/database/orm"

// SkeletonRecord uses the optional package migration's id, name and timestamps.
// It deliberately omits SoftDeletes because that migration has no deleted_at.
type SkeletonRecord struct {
	// Model supplies the primary key and creation and update timestamps.
	orm.Model
	// Name is the persisted name; normalization and validation belong to the
	// operation that writes the record.
	Name string `gorm:"column:name" json:"name"`
}

// TableName selects the fixed table created by the package's optional migration.
// Keep it aligned with that migration when adapting the skeleton to a package.
func (*SkeletonRecord) TableName() string {
	return "skeleton_records"
}
