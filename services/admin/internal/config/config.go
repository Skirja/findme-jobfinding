// Package config holds the Admin service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import (
	"time"

	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
)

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
	// ServiceToken authenticates Admin to Auth, Job, User and Payment (TDD
	// §4.2).
	ServiceToken string `env:"FINDME_ADMIN_SERVICE_TOKEN" required:"true"`
	// AuthGRPCAddr serves AdminUserService (FR-701–FR-707).
	AuthGRPCAddr string `env:"FINDME_AUTH_GRPC_ADDR" required:"true"`
	// JobGRPCAddr serves the organization and job admin RPCs (FR-701,
	// FR-708–FR-713).
	JobGRPCAddr string `env:"FINDME_JOB_GRPC_ADDR" required:"true"`
	// UserGRPCAddr serves ProfileService GetUserSummaries, which labels a
	// report's user target (U6, H-11).
	UserGRPCAddr string `env:"FINDME_USER_GRPC_ADDR" required:"true"`
	// PaymentGRPCAddr serves PaymentAdminService (FR-701, FR-717–FR-719,
	// FR-722; ADR-0030 §7).
	PaymentGRPCAddr string `env:"FINDME_PAYMENT_GRPC_ADDR" required:"true"`
	// StatsInterval is the time between two runs of the platform stats
	// aggregator (FR-722, ADR-0030 §4).
	StatsInterval time.Duration `env:"FINDME_ADMIN_STATS_INTERVAL" default:"1h"`
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
	// WebOrigin is the public web origin of the blog sitemap URLs (S19,
	// ADR-0031 §5).
	WebOrigin string `env:"FINDME_WEB_ORIGIN" required:"true"`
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
		DatabaseURL string `env:"FINDME_ADMIN_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_ADMIN_HTTP_PORT" default:"8007"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
