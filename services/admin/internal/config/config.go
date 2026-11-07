// Package config holds the Admin service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "admin"

// Schema is the Postgres schema this service owns.
const Schema = "admin"

// Config is the Admin service configuration.
type Config struct {
	HTTPPort    int    `env:"FINDME_ADMIN_HTTP_PORT" default:"8007"`
	DatabaseURL string `env:"FINDME_ADMIN_DATABASE_URL" required:"true"`
	RedisURL    string `env:"FINDME_REDIS_URL" required:"true"`
	LogLevel    string `env:"FINDME_LOG_LEVEL" default:"info"`
}

// Load reads and validates the configuration.
func Load() (Config, error) {
	var c Config
	err := kitconfig.Load(&c)
	return c, err
}
