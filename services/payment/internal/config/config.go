// Package config holds the Payment service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import (
	"fmt"

	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
)

// Name is the service name; it is also its NATS user.
const Name = "payment"

// Schema is the Postgres schema this service owns.
const Schema = "payment"

// Providers selectable with PAYMENT_PROVIDER (ADR-0015).
const (
	ProviderStub   = "stub"
	ProviderXendit = "xendit"
)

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
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
	// ServiceToken authenticates Payment to Job (ADR-0006).
	ServiceToken string `env:"FINDME_PAYMENT_SERVICE_TOKEN" required:"true"`
	// JobGRPCAddr is the Job gRPC address (organization membership and
	// billing info).
	JobGRPCAddr string `env:"FINDME_JOB_GRPC_ADDR" required:"true"`
	// WebOrigin is the public origin; checkout returns to its result page.
	WebOrigin string `env:"FINDME_WEB_ORIGIN" required:"true"`
	// Provider is stub (local work, tests) or xendit (ADR-0015).
	Provider string `env:"PAYMENT_PROVIDER" default:"stub"`
	// XenditSecretKey authenticates the Payments API calls (xendit only).
	XenditSecretKey string `env:"FINDME_PAYMENT_XENDIT_SECRET_KEY"`
	XenditBaseURL   string `env:"FINDME_PAYMENT_XENDIT_BASE_URL" default:"https://api.xendit.co"`
	// XenditChannelCode is the payment channel whose action redirects the
	// customer to a web checkout.
	XenditChannelCode string `env:"FINDME_PAYMENT_XENDIT_CHANNEL_CODE" default:"DANA"`
	// CallbackToken is the x-callback-token every webhook must carry.
	CallbackToken string `env:"FINDME_PAYMENT_XENDIT_CALLBACK_TOKEN" required:"true"`
	// PostCreditPriceIDR is the one-time price of one post credit (FR-519).
	PostCreditPriceIDR int64 `env:"FINDME_PAYMENT_POST_CREDIT_PRICE_IDR" default:"99000"`
}

// Load reads and validates the configuration.
func Load() (Config, error) {
	var c Config
	if err := kitconfig.Load(&c); err != nil {
		return c, err
	}
	switch c.Provider {
	case ProviderStub:
	case ProviderXendit:
		if c.XenditSecretKey == "" {
			return c, fmt.Errorf("config: FINDME_PAYMENT_XENDIT_SECRET_KEY is required with PAYMENT_PROVIDER=xendit")
		}
	default:
		return c, fmt.Errorf("config: PAYMENT_PROVIDER must be stub or xendit, got %q", c.Provider)
	}
	if c.PostCreditPriceIDR <= 0 {
		return c, fmt.Errorf("config: FINDME_PAYMENT_POST_CREDIT_PRICE_IDR must be positive")
	}
	return c, nil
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
