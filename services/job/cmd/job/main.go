// Command job runs the FINDME Job service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Job.
package main

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/valkey"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/campus"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/reviews"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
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
		appsSvc *applications.Service
		savedSv *saved.Service
		campusS *campus.Service
		talentS *talent.Service
		reviewS *reviews.Service
	)
	audience := useradapter.CampusAudience{Client: userv1.NewProfileServiceClient(userConn)}
	skills := useradapter.Skills{Client: userv1.NewProfileServiceClient(userConn)}
	// build creates the use cases once, so HTTP, gRPC and the consumers
	// share them.
	build := func(d *service.Deps) (*organization.Service, *jobs.Service, *applications.Service, *saved.Service) {
		once.Do(func() {
			svc = organization.New(orgCfg, organization.Deps{
				Store: postgres.NewStore(d.Pool), Objects: objects, Tickets: uploadticket.Redis[organization.Ticket]{Client: d.Redis, Prefix: "job:upload:", NotFound: domain.ErrUploadNotFound},
				Mailer: mailer, Logger: d.Logger,
			})
			jobStore := postgres.NewJobStore(d.Pool)
			jobsSvc = jobs.New(jobs.DefaultConfig(), jobs.Deps{
				Store:        jobStore,
				Search:       valkey.SearchCache{SearchStore: jobStore, Client: d.Redis, TTL: valkey.SearchCacheTTL, Logger: d.Logger},
				Views:        valkey.SearchViews{Client: d.Redis},
				Logos:        s3adapter.SearchLogos{Objects: objects},
				Entitlements: paymentadapter.Entitlements{Client: paymentv1.NewEntitlementServiceClient(paymentConn)},
				Skills:       skills,
				Audience:     audience,
				Logger:       d.Logger,
			})
			userClient := useradapter.Applications{Client: userv1.NewProfileServiceClient(userConn)}
			snapshots := s3adapter.Snapshots{Client: objects.Client}
			appsSvc = applications.New(applications.DefaultConfig(), applications.Deps{
				Store: postgres.NewApplicationStore(d.Pool), Resumes: userClient, Profiles: userClient, Skills: skills,
				Files: snapshots, Media: snapshots,
				Plans:  paymentadapter.Entitlements{Client: paymentv1.NewEntitlementServiceClient(paymentConn)},
				Campus: audience,
				Logger: d.Logger,
			})
			savedSv = saved.New(saved.DefaultConfig(), saved.Deps{
				Store: postgres.NewSavedStore(d.Pool), Logos: s3adapter.SearchLogos{Objects: objects}, Campus: audience, Logger: d.Logger,
			})
			talentS = talent.New(talent.DefaultConfig(), talent.Deps{
				Store: postgres.NewTalentStore(d.Pool), Profiles: useradapter.TalentProfiles{Client: userv1.NewProfileServiceClient(userConn)},
				Plans:  paymentadapter.TalentPlans{Client: paymentv1.NewEntitlementServiceClient(paymentConn)},
				Campus: audience, Media: snapshots, Logger: d.Logger,
			})
			reviewS = reviews.New(reviews.Deps{Store: postgres.NewReviewStore(d.Pool)})
			campusS = campus.New(campus.Deps{
				Store: postgres.NewCampusStore(d.Pool), Students: audience, Logos: s3adapter.SearchLogos{Objects: objects}, Logger: d.Logger,
			})
		})
		return svc, jobsSvc, appsSvc, savedSv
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
			org, js, apps, sv := build(d)
			return httptransport.Mount(api, httptransport.Options{
				Service:      org,
				Jobs:         js,
				Applications: apps,
				Saved:        sv,
				Campus:       campusS,
				Talent:       talentS,
				Reviews:      reviewS,
				Verifier:     authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:      ratelimit.NewRedis(d.Redis, "job"),
				Logger:       d.Logger,
				WebOrigin:    cfg.WebOrigin,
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
			org, js, apps, sv := build(d)
			adminSvc := admin.New(admin.Deps{Store: postgres.NewAdminStore(d.Pool), Media: objects})
			jobv1.RegisterOrganizationServiceServer(d.GRPC, grpctransport.NewAdminOrganizationServer(org, adminSvc))
			jobv1.RegisterJobModerationServiceServer(d.GRPC, grpctransport.NewJobModerationServer(adminSvc))
			jobv1.RegisterJobServiceServer(d.GRPC, grpctransport.NewJobServer(js))
			jobv1.RegisterCompanyReviewModerationServiceServer(d.GRPC, grpctransport.NewCompanyReviewModerationServer(reviewS))
			consumer, err := natsx.NewConsumer(d.JS, eventstransport.PlanConsumer, pgtx.Pool{DB: d.Pool}, d.Events, eventstransport.PlanHandler(js), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return consumer.StartWithRetry(ctx, d.Logger) })
			projection, err := natsx.NewConsumer(d.JS, eventstransport.ApplicantProjectionConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.ApplicantProjectionHandler(apps, postgres.NewApplicationStore(d.Pool)), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return projection.StartWithRetry(ctx, d.Logger) })
			aiSignals, err := natsx.NewConsumer(d.JS, eventstransport.ApplicantAIConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.ApplicantAIHandler(apps, postgres.NewApplicationStore(d.Pool)), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return aiSignals.StartWithRetry(ctx, d.Logger) })
			talentProfiles, err := natsx.NewConsumer(d.JS, eventstransport.TalentProfileConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.TalentProfileHandler(talentS, postgres.NewTalentStore(d.Pool)), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return talentProfiles.StartWithRetry(ctx, d.Logger) })
			userDeleted, err := natsx.NewConsumer(d.JS, eventstransport.TalentUserDeletedConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.TalentUserDeletedHandler(talentS, postgres.NewTalentStore(d.Pool)), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return userDeleted.StartWithRetry(ctx, d.Logger) })
			matcher, err := natsx.NewConsumer(d.JS, eventstransport.AlertMatcherConsumer, pgtx.Pool{DB: d.Pool}, d.Events,
				eventstransport.AlertMatcherHandler(sv, postgres.NewSavedStore(d.Pool)), d.Logger)
			if err != nil {
				return err
			}
			d.Group.Go(func(ctx context.Context) error { return matcher.StartWithRetry(ctx, d.Logger) })
			d.Group.Go(sv.Run)
			d.Group.Go(apps.Run)
			d.Group.Go(js.Run)
			return nil
		},
	})
}
