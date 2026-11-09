// Command notification runs the FINDME Notification service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Notification.
package main

import (
	"context"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres"
	notifredis "github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/smtp"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/config"
	grpctransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/grpc"
	httptransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/notification/migrations"
	"github.com/Skirja/findme-jobfinding/services/notification/seeds"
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

// grpcAllowlist maps each provided RPC to the services allowed to call it
// (TDD §4.2). Slices add entries when they implement an RPC.
var grpcAllowlist = grpctransport.Allowlist

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	callers, err := kitconfig.ParseCallerTokens(cfg.GRPCCallerTokens)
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
			Consumes: true,
		},
		GRPC: &service.GRPCSpec{Port: cfg.GRPCPort, CallerTokens: callers, Allowlist: grpcAllowlist},
		Setup: func(_ context.Context, d *service.Deps) error {
			notificationv1.RegisterEmailServiceServer(d.GRPC, grpctransport.NewEmailServer(
				smtp.Sender{Host: cfg.SMTPHost, Port: cfg.SMTPPort},
				notifredis.Idempotency{Client: d.Redis}, cfg.EmailFrom, d.Logger))
			return nil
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
