package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"

	packagemigrations "github.com/elcomware/goravel-package-skeleton/database/migrations"
)

// Migrations is the standard native registration point. Goravel's package
// installer can add published host migrations to this literal.
func Migrations() []schema.Migration {
	return []schema.Migration{}
}

// The callback runs after Goravel registers Migrations and before Artisan runs.
// Keeping development-only selection here leaves the native Migrations literal
// intact for package:install and skeleton:publish to update safely.
func registerOptionalPackageMigration() {
	if !facades.Config().GetBool("workbench.migrations") {
		return
	}
	schemaFacade := facades.Schema()
	for _, migration := range schemaFacade.Migrations() {
		if migration.Signature() == (&packagemigrations.CreateSkeletonRecords{}).Signature() {
			// A published host migration takes precedence over the bundled example.
			return
		}
	}
	schemaFacade.Register([]schema.Migration{&packagemigrations.CreateSkeletonRecords{}})
}
