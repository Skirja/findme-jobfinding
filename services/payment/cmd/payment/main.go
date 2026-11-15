// Command payment runs the FINDME Payment service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Payment.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	jobadapter "github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/stub"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/adapter/xendit"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/config"
	grpctransport "github.com/Skirja/findme-jobfinding/services/payment/internal/transport/grpc"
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
	c := natsx.StreamConfig("FINDME_PAYMENT", "findme.payment.>", "findme.subscription.>")
	return &c
}

// grpcAllowlist maps each provided RPC to the services allowed to call it
// (TDD §4.2). Slices add entries when they implement an RPC.
var grpcAllowlist = grpctransport.Allowlist

// Scheduler intervals: orphaned reservations are expired every minute; the
// daily pass (reminders, expiry, housekeeping) is idempotent and runs hourly
// so a restart never skips a day.
const (
	reservationInterval = time.Minute
	dailyInterval       = time.Hour
)

// provider is the stub for local work and tests, else Xendit (ADR-0015).
func provider(cfg config.Config) billing.Provider {
	if cfg.Provider == config.ProviderXendit {
		return &xendit.Client{
			BaseURL: cfg.XenditBaseURL, SecretKey: cfg.XenditSecretKey, ChannelCode: cfg.XenditChannelCode,
			HTTP: &http.Client{Timeout: 30 * time.Second},
		}
	}
	return stub.Provider{}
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
	conn, err := grpcx.Dial(cfg.JobGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return fmt.Errorf("job grpc: %w", err)
	}
	defer func() { _ = conn.Close() }()
	orgs := jobadapter.Organizations{Client: jobv1.NewOrganizationServiceClient(conn)}
	bcfg := billing.DefaultConfig()
	bcfg.WebOrigin = cfg.WebOrigin
	bcfg.PostCreditPriceIDR = cfg.PostCreditPriceIDR
	var (
		once sync.Once
		svc  *billing.Service
	)
	// build creates the use cases once, so HTTP, gRPC and the schedulers
	// share them.
	build := func(d *service.Deps) *billing.Service {
		once.Do(func() {
			svc = billing.New(bcfg, billing.Deps{
				Store: postgres.NewStore(d.Pool), Provider: provider(cfg), Organizations: orgs,
				Clock: time.Now, Logger: d.Logger,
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
				Service:       build(d),
				Verifier:      authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:       ratelimit.NewRedis(d.Redis, config.Name),
				Logger:        d.Logger,
				CallbackToken: cfg.CallbackToken,
			})
		},
		Events: func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
		NATS: &service.NATSSpec{
			URL:      cfg.NATSURL,
			Password: cfg.NATSPassword,
			Stream:   streamConfig(),
			Consumes: true,
		},
		GRPC: &service.GRPCSpec{Port: cfg.GRPCPort, CallerTokens: callers, Allowlist: grpcAllowlist},
		Setup: func(_ context.Context, d *service.Deps) error {
			s := build(d)
			paymentv1.RegisterEntitlementServiceServer(d.GRPC, grpctransport.NewEntitlementServer(s))
			paymentv1.RegisterPaymentAdminServiceServer(d.GRPC, grpctransport.NewAdminServer(admin.New(admin.Deps{
				Store: postgres.NewAdminStore(d.Pool), Organizations: orgs, Clock: time.Now, Logger: d.Logger,
			})))
			d.Group.Go(service.Every(reservationInterval, d.Logger, "reservation-expiry", func(ctx context.Context) error {
				_, err := s.ExpireReservations(ctx)
				return err
			}))
			d.Group.Go(func(ctx context.Context) error {
				// Run the daily pass once at start, then on the interval.
				if err := s.RunDaily(ctx); err != nil {
					d.Logger.ErrorContext(ctx, "periodic task failed", "task", "billing-daily", "error", err.Error())
				}
				return service.Every(dailyInterval, d.Logger, "billing-daily", s.RunDaily)(ctx)
			})
			return nil
		},
	})
}
