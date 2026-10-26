package migrations

import (
	"fmt"
	"reflect"

	"github.com/goravel/framework/contracts/database/schema"
	"github.com/gorazana/package-skeleton/internal/metadata"
)

// All constructs the declared bundled migrations in metadata order. Add native
// constructors here and Type/File declarations to metadata when adding a new
// migration. The metadata stays dependency-free so migrations may use it.
func All() ([]schema.Migration, error) {
	implementations := []schema.Migration{&CreateSkeletonRecords{}}
	byType := make(map[string]schema.Migration, len(implementations))
	for _, migration := range implementations {
		byType[reflect.TypeOf(migration).Elem().Name()] = migration
	}
	selected := make([]schema.Migration, 0, len(metadata.Migrations))
	for _, declaration := range metadata.Migrations {
		migration, ok := byType[declaration.Type]
		if !ok {
			return nil, fmt.Errorf("bundled migration %s has no constructor in database/migrations.All", declaration.Type)
		}
		selected = append(selected, migration)
	}
	return selected, nil
}
