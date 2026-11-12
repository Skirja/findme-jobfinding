// Package config holds the AI service configuration, read only from
// environment variables and validated at startup (TDD §17).
package config

import (
	"fmt"
	"time"

	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
)

// Name is the service name; it is also its NATS user.
const Name = "ai"

// Schema is the Postgres schema this service owns.
const Schema = "ai"

// Config is the AI service configuration.
type Config struct {
	HTTPPort     int    `env:"FINDME_AI_HTTP_PORT" default:"8006"`
	DatabaseURL  string `env:"FINDME_AI_DATABASE_URL" required:"true"`
	RedisURL     string `env:"FINDME_REDIS_URL" required:"true"`
	NATSURL      string `env:"FINDME_NATS_URL" required:"true"`
	NATSPassword string `env:"FINDME_NATS_AI_PASSWORD" required:"true"`
	LogLevel     string `env:"FINDME_LOG_LEVEL" default:"info"`
	// ServiceToken authenticates AI to User (TDD §4.2).
	ServiceToken string `env:"FINDME_AI_SERVICE_TOKEN" required:"true"`
	// UserGRPCAddr serves resumes and profile skills (FR-611, FR-621).
	UserGRPCAddr string `env:"FINDME_USER_GRPC_ADDR" required:"true"`
	// JobGRPCAddr serves active jobs, applications and organization display
	// data for recommendations (FR-601, ADR-0025).
	JobGRPCAddr string `env:"FINDME_JOB_GRPC_ADDR" required:"true"`
	// S3 settings (ADR-0012), used to presign organization logos of
	// recommended jobs. S3PublicEndpoint is the host browsers use; empty
	// means S3Endpoint.
	S3Endpoint        string `env:"FINDME_S3_ENDPOINT" required:"true"`
	S3PublicEndpoint  string `env:"FINDME_S3_PUBLIC_ENDPOINT"`
	S3Region          string `env:"FINDME_S3_REGION" default:"garage"`
	S3AccessKeyID     string `env:"FINDME_S3_ACCESS_KEY_ID" required:"true"`
	S3SecretAccessKey string `env:"FINDME_S3_SECRET_ACCESS_KEY" required:"true"`
	// JWKSURL is where access-token keys are fetched (ADR-0009).
	JWKSURL string `env:"FINDME_JWKS_URL" required:"true"`
	// Provider is stub (deterministic, for development and tests) or openai
	// (any OpenAI-compatible endpoint: OpenAI, Gemini, Ollama), ADR-0024 §1.
	// It has no default, so a deployment cannot fall back to the stub
	// without saying so.
	Provider string `env:"AI_PROVIDER" required:"true"`
	// BaseURL, APIKey and Model address the OpenAI-compatible provider.
	// An empty key sends no Authorization header (Ollama).
	BaseURL string `env:"FINDME_AI_BASE_URL" default:"http://localhost:11434/v1"`
	APIKey  string `env:"FINDME_AI_API_KEY"`
	Model   string `env:"FINDME_AI_MODEL"`
	// RecommendMaxJobs caps the active jobs scored per recommendation
	// regeneration (ADR-0025 §1).
	RecommendMaxJobs int `env:"FINDME_AI_RECOMMEND_MAX_JOBS" default:"2000"`
	// AssessmentTimeLimitMinutes is the length of an assessment session and
	// AssessmentPassScore the lowest passing score (ADR-0026 §2, §4).
	AssessmentTimeLimitMinutes int `env:"FINDME_AI_ASSESSMENT_TIME_LIMIT_MINUTES" default:"15"`
	AssessmentPassScore        int `env:"FINDME_AI_ASSESSMENT_PASS_SCORE" default:"70"`
	// Timeout bounds one provider attempt; MaxOutputTokens caps the answer.
	Timeout         time.Duration `env:"FINDME_AI_TIMEOUT" default:"30s"`
	MaxOutputTokens int           `env:"FINDME_AI_MAX_OUTPUT_TOKENS" default:"2000"`
}

// Providers.
const (
	ProviderStub   = "stub"
	ProviderOpenAI = "openai"
)

// Load reads and validates the configuration.
func Load() (Config, error) {
	var c Config
	if err := kitconfig.Load(&c); err != nil {
		return c, err
	}
	switch c.Provider {
	case ProviderStub:
	case ProviderOpenAI:
		if c.Model == "" || c.BaseURL == "" {
			return c, fmt.Errorf("config: AI_PROVIDER=openai needs FINDME_AI_BASE_URL and FINDME_AI_MODEL")
		}
	default:
		return c, fmt.Errorf("config: AI_PROVIDER must be stub or openai, got %q", c.Provider)
	}
	if c.Timeout <= 0 || c.MaxOutputTokens <= 0 {
		return c, fmt.Errorf("config: FINDME_AI_TIMEOUT and FINDME_AI_MAX_OUTPUT_TOKENS must be positive")
	}
	if c.RecommendMaxJobs < 1 || c.RecommendMaxJobs > 20000 {
		return c, fmt.Errorf("config: FINDME_AI_RECOMMEND_MAX_JOBS must be between 1 and 20000")
	}
	if c.AssessmentTimeLimitMinutes < 1 || c.AssessmentTimeLimitMinutes > 180 {
		return c, fmt.Errorf("config: FINDME_AI_ASSESSMENT_TIME_LIMIT_MINUTES must be between 1 and 180")
	}
	if c.AssessmentPassScore < 1 || c.AssessmentPassScore > 100 {
		return c, fmt.Errorf("config: FINDME_AI_ASSESSMENT_PASS_SCORE must be between 1 and 100")
	}
	return c, nil
}

// LoadDatabaseURL reads only the DSN, for migrate and seed: the one-shot
// migrate container gets no other settings.
func LoadDatabaseURL() (string, error) {
	var c struct {
		DatabaseURL string `env:"FINDME_AI_DATABASE_URL" required:"true"`
	}
	err := kitconfig.Load(&c)
	return c.DatabaseURL, err
}

// LoadHTTPPort reads only the HTTP port, for healthcheck.
func LoadHTTPPort() (int, error) {
	var c struct {
		HTTPPort int `env:"FINDME_AI_HTTP_PORT" default:"8006"`
	}
	err := kitconfig.Load(&c)
	return c.HTTPPort, err
}
