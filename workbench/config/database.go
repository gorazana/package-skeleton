package config

import (
	"github.com/goravel/framework/contracts/database/driver"
	"github.com/goravel/framework/facades"
	postgresfacades "github.com/goravel/postgres/facades"
	sqlitefacades "github.com/goravel/sqlite/facades"
)

func init() {
	config := facades.Config()
	// SQLite is the zero-setup default. DB_CONNECTION=postgres exercises the
	// same package migrations and ORM code against a real PostgreSQL server.
	config.Add("database", map[string]any{
		"default": config.Env("DB_CONNECTION", "sqlite"),
		"connections": map[string]any{
			"postgres": map[string]any{
				"host":     config.Env("DB_HOST", "127.0.0.1"),
				"port":     config.Env("DB_PORT", 5432),
				"database": config.Env("DB_DATABASE", "workbench"),
				"username": config.Env("DB_USERNAME", "postgres"),
				"password": config.Env("DB_PASSWORD", ""),
				"sslmode":  config.Env("DB_SSLMODE", "disable"),
				"schema":   config.Env("DB_SCHEMA", "public"),
				"prefix":   "",
				"singular": false,
				"via": func() (driver.Driver, error) {
					return postgresfacades.Postgres("postgres")
				},
			},
			"sqlite": map[string]any{
				"database": config.Env("DB_DATABASE", "database/workbench.sqlite"),
				"prefix":   "",
				"singular": false,
				"via": func() (driver.Driver, error) {
					return sqlitefacades.Sqlite("sqlite")
				},
			},
		},
		"pool": map[string]any{
			"max_idle_conns":    1,
			"max_open_conns":    1,
			"conn_max_idletime": 3600,
			"conn_max_lifetime": 3600,
		},
		"slow_threshold": 200,
		"migrations":     map[string]any{"table": "migrations"},
	})
}
