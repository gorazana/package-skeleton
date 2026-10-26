package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"
	"github.com/goravel/framework/facades"

	packagemigrations "github.com/gorazana/package-skeleton/database/migrations"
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
	bundled, err := packagemigrations.All()
	if err != nil {
		panic(err)
	}
	schemaFacade := facades.Schema()
	registered := make(map[string]bool)
	for _, migration := range schemaFacade.Migrations() {
		registered[migration.Signature()] = true
	}
	for _, migration := range bundled {
		if registered[migration.Signature()] {
			continue
		} // Published host versions win individually.
		schemaFacade.Register([]schema.Migration{migration})
		registered[migration.Signature()] = true
	}
}
