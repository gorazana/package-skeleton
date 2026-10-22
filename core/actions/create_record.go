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
// or execute migrations. Query lifetime and any synchronization required to reuse
// the query remain the caller's responsibility.
type CreateRecord struct {
	query orm.Query
}

// NewCreateRecord retains query for subsequent inserts without validating it or
// starting a transaction. Pass a query for the connection and transaction in
// which the record belongs. A nil query is reported by Execute.
func NewCreateRecord(query orm.Query) *CreateRecord {
	return &CreateRecord{query: query}
}

// Execute trims name and inserts a record into the supplied query's connection.
// It returns the model populated by the ORM on success, or nil and an error for
// an empty name, a missing query, or an insert failure. ORM errors are wrapped
// with operation context and remain available through errors.Is and errors.As.
//
// Execute applies no greeting length limit and does not commit or roll back a
// caller-supplied transaction.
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
