package scaffold

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestPublishedProviderIdentityPreservesUnderscores(t *testing.T) {
	for _, tc := range []struct{ pkg, provider string }{
		{"parcel", "ParcelServiceProvider"},
		{"parcel_", "Parcel_ServiceProvider"},
		{"parcel__", "Parcel__ServiceProvider"},
		{"parcel_kit", "Parcel_kitServiceProvider"},
		{"app_", "App_ServiceProvider"},
	} {
		t.Run(tc.pkg, func(t *testing.T) {
			source := fixture(t)
			output := filepath.Join(tempDir(t), "generated")
			result, err := Generate(source, Options{Module: "example.com/acme/" + tc.pkg, Package: tc.pkg, Output: output})
			if err != nil {
				t.Fatal(err)
			}
			if result.Provider != tc.provider {
				t.Fatalf("published provider = %q, want %q; distinct package identifiers must retain distinct types", result.Provider, tc.provider)
			}
			for _, name := range []string{tc.pkg + ".go", "internal/metadata/metadata.go", "workbench/main.go"} {
				if contents := read(t, filepath.Join(output, filepath.FromSlash(name))); !strings.Contains(contents, tc.provider) {
					t.Fatalf("%s does not use the published provider identity %s", name, tc.provider)
				}
			}
		})
	}
}
