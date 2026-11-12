// Command user runs the FINDME User service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to User.
package main

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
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

	jobadapter "github.com/Skirja/findme-jobfinding/services/user/internal/adapter/job"
	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/parser"
	"github.com/Skirja/findme-jobfinding/services/user/internal/adapter/postgres"
	s3adapter "github.com/Skirja/findme-jobfinding/services/user/internal/adapter/s3"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/config"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/events"
	grpctransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/grpc"
	httptransport "github.com/Skirja/findme-jobfinding/services/user/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/user/migrations"
	"github.com/Skirja/findme-jobfinding/services/user/seeds"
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
	c := natsx.StreamConfig("FINDME_USER", "findme.user.skill_profile_updated.v1", "findme.user.talent_profile_updated.v1")
	return &c
}

// grpcAllowlist maps each provided RPC to the services allowed to call it
// (TDD §4.2). Slices add entries when they implement an RPC.
var grpcAllowlist = grpctransport.Allowlist

// parseInterval is how often the resume parse worker looks for pending
// resumes it was not kicked for (another replica, an expired lease).
const parseInterval = 30 * time.Second

// evidenceSweepInterval is how often affiliation evidence past its
// retention is removed (ERD §15.3).
const evidenceSweepInterval = time.Hour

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
	jobConn, err := grpcx.Dial(cfg.JobGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = jobConn.Close() }()
	campuses := jobadapter.Campuses{Client: jobv1.NewOrganizationServiceClient(jobConn)}
	kicker := profile.NewKicker()
	var (
		once  sync.Once
		svc   *profile.Service
		store *postgres.Store
	)
	build := func(d *service.Deps) *profile.Service {
		once.Do(func() {
			store = postgres.NewStore(d.Pool)
			svc = profile.New(profile.DefaultConfig(), profile.Deps{
				Store: store, Objects: objects, Tickets: uploadticket.Redis[profile.Ticket]{Client: d.Redis, Prefix: "user:upload:", NotFound: domain.ErrUploadNotFound}, Parser: parser.New(),
				Campuses: campuses, Logger: d.Logger, Kick: kicker.Kick,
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
				Limiter:  ratelimit.NewRedis(d.Redis, "user"),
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
			s := build(d)
			userv1.RegisterProfileServiceServer(d.GRPC, grpctransport.NewServer(s))
			c, err := natsx.NewConsumer(d.JS, eventstransport.UserRegisteredConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.UserRegisteredHandler(s, store), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(c.Start)
			d.Group.Go(func(ctx context.Context) error { return profile.RunParser(ctx, s, kicker, parseInterval) })
			d.Group.Go(func(ctx context.Context) error { return profile.RunEvidenceSweep(ctx, s, evidenceSweepInterval) })
			return nil
		},
	})
}
