package facades

import (
	"github.com/elcomware/goravel-package-skeleton/contracts"
	packagefacades "github.com/elcomware/goravel-package-skeleton/facades"
)

// Skeleton makes the package facade available through the application's own
// facade namespace, as with other native Goravel application facades.
func Skeleton() contracts.Service {
	return packagefacades.Skeleton()
}
