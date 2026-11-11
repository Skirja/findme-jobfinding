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
	// ServiceToken authenticates Chat to User and Job (TDD §4.2).
	ServiceToken string `env:"FINDME_CHAT_SERVICE_TOKEN" required:"true"`
	// UserGRPCAddr and JobGRPCAddr serve participant display data and the
	// conversation checks (ADR-0023).
	UserGRPCAddr string `env:"FINDME_USER_GRPC_ADDR" required:"true"`
	JobGRPCAddr  string `env:"FINDME_JOB_GRPC_ADDR" required:"true"`
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
	// WebOrigin is the public origin of the web app; it may open /ws.
	WebOrigin string `env:"FINDME_WEB_ORIGIN" required:"true"`
	// AllowedOrigins adds origins that may open /ws (FR-415), for example
	// the Vite dev server; comma-separated.
	AllowedOrigins []string `env:"FINDME_CHAT_ALLOWED_ORIGINS"`
	// S3 settings (ADR-0012). S3PublicEndpoint is the host browsers use for
	// presigned URLs; empty means S3Endpoint.
	S3Endpoint        string `env:"FINDME_S3_ENDPOINT" required:"true"`
	S3PublicEndpoint  string `env:"FINDME_S3_PUBLIC_ENDPOINT"`
	S3Region          string `env:"FINDME_S3_REGION" default:"garage"`
	S3AccessKeyID     string `env:"FINDME_S3_ACCESS_KEY_ID" required:"true"`
	S3SecretAccessKey string `env:"FINDME_S3_SECRET_ACCESS_KEY" required:"true"`
}

// Origins returns the WebSocket origin allowlist.
func (c Config) Origins() []string { return append([]string{c.WebOrigin}, c.AllowedOrigins...) }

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
