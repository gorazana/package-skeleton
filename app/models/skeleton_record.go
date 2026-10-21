// Package models contains the package-owned native Goravel ORM models.
package models

import "github.com/goravel/framework/database/orm"

// SkeletonRecord uses the optional package migration's id, name and timestamps.
// It deliberately omits SoftDeletes because that migration has no deleted_at.
type SkeletonRecord struct {
	orm.Model
	Name string `gorm:"column:name" json:"name"`
}

func (*SkeletonRecord) TableName() string {
	return "skeleton_records"
}
