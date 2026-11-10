// Package config holds the Notification service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "notification"

// Schema is the Postgres schema this service owns.
const Schema = "notification"

// Config is the Notification service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_NOTIFICATION_HTTP_PORT" default:"8008"`
	DatabaseURL  string `env:"FINDME_NOTIFICATION_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_NOTIFICATION_PASSWORD" required:"true"`
	GRPCPort     int    `env:"FINDME_NOTIFICATION_GRPC_PORT" default:"9008"`
	// GRPCCallerTokens is a list of caller:token pairs (TDD §4.2).
	GRPCCallerTokens []string `env:"FINDME_NOTIFICATION_GRPC_CALLER_TOKENS"`
	LogLevel         string   `env:"FINDME_LOG_LEVEL" default:"info"`

	// SMTPHost and SMTPPort reach the dev mail server (Mailpit).
	SMTPHost string `env:"FINDME_NOTIFICATION_SMTP_HOST" default:"127.0.0.1"`
	SMTPPort int    `env:"FINDME_NOTIFICATION_SMTP_PORT" default:"1025"`
	// EmailFrom is the sender of every email.
	EmailFrom string `env:"FINDME_NOTIFICATION_EMAIL_FROM" default:"FINDME <no-reply@findme.local>"`
	// BrevoAPIKey selects the Brevo adapter (POST /v3/smtp/email) when set;
	// otherwise emails go over SMTP.
	BrevoAPIKey string `env:"FINDME_NOTIFICATION_BREVO_API_KEY"`
	// BrevoBaseURL is the Brevo API origin.
	BrevoBaseURL string `env:"FINDME_NOTIFICATION_BREVO_BASE_URL" default:"https://api.brevo.com"`
	// WebOrigin is the public origin of the web app, for links in emails.
	WebOrigin string `env:"FINDME_WEB_ORIGIN" required:"true"`
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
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
		DatabaseURL string `env:"FINDME_NOTIFICATION_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_NOTIFICATION_HTTP_PORT" default:"8008"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
