// Command admin runs the FINDME Admin service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Admin.
package main

import (
	"context"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	authadapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/auth"
	jobadapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/job"
	paymentadapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/payment"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/postgres"
	useradapter "github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/user"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/blog"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/cms"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/stats"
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
		Name:        config.Name,
		Schema:      config.Schema,
		Migrations:  migrations.FS,
		Seeds:       seeds.FS,
		DatabaseURL: config.LoadDatabaseURL,
		HTTPPort:    config.LoadHTTPPort,
		Serve:       serve,
	}
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	authConn, err := grpcx.Dial(cfg.AuthGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = authConn.Close() }()
	// Connect now rather than on the first RPC, so the first admin request
	// after a start does not spend its 2 s deadline on the dial.
	authConn.Connect()
	jobConn, err := jobadapter.Dial(cfg.JobGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = jobConn.Close() }()
	jobConn.Connect()
	userConn, err := grpcx.Dial(cfg.UserGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = userConn.Close() }()
	userConn.Connect()
	payConn, err := grpcx.Dial(cfg.PaymentGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = payConn.Close() }()
	payConn.Connect()
	users := authadapter.Client{Users: authv1.NewAdminUserServiceClient(authConn)}
	jobs := jobadapter.Client{
		Orgs: jobv1.NewOrganizationServiceClient(jobConn), Jobs: jobv1.NewJobModerationServiceClient(jobConn),
		Reviews: jobv1.NewCompanyReviewModerationServiceClient(jobConn), Summaries: jobv1.NewJobServiceClient(jobConn),
	}
	profiles := useradapter.Client{Profiles: userv1.NewProfileServiceClient(userConn)}
	pay := paymentadapter.Client{Admin: paymentv1.NewPaymentAdminServiceClient(payConn)}
	return service.Run(ctx, service.Spec{
		Name:        config.Name,
		LogLevel:    cfg.LogLevel,
		HTTPPort:    cfg.HTTPPort,
		DatabaseURL: cfg.DatabaseURL,
		RedisURL:    cfg.RedisURL,
		OpenAPI:     gen.GetSpec,
		MountAPI: func(api chi.Router, d *service.Deps) error {
			platform := postgres.NewStats(d.Pool)
			content := postgres.NewContent(d.Pool)
			svc := moderation.New(moderation.Deps{
				Users: users, Organizations: jobs, Jobs: jobs, Logs: postgres.NewModerationLogs(d.Pool),
				Reports: postgres.NewReports(d.Pool), Stats: platform, Billing: pay, CompanyReviews: jobs,
				JobTargets: jobs, UserTargets: profiles, Now: time.Now, Logger: d.Logger,
			})
			aggregator := stats.New(stats.Deps{
				Store: platform, Users: users, Jobs: jobs, Billing: pay,
				Now: time.Now, Logger: d.Logger, Interval: cfg.StatsInterval,
			})
			// The daily aggregator runs in the Admin process (ADR-0030 §4).
			d.Group.Go(aggregator.Run)
			marks := authjwt.RedisRevocations{Client: d.Redis}
			return httptransport.Mount(api, httptransport.Options{
				Moderation: svc,
				Stats:      aggregator,
				Billing:    billing.New(pay),
				CMS:        cms.New(content, time.Now),
				Blog:       blog.New(content),
				WebOrigin:  cfg.WebOrigin,
				Verifier:   authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:    ratelimit.NewRedis(d.Redis, config.Name),
				Logger:     d.Logger,
			})
		},
		Events: func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
	})
}
