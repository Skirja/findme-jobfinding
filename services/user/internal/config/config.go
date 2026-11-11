// Package config holds the User service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"

// Name is the service name; it is also its NATS user.
const Name = "user"

// Schema is the Postgres schema this service owns.
const Schema = "user_profile"

// Config is the User service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_USER_HTTP_PORT" default:"8002"`
	DatabaseURL  string `env:"FINDME_USER_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_USER_PASSWORD" required:"true"`
	GRPCPort     int    `env:"FINDME_USER_GRPC_PORT" default:"9002"`
	// GRPCCallerTokens is a list of caller:token pairs (TDD §4.2).
	GRPCCallerTokens []string `env:"FINDME_USER_GRPC_CALLER_TOKENS"`
	LogLevel         string   `env:"FINDME_LOG_LEVEL" default:"info"`
	// ServiceToken authenticates User to Job (campus organizations, S10).
	ServiceToken string `env:"FINDME_USER_SERVICE_TOKEN" required:"true"`
	// JobGRPCAddr is the Job gRPC address (campus checks of student
	// affiliations, S10).
	JobGRPCAddr string `env:"FINDME_JOB_GRPC_ADDR" required:"true"`
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
	// S3 settings (ADR-0012). S3PublicEndpoint is the host browsers use for
	// presigned URLs; empty means S3Endpoint.
	S3Endpoint        string `env:"FINDME_S3_ENDPOINT" required:"true"`
	S3PublicEndpoint  string `env:"FINDME_S3_PUBLIC_ENDPOINT"`
	S3Region          string `env:"FINDME_S3_REGION" default:"garage"`
	S3AccessKeyID     string `env:"FINDME_S3_ACCESS_KEY_ID" required:"true"`
	S3SecretAccessKey string `env:"FINDME_S3_SECRET_ACCESS_KEY" required:"true"`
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
		DatabaseURL string `env:"FINDME_USER_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_USER_HTTP_PORT" default:"8002"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
