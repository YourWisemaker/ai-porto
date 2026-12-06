package config

import (
	"net/url"
	"strings"

	"github.com/goravel/framework/contracts/database/driver"
	postgresfacades "github.com/goravel/postgres/facades"
	"goravel/app/facades"
)

// databaseURL reads DB_URL, or POSTGRES_URL as set by the Supabase Vercel integration.
// Goravel's own "dsn" option panics on queries, so the URL is split into the usual fields.
// Unset or invalid gives an empty URL and the DB_* vars apply.
func databaseURL() *url.URL {
	raw, _ := facades.Config().Env("DB_URL", facades.Config().Env("POSTGRES_URL", "")).(string)
	parsed, err := url.Parse(raw)
	if err != nil {
		return &url.URL{}
	}

	return parsed
}

// urlOrEnv returns the value from the URL when present, else the env var.
func urlOrEnv(fromURL, key string, fallback any) any {
	if fromURL != "" {
		return fromURL
	}

	return facades.Config().Env(key, fallback)
}

func init() {
	config := facades.Config()
	db := databaseURL()
	password, _ := db.User.Password()
	config.Add("database", map[string]any{
		// Default database connection name
		"default": config.Env("DB_CONNECTION", "postgres"),
		// Database connections
		"connections": map[string]any{
			"postgres": map[string]any{
				"host":     urlOrEnv(db.Hostname(), "DB_HOST", ""),
				"port":     urlOrEnv(db.Port(), "DB_PORT", ""),
				"database": urlOrEnv(strings.TrimPrefix(db.Path, "/"), "DB_DATABASE", ""),
				"username": urlOrEnv(db.User.Username(), "DB_USERNAME", ""),
				"password": urlOrEnv(password, "DB_PASSWORD", ""),
				"sslmode":  urlOrEnv(db.Query().Get("sslmode"), "DB_SSLMODE", "disable"),
				"singular": false,
				"prefix":   "",
				"schema":   config.Env("DB_SCHEMA", "public"),
				"via": func() (driver.Driver, error) {
					return postgresfacades.Postgres("postgres")
				},
			},
		},
		// Pool configuration
		"pool": map[string]any{
			// Sets the maximum number of connections in the idle
			// connection pool.
			//
			// If MaxOpenConns is greater than 0 but less than the new MaxIdleConns,
			// then the new MaxIdleConns will be reduced to match the MaxOpenConns limit.
			//
			// If n <= 0, no idle connections are retained.
			"max_idle_conns": 10,
			// Sets the maximum number of open connections to the database.
			//
			// If MaxIdleConns is greater than 0 and the new MaxOpenConns is less than
			// MaxIdleConns, then MaxIdleConns will be reduced to match the new
			// MaxOpenConns limit.
			//
			// If n <= 0, then there is no limit on the number of open connections.
			"max_open_conns": 100,
			// Sets the maximum amount of time a connection may be idle.
			//
			// Expired connections may be closed lazily before reuse.
			//
			// If d <= 0, connections are not closed due to a connection's idle time.
			// Unit: Second
			"conn_max_idletime": 3600,
			// Sets the maximum amount of time a connection may be reused.
			//
			// Expired connections may be closed lazily before reuse.
			//
			// If d <= 0, connections are not closed due to a connection's age.
			// Unit: Second
			"conn_max_lifetime": 3600,
		},
		// Sets the threshold for slow queries in milliseconds, the slow query will be logged.
		// Unit: Millisecond
		"slow_threshold": 200,
		// Migration Repository Table
		//
		// This table keeps track of all the migrations that have already run for
		// your application. Using this information, we can determine which of
		// the migrations on disk haven't actually been run in the database.
		"migrations": map[string]any{
			"table": "migrations",
		},
	})
}
