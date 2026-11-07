// Command payment runs the FINDME Payment service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/config"
	httptransport "github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/payment/migrations"
	"github.com/Skirja/findme-jobfinding/services/payment/seeds"
)

func main() {
	os.Exit(app().Main(os.Args[1:]))
}

func app() service.App {
	return service.App{
		Name:       config.Name,
		Schema:     config.Schema,
		Migrations: migrations.FS,
		Seeds:      seeds.FS,
		DatabaseURL: func() (string, error) {
			cfg, err := config.Load()
			return cfg.DatabaseURL, err
		},
		HTTPPort: func() (int, error) {
			cfg, err := config.Load()
			return cfg.HTTPPort, err
		},
		Serve: serve,
	}
}

// processedRetention is how long processed_events rows are kept (ERD §15.3).
const processedRetention = 30 * 24 * time.Hour

// grpcAllowlist maps each provided RPC to the services allowed to call it
// (TDD §4.2). Slices add entries when they implement an RPC.
var grpcAllowlist = grpcx.Allowlist{}

// provisionStreams creates the streams this service owns, idempotently
// (TDD §4.3): its own event stream if it produces events, and the shared
// dead-letter stream if it consumes them.
func provisionStreams(ctx context.Context, js jetstream.JetStream) error {
	if err := natsx.EnsureStream(ctx, js, natsx.StreamConfig("FINDME_PAYMENT", "findme.payment.>", "findme.subscription.>")); err != nil {
		return err
	}
	if err := natsx.EnsureStream(ctx, js, natsx.DLQStreamConfig()); err != nil {
		return err
	}
	return nil
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	logger := kitlog.New(os.Stdout, kitlog.Options{Service: config.Name, Level: cfg.LogLevel})
	slog.SetDefault(logger)

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer pool.Close()

	redisOpts, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("redis url: %w", err)
	}
	rdb := redis.NewClient(redisOpts)
	defer func() { _ = rdb.Close() }()

	checks := []httpx.Check{
		{Name: "postgres", Probe: pool.Ping},
		{Name: "redis", Probe: func(ctx context.Context) error { return rdb.Ping(ctx).Err() }},
	}

	nc, js, err := natsx.Connect(natsx.Options{URL: cfg.NATSURL, User: config.Name, Password: cfg.NATSPassword, Name: "findme-" + config.Name})
	if err != nil {
		return err
	}
	defer nc.Close()
	checks = append(checks, httpx.Check{Name: "nats", Probe: natsx.Ping(nc)})
	if err := provisionStreams(ctx, js); err != nil {
		return err
	}

	events := postgres.NewEventStore(pool)

	handler, err := newHandler(logger, checks)
	if err != nil {
		return err
	}

	g := service.NewGroup(ctx)
	g.Go(service.HTTP(cfg.HTTPPort, handler, logger))

	callers, err := kitconfig.ParseCallerTokens(cfg.GRPCCallerTokens)
	if err != nil {
		return err
	}
	grpcServer := grpcx.NewServer(grpcx.ServerConfig{
		CallerTokens: callers,
		Allowlist:    grpcAllowlist,
		Logger:       logger,
		Exempt:       []string{healthpb.Health_Check_FullMethodName},
	})
	healthpb.RegisterHealthServer(grpcServer, health.NewServer())
	g.Go(service.GRPC(cfg.GRPCPort, grpcServer, logger))

	dispatcher := outbox.NewDispatcher(pgtx.Pool{DB: pool}, events, natsx.Publisher{JS: js}, logger, outbox.DispatcherConfig{})
	g.Go(func(ctx context.Context) error { dispatcher.Run(ctx); return nil })

	g.Go(service.Every(time.Hour, logger, "processed-events-retention", func(ctx context.Context) error {
		_, err := events.DeleteProcessedBefore(ctx, time.Now().Add(-processedRetention))
		return err
	}))

	logger.InfoContext(ctx, "service started")
	return g.Wait()
}

// newHandler builds the HTTP stack: base middleware, health endpoints and
// the OpenAPI-validated strict server under /api/v1.
func newHandler(logger *slog.Logger, checks []httpx.Check) (*chi.Mux, error) {
	spec, err := gen.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("openapi spec: %w", err)
	}
	validate, err := httpx.OpenAPIValidator(spec)
	if err != nil {
		return nil, err
	}
	r := httpx.NewRouter(logger)
	httpx.MountHealth(r, 2*time.Second, checks...)
	api := r.With(httpx.BodyLimit(1<<20), validate)
	strict := gen.NewStrictHandlerWithOptions(&httptransport.Server{}, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
	})
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       api,
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	return r, nil
}
