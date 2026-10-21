package routes

import (
	"strings"
	"testing"

	contractsroute "github.com/goravel/framework/contracts/route"
	frameworkroute "github.com/goravel/framework/route"

	packageconfig "github.com/elcomware/goravel-package-skeleton/config"
)

func TestDisabledRoutesDoNotRequireHTTPFacilities(t *testing.T) {
	if err := Register(nil, packageconfig.DefaultOptions()); err != nil {
		t.Fatalf("default headless package required a router: %v", err)
	}
}

func TestEnabledRoutesReportMissingNativeRouterOrDriver(t *testing.T) {
	options := packageconfig.DefaultOptions()
	options.RoutesEnabled = true
	var absent *frameworkroute.Route
	for _, example := range []struct {
		name   string
		router contractsroute.Router
	}{
		{name: "missing binding"},
		{name: "typed nil binding", router: absent},
		{name: "native provider without driver", router: &frameworkroute.Route{}},
	} {
		t.Run(example.name, func(t *testing.T) {
			err := Register(example.router, options)
			if err == nil || !strings.Contains(err.Error(), ".routes.enabled") || !strings.Contains(err.Error(), "HTTP driver") {
				t.Fatalf("missing HTTP facility did not produce an actionable configuration error: %v", err)
			}
		})
	}
}
