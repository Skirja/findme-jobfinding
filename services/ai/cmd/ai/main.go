// Command ai runs the FINDME AI service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to AI.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	jobadapter "github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/llm"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/logo"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/resumefile"
	useradapter "github.com/Skirja/findme-jobfinding/services/ai/internal/adapter/user"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/assessment"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/jobdesc"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/config"
	eventstransport "github.com/Skirja/findme-jobfinding/services/ai/internal/transport/events"
	httptransport "github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/ai/migrations"
	"github.com/Skirja/findme-jobfinding/services/ai/seeds"
)

func main() {
	os.Exit(app().Main(os.Args[1:]))
}

func app() service.App {
	return service.App{
		Name:        config.Name,
		Schema:      config.Schema,
		Migrations:  migrations.FS,
		Seeds:       seeds.FS,
		DatabaseURL: config.LoadDatabaseURL,
		HTTPPort:    config.LoadHTTPPort,
		Serve:       serve,
	}
}

// streamConfig is the event stream this service owns (TDD §4.3). Its
// subjects must not overlap any other service's stream.
func streamConfig() *jetstream.StreamConfig {
	c := natsx.StreamConfig("FINDME_AI", "findme.resume.>", "findme.skill.>")
	return &c
}

// Timings (ADR-0024 §2, ERD §15).
const (
	llmCacheTTL       = 24 * time.Hour
	retentionInterval = time.Hour
	// dismissedPurgeInterval spaces the Job checks of old dismissals.
	dismissedPurgeInterval = 24 * time.Hour
	rawRetention           = 90 * 24 * time.Hour
	// verificationInterval spaces the retries of pending badge
	// verifications (ADR-0026 §6).
	verificationInterval = time.Minute
)

// provider builds the configured LLM provider.
func provider(cfg config.Config) (llm.Provider, string) {
	if cfg.Provider == config.ProviderOpenAI {
		return &llm.OpenAI{
			BaseURL: cfg.BaseURL, APIKey: cfg.APIKey, Model: cfg.Model, Timeout: cfg.Timeout,
			MaxTokens: cfg.MaxOutputTokens, Attempts: 3, Backoff: []time.Duration{500 * time.Millisecond, time.Second},
			HTTP: &http.Client{},
		}, "openai:" + cfg.BaseURL + ":" + cfg.Model
	}
	return llm.Stub{}, "stub"
}

// runRetention clears raw LLM answers and deletes recommendations older
// than 90 days, at start and hourly (ERD §15.3).
func runRetention(ctx context.Context, store *postgres.Store, recs *recommend.Service, logger *slog.Logger) error {
	t := time.NewTicker(retentionInterval)
	defer t.Stop()
	var lastDismissedPurge time.Time
	for {
		before := time.Now().Add(-rawRetention)
		if n, err := store.PurgeRawResponses(ctx, before); err != nil && ctx.Err() == nil {
			logger.WarnContext(ctx, "ai raw response purge failed", "error", err.Error())
		} else if n > 0 {
			logger.InfoContext(ctx, "ai raw responses purged", "rows", n)
		}
		if n, err := store.PurgeRecommendations(ctx, before); err != nil && ctx.Err() == nil {
			logger.WarnContext(ctx, "ai recommendation purge failed", "error", err.Error())
		} else if n > 0 {
			logger.InfoContext(ctx, "ai recommendations purged", "rows", n)
		}
		// Dismissals of still-active jobs are kept and checked again, so this
		// costs Job calls per old dismissal: once a day is enough.
		if time.Since(lastDismissedPurge) >= dismissedPurgeInterval {
			if n, err := recs.PurgeDismissed(ctx, before); err != nil && ctx.Err() == nil {
				logger.WarnContext(ctx, "ai dismissed recommendation purge failed", "error", err.Error())
			} else {
				lastDismissedPurge = time.Now()
				if n > 0 {
					logger.InfoContext(ctx, "ai dismissed recommendations of closed jobs purged", "rows", n)
				}
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// runVerificationRetry retries the pending badge verifications every
// minute (ADR-0026 §6).
func runVerificationRetry(ctx context.Context, svc *assessment.Service, logger *slog.Logger) error {
	t := time.NewTicker(verificationInterval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
		if n, err := svc.RetryVerifications(ctx); err != nil && ctx.Err() == nil {
			logger.WarnContext(ctx, "ai badge verification retry failed", "error", err.Error())
		} else if n > 0 {
			logger.InfoContext(ctx, "ai badge verifications settled", "badges", n)
		}
	}
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	userConn, err := grpcx.Dial(cfg.UserGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = userConn.Close() }()
	// Connect now rather than on the first RPC, so the first analysis after
	// a start does not spend its 2 s deadline on the dial.
	userConn.Connect()
	jobConn, err := grpcx.Dial(cfg.JobGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = jobConn.Close() }()
	jobConn.Connect()
	users := useradapter.Client{Profile: userv1.NewProfileServiceClient(userConn)}
	jobs := jobadapter.Client{Jobs: jobv1.NewJobServiceClient(jobConn), Orgs: jobv1.NewOrganizationServiceClient(jobConn)}
	logos := logo.Presigner{Client: s3x.New(s3x.Config{
		Endpoint: cfg.S3Endpoint, PublicEndpoint: cfg.S3PublicEndpoint, Region: cfg.S3Region,
		AccessKeyID: cfg.S3AccessKeyID, SecretAccessKey: cfg.S3SecretAccessKey,
	})}
	prov, provID := provider(cfg)
	var (
		once     sync.Once
		store    *postgres.Store
		resumes  *resume.Service
		careers  *career.Service
		recs     *recommend.Service
		assess   *assessment.Service
		jobdescs *jobdesc.Service
	)
	build := func(d *service.Deps) {
		once.Do(func() {
			store = postgres.NewStore(d.Pool)
			gen := &llm.Generator{Provider: prov, Cache: llm.RedisCache{Client: d.Redis}, ID: provID, TTL: llmCacheTTL, Logger: d.Logger}
			resumes = resume.New(resume.DefaultConfig(), resume.Deps{
				Resumes: users, Files: resumefile.Downloader{}, Extractor: resumefile.Extractor{}, Profiles: users,
				LLM: gen, Store: store, Logger: d.Logger,
			})
			profiles := useradapter.RecommendProfiles{Client: users}
			careers = career.New(career.Deps{
				Profiles: useradapter.CareerProfiles{Client: users}, LLM: gen, Store: store, Logger: d.Logger,
				Jobs: jobadapter.CareerJobs{Client: jobs}, Skills: profiles, Campuses: profiles,
			})
			recs = recommend.New(recommend.Deps{
				Profiles: profiles, Jobs: jobs, Skills: profiles, Logos: logos, LLM: gen, Store: store, Logger: d.Logger,
				MaxJobs: cfg.RecommendMaxJobs,
				// Background regenerations stop with the service.
				Async: func(f func(context.Context)) {
					d.Group.Go(func(ctx context.Context) error { f(ctx); return nil })
				},
			})
			jobdescs = jobdesc.New(jobdesc.Deps{LLM: gen})
			assessUsers := useradapter.AssessmentUsers{Client: users}
			assess = assessment.New(assessment.Config{
				TimeLimitMinutes: cfg.AssessmentTimeLimitMinutes, PassScore: cfg.AssessmentPassScore,
			}, assessment.Deps{
				Profiles: assessUsers, Skills: assessUsers, Verifier: assessUsers, LLM: gen, Store: store, Logger: d.Logger,
			})
		})
	}
	return service.Run(ctx, service.Spec{
		Name:        config.Name,
		LogLevel:    cfg.LogLevel,
		HTTPPort:    cfg.HTTPPort,
		DatabaseURL: cfg.DatabaseURL,
		RedisURL:    cfg.RedisURL,
		OpenAPI:     gen.GetSpec,
		MountAPI: func(api chi.Router, d *service.Deps) error {
			build(d)
			marks := authjwt.RedisRevocations{Client: d.Redis}
			return httptransport.Mount(api, httptransport.Options{
				Resume: resumes, Career: careers, Recommend: recs, Assessment: assess, JobDesc: jobdescs,
				Verifier: authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:  ratelimit.NewRedis(d.Redis, config.Name),
				Logger:   d.Logger,
			})
		},
		Events: func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
		NATS: &service.NATSSpec{
			URL:      cfg.NATSURL,
			Password: cfg.NATSPassword,
			Stream:   streamConfig(),
			Consumes: true,
		},
		Setup: func(_ context.Context, d *service.Deps) error {
			build(d)
			consumer, err := natsx.NewConsumer(d.JS, eventstransport.UserDeletedConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.UserDeletedHandler(store), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return consumer.StartWithRetry(ctx, d.Logger) })
			posted, err := natsx.NewConsumer(d.JS, eventstransport.JobPostedConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.JobPostedHandler(store), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return posted.StartWithRetry(ctx, d.Logger) })
			d.Group.Go(func(ctx context.Context) error { return runRetention(ctx, store, recs, d.Logger) })
			d.Group.Go(func(ctx context.Context) error { return runVerificationRetry(ctx, assess, d.Logger) })
			return nil
		},
	})
}
