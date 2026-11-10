// Command notification runs the FINDME Notification service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Notification.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/brevo"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/postgres"
	notifredis "github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/smtp"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/config"
	eventstransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/events"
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

// Background intervals: the email worker polls the queue (a fresh event
// email leaves within this delay) and the retention purge runs hourly.
const (
	emailInterval     = 5 * time.Second
	retentionInterval = time.Hour
)

// sender is Brevo when an API key is configured and SMTP (Mailpit) otherwise.
func sender(cfg config.Config) mail.Sender {
	if cfg.BrevoAPIKey != "" {
		return brevo.Sender{BaseURL: cfg.BrevoBaseURL, APIKey: cfg.BrevoAPIKey}
	}
	return smtp.Sender{Host: cfg.SMTPHost, Port: cfg.SMTPPort}
}

// startConsumer starts c, retrying with backoff while the producer has not
// created its stream yet (TDD §4.3: the producer creates it at startup) or
// JetStream does not answer. Notification consumes the streams of Auth and
// Job, so its start must not depend on theirs. Any other error (a missing
// permission, a bad configuration) stops the service so it is noticed.
func startConsumer(ctx context.Context, c *natsx.Consumer, logger *slog.Logger) error {
	delay := time.Second
	for {
		err := c.Start(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			// Shutting down: the start failed because of it.
			return ctx.Err()
		}
		if !transientStartError(err) {
			return err
		}
		logger.WarnContext(ctx, "consumer not started; retrying", "error", err.Error(), "retry_in", delay.String())
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(delay*2, 30*time.Second)
	}
}

// transientStartError reports whether a consumer start may succeed later.
func transientStartError(err error) bool {
	return errors.Is(err, jetstream.ErrStreamNotFound) || errors.Is(err, nats.ErrNoResponders) ||
		errors.Is(err, nats.ErrTimeout) || errors.Is(err, context.DeadlineExceeded)
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	callers, err := kitconfig.ParseCallerTokens(cfg.GRPCCallerTokens)
	if err != nil {
		return err
	}
	mailer := sender(cfg)
	var (
		once  sync.Once
		svc   *notify.Service
		store *postgres.Store
	)
	build := func(d *service.Deps) *notify.Service {
		once.Do(func() {
			store = postgres.NewStore(d.Pool)
			svc = notify.New(notify.Config{WebOrigin: cfg.WebOrigin, From: cfg.EmailFrom}, notify.Deps{
				Store: store, Mailer: mailer, Clock: time.Now, Logger: d.Logger,
			})
		})
		return svc
	}
	return service.Run(ctx, service.Spec{
		Name:        config.Name,
		LogLevel:    cfg.LogLevel,
		HTTPPort:    cfg.HTTPPort,
		DatabaseURL: cfg.DatabaseURL,
		RedisURL:    cfg.RedisURL,
		OpenAPI:     gen.GetSpec,
		MountAPI: func(api chi.Router, d *service.Deps) error {
			marks := authjwt.RedisRevocations{Client: d.Redis}
			return httptransport.Mount(api, httptransport.Options{
				Service:  build(d),
				Verifier: authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:  ratelimit.NewRedis(d.Redis, config.Name),
				Logger:   d.Logger,
			})
		},
		Events: func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
		NATS: &service.NATSSpec{
			URL:      cfg.NATSURL,
			Password: cfg.NATSPassword,
			Consumes: true,
		},
		GRPC: &service.GRPCSpec{Port: cfg.GRPCPort, CallerTokens: callers, Allowlist: grpcAllowlist},
		Setup: func(_ context.Context, d *service.Deps) error {
			s := build(d)
			notificationv1.RegisterEmailServiceServer(d.GRPC, grpctransport.NewEmailServer(
				mailer, notifredis.Idempotency{Client: d.Redis}, s, cfg.EmailFrom, d.Logger))
			for _, c := range []struct {
				cfg natsx.ConsumerConfig
				h   natsx.Handler
			}{
				{eventstransport.ContactsConsumer, eventstransport.ContactsHandler(s, store)},
				{eventstransport.OrganizationVerificationConsumer, eventstransport.OrganizationVerificationHandler(s, store)},
				{eventstransport.PaymentConsumer, eventstransport.PaymentHandler(s, store)},
			} {
				consumer, err := natsx.NewConsumer(d.JS, c.cfg, pgtx.Pool{DB: d.Pool}, d.Events, c.h, d.Logger)
				if err != nil {
					return err
				}
				d.Group.Go(func(ctx context.Context) error { return startConsumer(ctx, consumer, d.Logger) })
			}
			d.Group.Go(func(ctx context.Context) error { return notify.RunEmailWorker(ctx, s, emailInterval) })
			d.Group.Go(func(ctx context.Context) error { return notify.RunRetention(ctx, s, retentionInterval) })
			return nil
		},
	})
}
