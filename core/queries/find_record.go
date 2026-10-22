// Package queries contains reusable reads of package-owned data.
package queries

import (
	"fmt"

	"github.com/goravel/framework/contracts/database/orm"

	packagemodels "github.com/elcomware/goravel-package-skeleton/core/models"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// FindRecord uses the host's native query so connection, context, scopes and
// transaction ownership remain with the caller.
type FindRecord struct {
	query orm.Query
}

func NewFindRecord(query orm.Query) *FindRecord {
	return &FindRecord{query: query}
}

func (q *FindRecord) Execute(id uint) (*packagemodels.SkeletonRecord, error) {
	if q.query == nil {
		return nil, fmt.Errorf("find %s record: a native ORM query is required", metadata.Name)
	}
	var record packagemodels.SkeletonRecord
	if err := q.query.Where("id", id).FirstOrFail(&record); err != nil {
		return nil, fmt.Errorf("find %s record: %w", metadata.Name, err)
	}
	return &record, nil
}
