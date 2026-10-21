package config

import "github.com/goravel/framework/facades"

// Boot follows Goravel's config convention: importing this package executes
// every config file's init function, including files added by a publisher.
// Keep this package imported through bootstrap.WithConfig when adding files.
func Boot() {}

func init() {
	config := facades.Config()
	config.Add("app", map[string]any{
		"name":            config.Env("APP_NAME", "Package Workbench"),
		"env":             config.Env("APP_ENV", "local"),
		"debug":           config.Env("APP_DEBUG", false),
		"key":             config.Env("APP_KEY", ""),
		"timezone":        "UTC",
		"locale":          "en",
		"fallback_locale": "en",
	})
	config.Add("workbench", map[string]any{
		"migrations": config.Env("WORKBENCH_MIGRATIONS", false),
	})
}
