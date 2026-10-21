package config

import "github.com/goravel/framework/facades"

func init() {
	config := facades.Config()
	config.Add("logging", map[string]any{
		"default": "single",
		"channels": map[string]any{
			"single": map[string]any{
				"driver":    "single",
				"path":      config.Env("LOG_PATH", "storage/logs/workbench.log"),
				"level":     "debug",
				"print":     false,
				"formatter": "text",
			},
		},
	})
}
