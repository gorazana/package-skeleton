package facades

import (
	"github.com/gorazana/package-skeleton/contracts"
	packagefacades "github.com/gorazana/package-skeleton/facades"
)

// Skeleton makes the package facade available through the application's own
// facade namespace, as with other native Goravel application facades.
func Skeleton() contracts.Service {
	return packagefacades.Skeleton()
}
