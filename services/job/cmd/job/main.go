// Command job runs the FINDME Job service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Job.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/notification"
	paymentadapter "github.com/Skirja/findme-jobfinding/services/job/internal/adapter/payment"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	s3adapter "github.com/Skirja/findme-jobfinding/services/job/internal/adapter/s3"
	useradapter "github.com/Skirja/findme-jobfinding/services/job/internal/adapter/user"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/config"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/events"
	grpctransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/grpc"
	httptransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/job/migrations"
	"github.com/Skirja/findme-jobfinding/services/job/seeds"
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
	c := natsx.StreamConfig("FINDME_JOB", "findme.job.>", "findme.application.>", "findme.organization.>")
	return &c
}

// grpcAllowlist maps each provided RPC to the services allowed to call it
// (TDD §4.2). Slices add entries when they implement an RPC.
var grpcAllowlist = grpctransport.Allowlist

// startConsumer starts c, retrying with backoff while the producer has not
// created its stream yet (TDD §4.3: the producer creates it at startup) or
// JetStream does not answer, so Job's start does not depend on Payment's.
// Any other error stops the service so it is noticed.
func startConsumer(ctx context.Context, c *natsx.Consumer, logger *slog.Logger) error {
	delay := time.Second
	for {
		err := c.Start(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if !errors.Is(err, jetstream.ErrStreamNotFound) && !errors.Is(err, nats.ErrNoResponders) &&
			!errors.Is(err, nats.ErrTimeout) && !errors.Is(err, context.DeadlineExceeded) {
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

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	callers, err := kitconfig.ParseCallerTokens(cfg.GRPCCallerTokens)
	if err != nil {
		return err
	}
	objects := s3adapter.Objects{Client: s3x.New(s3x.Config{
		Endpoint: cfg.S3Endpoint, PublicEndpoint: cfg.S3PublicEndpoint, Region: cfg.S3Region,
		AccessKeyID: cfg.S3AccessKeyID, SecretAccessKey: cfg.S3SecretAccessKey,
	})}
	conn, err := grpcx.Dial(cfg.NotificationGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return fmt.Errorf("notification grpc: %w", err)
	}
	defer func() { _ = conn.Close() }()
	mailer := notification.Mailer{Client: notificationv1.NewEmailServiceClient(conn)}
	paymentConn, err := grpcx.Dial(cfg.PaymentGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return fmt.Errorf("payment grpc: %w", err)
	}
	defer func() { _ = paymentConn.Close() }()
	userConn, err := grpcx.Dial(cfg.UserGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return fmt.Errorf("user grpc: %w", err)
	}
	defer func() { _ = userConn.Close() }()
	orgCfg := organization.DefaultConfig()
	orgCfg.WebOrigin = cfg.WebOrigin
	var (
		once    sync.Once
		svc     *organization.Service
		jobsSvc *jobs.Service
	)
	// build creates the use cases once, so HTTP, gRPC and the consumers
	// share them.
	build := func(d *service.Deps) (*organization.Service, *jobs.Service) {
		once.Do(func() {
			svc = organization.New(orgCfg, organization.Deps{
				Store: postgres.NewStore(d.Pool), Objects: objects, Tickets: uploadticket.Redis[organization.Ticket]{Client: d.Redis, Prefix: "job:upload:", NotFound: domain.ErrUploadNotFound},
				Mailer: mailer, Logger: d.Logger,
			})
			jobsSvc = jobs.New(jobs.DefaultConfig(), jobs.Deps{
				Store:        postgres.NewJobStore(d.Pool),
				Entitlements: paymentadapter.Entitlements{Client: paymentv1.NewEntitlementServiceClient(paymentConn)},
				Skills:       useradapter.Skills{Client: userv1.NewProfileServiceClient(userConn)},
				Logger:       d.Logger,
			})
		})
		return svc, jobsSvc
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
			org, js := build(d)
			return httptransport.Mount(api, httptransport.Options{
				Service:  org,
				Jobs:     js,
				Verifier: authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:  ratelimit.NewRedis(d.Redis, "job"),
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
		GRPC: &service.GRPCSpec{Port: cfg.GRPCPort, CallerTokens: callers, Allowlist: grpcAllowlist},
		Setup: func(_ context.Context, d *service.Deps) error {
			org, js := build(d)
			jobv1.RegisterOrganizationServiceServer(d.GRPC, grpctransport.NewOrganizationServer(org))
			jobv1.RegisterJobServiceServer(d.GRPC, grpctransport.NewJobServer(js))
			consumer, err := natsx.NewConsumer(d.JS, eventstransport.PlanConsumer, pgtx.Pool{DB: d.Pool}, d.Events, eventstransport.PlanHandler(js), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return startConsumer(ctx, consumer, d.Logger) })
			d.Group.Go(js.RunExpiry)
			return nil
		},
	})
}
