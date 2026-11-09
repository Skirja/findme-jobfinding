package service

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
)

// ProcessedRetention is how long processed_events rows are kept (ERD §15.3).
const ProcessedRetention = 30 * 24 * time.Hour

// APIBodyLimit caps JSON request bodies under /api/v1 (uploads use
// presigned URLs, ADR-0012).
const APIBodyLimit = 1 << 20

// EventStore is the service's adapter over its outbox_events and
// processed_events tables (sqlc, ERD §13).
type EventStore interface {
	outbox.Store
	natsx.ProcessedStore
	DeleteProcessedBefore(ctx context.Context, before time.Time) (int64, error)
}

// NATSSpec configures the event side of a service.
type NATSSpec struct {
	URL      string
	Password string
	// Stream is the service's own event stream; nil for services that only
	// consume (Notification).
	Stream *jetstream.StreamConfig
	// Consumes provisions the shared DLQ stream and runs the
	// processed_events retention task.
	Consumes bool
}

// GRPCSpec configures the internal gRPC provider of a service.
type GRPCSpec struct {
	Port int
	// CallerTokens maps token → caller (FINDME_<SVC>_GRPC_CALLER_TOKENS).
	CallerTokens map[string]string
	Allowlist    grpcx.Allowlist
}

// Spec describes everything that differs between services.
type Spec struct {
	Name        string
	LogLevel    string
	HTTPPort    int
	DatabaseURL string
	RedisURL    string
	// NATS is nil for services without events (Admin).
	NATS *NATSSpec
	// GRPC is nil for services that provide no RPC (Chat, AI, Admin).
	GRPC *GRPCSpec
	// OpenAPI returns the service's embedded spec (gen.GetSpec).
	OpenAPI func() (*openapi3.T, error)
	// MountAPI registers the generated strict handler on the validated
	// /api router (gen.HandlerWithOptions with BaseURL "/api/v1"). It gets
	// the shared adapters, so handlers can be built over the pool, Redis and
	// NATS; Deps.GRPC is already created and Deps.Group may run components.
	MountAPI func(api chi.Router, d *Deps) error
	// Events builds the service's EventStore over the pool.
	Events func(pool *pgxpool.Pool) EventStore
	// Setup is the hook for slices: register gRPC services, start
	// consumers and other components. Optional.
	Setup func(ctx context.Context, d *Deps) error
}

// Deps are the shared adapters handed to Spec.MountAPI and Spec.Setup.
type Deps struct {
	Logger *slog.Logger
	Pool   *pgxpool.Pool
	Redis  *redis.Client
	// NATS and JS are nil when Spec.NATS is nil.
	NATS *nats.Conn
	JS   jetstream.JetStream
	// GRPC is nil when Spec.GRPC is nil; register services before Run serves.
	GRPC   *grpc.Server
	Events EventStore
	Group  *Group
}

// Run wires and runs a service until ctx ends: Postgres, Redis, NATS
// (streams, outbox dispatcher, retention), HTTP with health and the
// validated API, and gRPC.
func Run(ctx context.Context, spec Spec) error {
	logger := kitlog.New(os.Stdout, kitlog.Options{Service: spec.Name, Level: spec.LogLevel})
	slog.SetDefault(logger)

	pool, err := pgxpool.New(ctx, spec.DatabaseURL)
	if err != nil {
		return fmt.Errorf("postgres: %w", err)
	}
	defer pool.Close()

	redisOpts, err := redis.ParseURL(spec.RedisURL)
	if err != nil {
		return fmt.Errorf("redis url: %w", err)
	}
	rdb := redis.NewClient(redisOpts)
	defer func() { _ = rdb.Close() }()

	checks := []httpx.Check{
		{Name: "postgres", Probe: pool.Ping},
		{Name: "redis", Probe: func(ctx context.Context) error { return rdb.Ping(ctx).Err() }},
	}
	d := &Deps{Logger: logger, Pool: pool, Redis: rdb}
	if spec.Events != nil {
		d.Events = spec.Events(pool)
	}

	if spec.NATS != nil {
		nc, js, err := natsx.Connect(natsx.Options{URL: spec.NATS.URL, User: spec.Name, Password: spec.NATS.Password, Name: "findme-" + spec.Name})
		if err != nil {
			return err
		}
		defer nc.Close()
		d.NATS, d.JS = nc, js
		checks = append(checks, httpx.Check{Name: "nats", Probe: natsx.Ping(nc)})
		if spec.NATS.Stream != nil {
			if err := natsx.EnsureStream(ctx, js, *spec.NATS.Stream); err != nil {
				return err
			}
		}
		if spec.NATS.Consumes {
			if err := natsx.EnsureStream(ctx, js, natsx.DLQStreamConfig()); err != nil {
				return err
			}
		}
	}

	g := NewGroup(ctx)
	d.Group = g
	if spec.GRPC != nil {
		d.GRPC = grpcx.NewServer(grpcx.ServerConfig{
			CallerTokens: spec.GRPC.CallerTokens,
			Allowlist:    spec.GRPC.Allowlist,
			Logger:       logger,
			Exempt:       []string{healthpb.Health_Check_FullMethodName},
		})
		healthpb.RegisterHealthServer(d.GRPC, health.NewServer())
	}

	var mountErr error
	handler, err := NewHTTPHandler(logger, spec.OpenAPI, checks, func(api chi.Router) {
		mountErr = spec.MountAPI(api, d)
	})
	if err == nil {
		err = mountErr
	}
	if err != nil {
		g.cancel()
		return err
	}
	g.Go(HTTP(spec.HTTPPort, handler, logger))

	if spec.NATS != nil && spec.NATS.Stream != nil && d.Events != nil {
		dispatcher := outbox.NewDispatcher(pgtx.Pool{DB: pool}, d.Events, natsx.Publisher{JS: d.JS}, logger, outbox.DispatcherConfig{})
		g.Go(func(ctx context.Context) error { dispatcher.Run(ctx); return nil })
	}
	if spec.NATS != nil && spec.NATS.Consumes && d.Events != nil {
		g.Go(Every(time.Hour, logger, "processed-events-retention", func(ctx context.Context) error {
			_, err := d.Events.DeleteProcessedBefore(ctx, time.Now().Add(-ProcessedRetention))
			return err
		}))
	}

	if spec.Setup != nil {
		if err := spec.Setup(g.Context(), d); err != nil {
			g.cancel()
			_ = g.Wait()
			return err
		}
	}
	// gRPC starts after Setup so every slice-registered service is served.
	if d.GRPC != nil {
		g.Go(GRPC(spec.GRPC.Port, d.GRPC, logger))
	}

	logger.InfoContext(ctx, "service started")
	return g.Wait()
}

// NewHTTPHandler builds the HTTP stack: base middleware, GET /healthz and
// /readyz, and the OpenAPI-validated API routes registered by mount.
func NewHTTPHandler(logger *slog.Logger, openAPI func() (*openapi3.T, error), checks []httpx.Check, mount func(api chi.Router)) (http.Handler, error) {
	spec, err := openAPI()
	if err != nil {
		return nil, fmt.Errorf("openapi spec: %w", err)
	}
	validate, err := httpx.OpenAPIValidator(spec)
	if err != nil {
		return nil, err
	}
	r := httpx.NewRouter(logger)
	httpx.MountHealth(r, 2*time.Second, checks...)
	mount(r.With(httpx.BodyLimit(APIBodyLimit), validate))
	return r, nil
}
