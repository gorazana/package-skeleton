package config

import "github.com/goravel/framework/facades"

func init() {
	config := facades.Config()
	// A host may override one key without copying the package's entire config.
	// Enabled, default_name, command settings and resource paths keep the
	// package defaults. Edit this map and rebuild to try other host overrides.
	config.Add("skeleton", map[string]any{
		"greeting": config.Env("SKELETON_GREETING", "Hello"),
	})
}
