package scaffold

import (
	"reflect"
	"testing"
)

func TestNativeContractSelection(t *testing.T) {
	got, err := ParseNativeContracts("Cache, auth, log,ai,telemetry,cache")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"ai", "auth", "cache", "log", "telemetry"}) {
		t.Fatalf("contracts %v", got)
	}
	for _, bad := range []string{"cache,bogus", "auth,,log", "saml", "scim", "oauth-server"} {
		if _, err := ParseNativeContracts(bad); err == nil {
			t.Errorf("accepted contract %q", bad)
		}
	}
}

func TestNativeCatalogueUsesFrameworkRegistry(t *testing.T) {
	catalogue := NativeCatalogue()
	if len(catalogue) < 20 {
		t.Fatalf("incomplete native catalogue: %d", len(catalogue))
	}
	names := []string{}
	for _, capability := range catalogue {
		if capability.Name == "" || capability.Description == "" {
			t.Fatalf("incomplete capability: %+v", capability)
		}
		names = append(names, capability.Name)
	}
	if _, err := NativeContracts(names); err != nil {
		t.Fatal(err)
	}
}
