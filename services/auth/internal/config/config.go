// Package config holds the Auth service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "auth"

// Schema is the Postgres schema this service owns.
const Schema = "auth"

// Config is the Auth service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_AUTH_HTTP_PORT" default:"8001"`
	DatabaseURL  string `env:"FINDME_AUTH_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_AUTH_PASSWORD" required:"true"`
	GRPCPort     int    `env:"FINDME_AUTH_GRPC_PORT" default:"9001"`
	// GRPCCallerTokens is a list of caller:token pairs (TDD §4.2).
	GRPCCallerTokens []string `env:"FINDME_AUTH_GRPC_CALLER_TOKENS"`
	LogLevel         string   `env:"FINDME_LOG_LEVEL" default:"info"`

	// JWTPrivateKeyPath is the PEM of the current RS256 signing key.
	JWTPrivateKeyPath string `env:"FINDME_AUTH_JWT_PRIVATE_KEY_PATH" required:"true"`
	// JWTPreviousKeyPath is the PEM of the previous key during a rotation;
	// empty otherwise (services/auth/README.md).
	JWTPreviousKeyPath string `env:"FINDME_AUTH_JWT_PREVIOUS_KEY_PATH"`
	// WebOrigin is the public origin, used for email links and the OAuth
	// redirect URIs.
	WebOrigin string `env:"FINDME_WEB_ORIGIN" required:"true"`
	// TermsVersion is the version of the terms accepted at registration.
	TermsVersion string `env:"FINDME_AUTH_TERMS_VERSION" default:"2026-11-07"`

	// ServiceToken authenticates Auth to Notification (ADR-0006).
	ServiceToken string `env:"FINDME_AUTH_SERVICE_TOKEN" required:"true"`
	// NotificationGRPCAddr is the Notification gRPC address.
	NotificationGRPCAddr string `env:"FINDME_NOTIFICATION_GRPC_ADDR" required:"true"`

	// OAuth clients; a provider without a client ID is disabled.
	GoogleClientID       string `env:"FINDME_AUTH_GOOGLE_CLIENT_ID"`
	GoogleClientSecret   string `env:"FINDME_AUTH_GOOGLE_CLIENT_SECRET"`
	LinkedInClientID     string `env:"FINDME_AUTH_LINKEDIN_CLIENT_ID"`
	LinkedInClientSecret string `env:"FINDME_AUTH_LINKEDIN_CLIENT_SECRET"`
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
		DatabaseURL string `env:"FINDME_AUTH_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_AUTH_HTTP_PORT" default:"8001"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
