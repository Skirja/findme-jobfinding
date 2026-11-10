// Package config holds the Job service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "job"

// Schema is the Postgres schema this service owns.
const Schema = "job"

// Config is the Job service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_JOB_HTTP_PORT" default:"8003"`
	DatabaseURL  string `env:"FINDME_JOB_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_JOB_PASSWORD" required:"true"`
	GRPCPort     int    `env:"FINDME_JOB_GRPC_PORT" default:"9003"`
	// GRPCCallerTokens is a list of caller:token pairs (TDD §4.2).
	GRPCCallerTokens []string `env:"FINDME_JOB_GRPC_CALLER_TOKENS"`
	LogLevel         string   `env:"FINDME_LOG_LEVEL" default:"info"`
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
	// S3 settings (ADR-0012). S3PublicEndpoint is the host browsers use for
	// presigned URLs; empty means S3Endpoint.
	S3Endpoint        string `env:"FINDME_S3_ENDPOINT" required:"true"`
	S3PublicEndpoint  string `env:"FINDME_S3_PUBLIC_ENDPOINT"`
	S3Region          string `env:"FINDME_S3_REGION" default:"garage"`
	S3AccessKeyID     string `env:"FINDME_S3_ACCESS_KEY_ID" required:"true"`
	S3SecretAccessKey string `env:"FINDME_S3_SECRET_ACCESS_KEY" required:"true"`
	// ServiceToken authenticates Job to Notification, Payment and User
	// (ADR-0006).
	ServiceToken string `env:"FINDME_JOB_SERVICE_TOKEN" required:"true"`
	// NotificationGRPCAddr is the Notification gRPC address (member
	// invitation emails, FR-226).
	NotificationGRPCAddr string `env:"FINDME_NOTIFICATION_GRPC_ADDR" required:"true"`
	// PaymentGRPCAddr is the Payment gRPC address (publish entitlements and
	// plan features, FR-304, FR-307, FR-522).
	PaymentGRPCAddr string `env:"FINDME_PAYMENT_GRPC_ADDR" required:"true"`
	// UserGRPCAddr is the User gRPC address (skills of a job, FR-301).
	UserGRPCAddr string `env:"FINDME_USER_GRPC_ADDR" required:"true"`
	// WebOrigin is the public origin, used for invitation links and the
	// sitemap and robots URLs (S7).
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
		DatabaseURL string `env:"FINDME_JOB_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_JOB_HTTP_PORT" default:"8003"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
