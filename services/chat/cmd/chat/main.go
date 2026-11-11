// Command chat runs the FINDME Chat service.
//
// Subcommands: serve (default), migrate up|down|status, seed, healthcheck.
// The shared wiring lives in go-kit/service; this file holds only what is
// specific to Chat.
package main

import (
	"context"
	"os"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go/jetstream"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/directory"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/postgres"
	redisadapter "github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/redis"
	s3adapter "github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/s3"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/config"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/chat/internal/transport/events"
	httptransport "github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/ws"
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

// unreadInterval is how often the FR-413 sweep runs.
const unreadInterval = time.Minute

// cacheTTL is the display-data cache lifetime (ADR-0023 §5).
const cacheTTL = 10 * time.Minute

// limiter adapts the go-kit limiter to chat.Limiter, keyed like the
// contract's per-user limits ("u:<id>"), so WebSocket sends share the
// REST bucket of the same operation.
type limiter struct{ l ratelimit.Limiter }

func (l limiter) Allow(ctx context.Context, name string, user uuid.UUID, limit int, window time.Duration) (time.Duration, error) {
	d, err := l.l.Allow(ctx, ratelimit.Rule{Name: name, Limit: limit, Window: window}, "u:"+user.String())
	if err != nil {
		return 0, err
	}
	if !d.Allowed {
		return d.RetryAfter, domain.ErrRateLimited
	}
	return 0, nil
}

func serve(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	userConn, err := grpcx.Dial(cfg.UserGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = userConn.Close() }()
	jobConn, err := grpcx.Dial(cfg.JobGRPCAddr, cfg.ServiceToken)
	if err != nil {
		return err
	}
	defer func() { _ = jobConn.Close() }()
	// Connect now rather than on the first RPC, so the first conversation
	// created after a start does not spend its 2 s deadline on the dial.
	userConn.Connect()
	jobConn.Connect()
	objects := s3adapter.Objects{Client: s3x.New(s3x.Config{
		Endpoint: cfg.S3Endpoint, PublicEndpoint: cfg.S3PublicEndpoint, Region: cfg.S3Region,
		AccessKeyID: cfg.S3AccessKeyID, SecretAccessKey: cfg.S3SecretAccessKey,
	})}
	var (
		once    sync.Once
		svc     *chat.Service
		store   *postgres.Store
		gateway *ws.Gateway
	)
	build := func(d *service.Deps) {
		once.Do(func() {
			store = postgres.NewStore(d.Pool)
			chatCfg := chat.DefaultConfig()
			chatCfg.AllowedOrigins = cfg.Origins()
			svc = chat.New(chatCfg, chat.Deps{
				Store: store,
				Directory: directory.Directory{
					UserClient: userv1.NewProfileServiceClient(userConn),
					OrgClient:  jobv1.NewOrganizationServiceClient(jobConn),
					JobClient:  jobv1.NewJobServiceClient(jobConn),
					Cache:      redisadapter.Cache{Client: d.Redis, TTL: cacheTTL},
				},
				Objects:     objects,
				Uploads:     uploadticket.Redis[chat.UploadTicket]{Client: d.Redis, Prefix: "chat:upload:", NotFound: domain.ErrUploadNotFound},
				Tickets:     redisadapter.Tickets{Client: d.Redis},
				Revocations: authjwt.RedisRevocations{Client: d.Redis},
				Presence:    redisadapter.Presence{Client: d.Redis},
				Bus:         redisadapter.Bus{Client: d.Redis},
				Limiter:     limiter{l: ratelimit.NewRedis(d.Redis, config.Name)},
				Logger:      d.Logger,
			})
			gateway = ws.New(svc, d.Redis, d.Logger, ws.DefaultConfig())
		})
	}
	return service.Run(ctx, service.Spec{
		Name:        config.Name,
		LogLevel:    cfg.LogLevel,
		HTTPPort:    cfg.HTTPPort,
		DatabaseURL: cfg.DatabaseURL,
		RedisURL:    cfg.RedisURL,
		OpenAPI:     gen.GetSpec,
		MountAPI: func(api chi.Router, d *service.Deps) error {
			build(d)
			marks := authjwt.RedisRevocations{Client: d.Redis}
			return httptransport.Mount(api, httptransport.Options{
				Service:   svc,
				Verifier:  authjwt.NewVerifier(authjwt.NewJWKS(cfg.JWKSURL), authjwt.WithRevocation(marks)),
				Limiter:   ratelimit.NewRedis(d.Redis, config.Name),
				Logger:    d.Logger,
				WebSocket: gateway,
			})
		},
		Events: func(p *pgxpool.Pool) service.EventStore { return postgres.NewEventStore(p) },
		NATS: &service.NATSSpec{
			URL:      cfg.NATSURL,
			Password: cfg.NATSPassword,
			Stream:   streamConfig(),
			Consumes: true,
		},
		Setup: func(_ context.Context, d *service.Deps) error {
			build(d)
			for _, c := range []struct {
				cfg natsx.ConsumerConfig
				h   natsx.Handler
			}{
				{eventstransport.SessionRevokedConsumer, eventstransport.SessionRevokedHandler(redisadapter.Control{Client: d.Redis})},
				{eventstransport.UserDeletedConsumer, eventstransport.UserDeletedHandler(svc, store)},
			} {
				consumer, err := natsx.NewConsumer(d.JS, c.cfg, pgtx.Pool{DB: d.Pool}, d.Events, c.h, d.Logger)
				if err != nil {
					return err
				}
				d.Group.Go(func(ctx context.Context) error { return consumer.StartWithRetry(ctx, d.Logger) })
			}
			d.Group.Go(gateway.Run)
			d.Group.Go(func(ctx context.Context) error { return chat.RunUnreadSweep(ctx, svc, unreadInterval) })
			return nil
		},
	})
}
