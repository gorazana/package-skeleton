package config

import "github.com/goravel/framework/facades"

func init() {
	config := facades.Config()
	// A host may override one key without copying the package's entire config.
	// Default names, command settings and resource paths keep the package
	// defaults. The workbench explicitly opts in to the package HTTP example.
	config.Add("skeleton", map[string]any{
		"enabled":  config.Env("SKELETON_ENABLED", true),
		"greeting": config.Env("SKELETON_GREETING", "Hello"),
		"routes": map[string]any{
			"enabled": config.Env("SKELETON_ROUTES_ENABLED", true),
			"prefix":  config.Env("SKELETON_ROUTE_PREFIX", "skeleton"),
		},
	})
}
