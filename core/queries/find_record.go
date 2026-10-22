// Package queries contains reusable reads of package-owned data.
package queries

import (
	"fmt"

	"github.com/goravel/framework/contracts/database/orm"

	packagemodels "github.com/elcomware/goravel-package-skeleton/core/models"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// FindRecord uses the host's native query so connection, context, scopes and
// transaction ownership remain with the caller. Its concurrency guarantees are
// those of the supplied query; it adds no synchronization or query isolation.
type FindRecord struct {
	query orm.Query
}

// NewFindRecord retains query without opening a connection, starting a
// transaction, or issuing a read. A nil query is reported by Execute.
func NewFindRecord(query orm.Query) *FindRecord {
	return &FindRecord{query: query}
}

// Execute reads the first record matching id within the supplied query's scopes.
// It returns nil and an error if no query is configured or FirstOrFail fails,
// including when no record matches. ORM errors are wrapped with operation context
// and remain available through errors.Is and errors.As. The id is passed to the
// ORM unchanged, including when it is zero.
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
