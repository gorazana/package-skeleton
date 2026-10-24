package scaffold

import (
	"reflect"
	"testing"
)

func TestNativeContractSelection(t *testing.T) {
	got, err := ParseNativeContracts("Cache, auth, log,cache")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"auth", "cache", "log"}) {
		t.Fatalf("contracts %v", got)
	}
	for _, bad := range []string{"cache,bogus", "auth,,log", "saml", "scim", "oauth-server"} {
		if _, err := ParseNativeContracts(bad); err == nil {
			t.Errorf("accepted contract %q", bad)
		}
	}
}
