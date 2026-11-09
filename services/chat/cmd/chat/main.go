// Command chat runs the FINDME Chat service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Chat.
package main

import (
	"context"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/config"
	httptransport "github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/chat/migrations"
	"github.com/Skirja/findme-jobfinding/services/chat/seeds"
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
	c := natsx.StreamConfig("FINDME_CHAT", "findme.message.>")
	return &c
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	return service.Run(ctx, service.Spec{
		Name:        config.Name,
		LogLevel:    cfg.LogLevel,
		HTTPPort:    cfg.HTTPPort,
		DatabaseURL: cfg.DatabaseURL,
		RedisURL:    cfg.RedisURL,
		OpenAPI:     gen.GetSpec,
		MountAPI:    mountAPI,
		Events:      func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
		NATS: &service.NATSSpec{
			URL:      cfg.NATSURL,
			Password: cfg.NATSPassword,
			Stream:   streamConfig(),
			Consumes: true,
		},
	})
}

// mountAPI registers the generated strict server under /api/v1.
func mountAPI(api chi.Router, _ *service.Deps) error {
	strict := gen.NewStrictHandlerWithOptions(&httptransport.Server{}, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  httpx.RequestErrorHandler,
		ResponseErrorHandlerFunc: httpx.ResponseErrorHandler,
	})
	gen.HandlerWithOptions(strict, gen.ChiServerOptions{
		BaseURL:          "/api/v1",
		BaseRouter:       api,
		ErrorHandlerFunc: httpx.RequestErrorHandler,
	})
	return nil
}
