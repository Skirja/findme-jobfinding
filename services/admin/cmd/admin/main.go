// Command admin runs the FINDME Admin service.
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
	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/config"
	httptransport "github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/admin/migrations"
	"github.com/Skirja/findme-jobfinding/services/admin/seeds"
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

	handler, err := newHandler(logger, checks)
	if err != nil {
		return err
	}

	g := service.NewGroup(ctx)
	g.Go(service.HTTP(cfg.HTTPPort, handler, logger))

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
