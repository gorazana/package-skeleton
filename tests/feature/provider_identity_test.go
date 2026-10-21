package feature_test

import (
	"fmt"
	"testing"

	packageapi "github.com/elcomware/goravel-package-skeleton"
)

func TestProviderRuntimeIdentityContainsThePackageName(t *testing.T) {
	// Goravel's native provider repository deduplicates by fmt.Sprintf("%T").
	// The exact root package identifier must remain part of that identity.
	identity := fmt.Sprintf("%T", &packageapi.ServiceProvider{})
	if identity != "*skeleton.ServiceProvider" {
		t.Fatalf("provider runtime identity = %q, want the root package identity *skeleton.ServiceProvider", identity)
	}
}
