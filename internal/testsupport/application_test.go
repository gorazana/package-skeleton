package testsupport_test

import (
	"testing"

	"github.com/gorazana/package-skeleton/internal/testsupport"
)

func TestApplicationsHaveIndependentContainers(t *testing.T) {
	first, second := testsupport.NewApplication(), testsupport.NewApplication()
	first.Instance("test.instance", "first")
	value, err := first.Make("test.instance")
	if err != nil || value != "first" {
		t.Fatalf("instance = %v, %v", value, err)
	}
	if _, err := second.Make("test.instance"); err == nil {
		t.Fatal("instance leaked into another boundary application")
	}
	if first.MakeLog() != nil || second.MakeLog() != nil {
		t.Fatal("unregistered optional logger should resolve to nil")
	}
}
