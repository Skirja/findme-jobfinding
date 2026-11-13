// Command auth runs the FINDME Auth service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck,
// and `admin create --email <email>` (password on stdin), the only way to
// provision an admin account (FR-101, TDD §5.2). The shared wiring lives in
// go-kit/service; this file holds only what is specific to Auth.
package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	authv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/auth/v1"
	notificationv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/notification/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	kitconfig "github.com/Skirja/findme-jobfinding/packages/go-kit/config"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"

	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/keys"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/notification"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/oauth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/password"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/postgres"
	authredis "github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/config"
	grpctransport "github.com/Skirja/findme-jobfinding/services/auth/internal/transport/grpc"
	httptransport "github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/auth/migrations"
	"github.com/Skirja/findme-jobfinding/services/auth/seeds"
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
		Commands:    map[string]func(context.Context, []string) error{"admin": adminCommand},
	}
}

// streamConfig is the event stream this service owns (TDD §4.3). Its
// subjects must not overlap any other service's stream.
func streamConfig() *jetstream.StreamConfig {
	c := natsx.StreamConfig("FINDME_AUTH", "findme.auth.>", "findme.user.registered.v1", "findme.user.deleted.v1")
	return &c
}

// grpcAllowlist maps each provided RPC to the services allowed to call it
// (TDD §4.2): only Admin may call AdminUserService.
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
	keySet, err := keys.Load(cfg.JWTPrivateKeyPath, cfg.JWTPreviousKeyPath)
	if err != nil {
		return err
	}
	conn, err := grpcx.Dial(cfg.NotificationGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return fmt.Errorf("notification grpc: %w", err)
	}
	defer func() { _ = conn.Close() }()
	mailer := notification.Mailer{Client: notificationv1.NewEmailServiceClient(conn)}

	return service.Run(ctx, service.Spec{
		Name:        config.Name,
		LogLevel:    cfg.LogLevel,
		HTTPPort:    cfg.HTTPPort,
		DatabaseURL: cfg.DatabaseURL,
		RedisURL:    cfg.RedisURL,
		OpenAPI:     gen.GetSpec,
		MountAPI: func(api chi.Router, d *service.Deps) error {
			appCfg := auth.DefaultConfig(cfg.WebOrigin, cfg.TermsVersion)
			marks := authjwt.RedisRevocations{Client: d.Redis}
			store := postgres.NewStore(d.Pool)
			svc := auth.New(appCfg, auth.Deps{
				Store:     store,
				Hasher:    password.Bcrypt{},
				Signer:    keySet,
				Mailer:    mailer,
				Revoker:   authredis.Revoker{Marks: marks, AccessTTL: appCfg.AccessTTL},
				States:    authredis.States{Client: d.Redis},
				Providers: providers(cfg),
				Logger:    d.Logger,
			})
			// AdminUserService shares the Auth service, so a suspension
			// revokes sessions through the same path (ADR-0029 §2).
			authv1.RegisterAdminUserServiceServer(d.GRPC, grpctransport.NewAdminUserServer(
				admin.New(admin.Deps{Store: store, Sessions: svc})))
			return httptransport.Mount(api, httptransport.Options{
				Service:  svc,
				Verifier: authjwt.NewVerifier(keySet, authjwt.WithRevocation(marks)),
				Limiter:  ratelimit.NewRedis(d.Redis, "auth"),
				Keys:     keySet,
				Logger:   d.Logger,
			})
		},
		Events: func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
		NATS: &service.NATSSpec{
			URL:      cfg.NATSURL,
			Password: cfg.NATSPassword,
			Stream:   streamConfig(),
		},
		GRPC: &service.GRPCSpec{Port: cfg.GRPCPort, CallerTokens: callers, Allowlist: grpcAllowlist},
	})
}

// providers builds the OAuth providers that have a client ID; the redirect
// URI is the gateway callback of each (API.md §4.10).
func providers(cfg config.Config) map[string]auth.OAuthProvider {
	base := strings.TrimRight(cfg.WebOrigin, "/") + "/api/v1/auth/oauth/"
	out := map[string]auth.OAuthProvider{}
	if cfg.GoogleClientID != "" {
		out["google"] = oauth.Google(cfg.GoogleClientID, cfg.GoogleClientSecret, base+"google/callback")
	}
	if cfg.LinkedInClientID != "" {
		out["linkedin"] = oauth.LinkedIn(cfg.LinkedInClientID, cfg.LinkedInClientSecret, base+"linkedin/callback")
	}
	return out
}

// errAdminUsage reports a wrong admin command line.
var errAdminUsage = errors.New("usage: auth admin create --email <email> (password on stdin)")

// adminCommand implements `auth admin create --email <email>`. The password
// is read from stdin so it never appears in the shell history or the
// process list.
func adminCommand(ctx context.Context, args []string) error {
	return runAdmin(ctx, args, os.Stdin, os.Stdout)
}

func runAdmin(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 || args[0] != "create" {
		return errAdminUsage
	}
	fs := flag.NewFlagSet("admin create", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	email := fs.String("email", "", "admin email")
	if err := fs.Parse(args[1:]); err != nil || *email == "" {
		return errAdminUsage
	}
	pw, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	pw = strings.TrimRight(pw, "\r\n")

	dsn, err := config.LoadDatabaseURL()
	if err != nil {
		return err
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	svc := auth.New(auth.DefaultConfig("", "bootstrap"), auth.Deps{Store: postgres.NewStore(pool), Hasher: password.Bcrypt{}, Clock: time.Now})
	u, err := svc.CreateAdmin(ctx, *email, pw)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(out, "admin %s created (%s)\n", u.Email, u.ID)
	return nil
}
