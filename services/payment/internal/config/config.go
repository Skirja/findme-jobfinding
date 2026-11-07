// Package config holds the Payment service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "payment"

// Schema is the Postgres schema this service owns.
const Schema = "payment"

// Config is the Payment service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_PAYMENT_HTTP_PORT" default:"8005"`
	DatabaseURL  string `env:"FINDME_PAYMENT_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_PAYMENT_PASSWORD" required:"true"`
	GRPCPort     int    `env:"FINDME_PAYMENT_GRPC_PORT" default:"9005"`
	// GRPCCallerTokens is a list of caller:token pairs (TDD §4.2).
	GRPCCallerTokens []string `env:"FINDME_PAYMENT_GRPC_CALLER_TOKENS"`
	LogLevel         string   `env:"FINDME_LOG_LEVEL" default:"info"`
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
		DatabaseURL string `env:"FINDME_PAYMENT_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_PAYMENT_HTTP_PORT" default:"8005"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
