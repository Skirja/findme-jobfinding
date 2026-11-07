// Package config holds the Chat service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "chat"

// Schema is the Postgres schema this service owns.
const Schema = "chat"

// Config is the Chat service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_CHAT_HTTP_PORT" default:"8004"`
	DatabaseURL  string `env:"FINDME_CHAT_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_CHAT_PASSWORD" required:"true"`
	LogLevel     string `env:"FINDME_LOG_LEVEL" default:"info"`
}

// Load reads and validates the configuration.
func Load() (Config, error) {
	var c Config
	err := kitconfig.Load(&c)
	return c, err
}

// LoadDatabaseURL reads only the DSN, for migrate and seed: the one-shot
// migrate container gets no other settings.
func LoadDatabaseURL() (string, error) {
	var c struct {
		DatabaseURL string `env:"FINDME_CHAT_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_CHAT_HTTP_PORT" default:"8004"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
