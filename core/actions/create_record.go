// Package actions contains application operations that change package state.
package actions

import (
	"fmt"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"

	packagemodels "github.com/elcomware/goravel-package-skeleton/core/models"
	"github.com/elcomware/goravel-package-skeleton/internal/metadata"
)

// CreateRecord demonstrates an optional persistence action. The host supplies a
// native query with its connection, context, scopes or transaction already set.
// Construct it for the workflow that owns that query; it does not boot a database
// or execute migrations.
type CreateRecord struct {
	query orm.Query
}

func NewCreateRecord(query orm.Query) *CreateRecord {
	return &CreateRecord{query: query}
}

func (a *CreateRecord) Execute(name string) (*packagemodels.SkeletonRecord, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("create %s record: name must not be empty", metadata.Name)
	}
	if a.query == nil {
		return nil, fmt.Errorf("create %s record: a native ORM query is required", metadata.Name)
	}
	record := &packagemodels.SkeletonRecord{Name: name}
	if err := a.query.Create(record); err != nil {
		return nil, fmt.Errorf("create %s record: %w", metadata.Name, err)
	}
	return record, nil
}
