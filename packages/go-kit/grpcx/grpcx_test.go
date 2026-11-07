package grpcx

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const checkMethod = "/grpc.health.v1.Health/Check"

type recordingHealth struct {
	*health.Server
	caller   string
	deadline time.Duration
}

func (h *recordingHealth) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	h.caller, _ = Caller(ctx)
	if d, ok := ctx.Deadline(); ok {
		h.deadline = time.Until(d)
	}
	return h.Server.Check(ctx, req)
}

func start(t *testing.T, allow Allowlist) (*recordingHealth, func(token string) healthpb.HealthClient) {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := NewServer(ServerConfig{
		CallerTokens: map[string]string{"tok-job": "job", "tok-ai": "ai"},
		Allowlist:    allow,
		Logger:       slog.New(slog.NewJSONHandler(io.Discard, nil)),
	})
	h := &recordingHealth{Server: health.NewServer()}
	healthpb.RegisterHealthServer(srv, h)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)
	return h, func(token string) healthpb.HealthClient {
		conn, err := Dial("passthrough:///bufnet", token,
			grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.Close() })
		return healthpb.NewHealthClient(conn)
	}
}

func TestServer_AuthAndAllowlist(t *testing.T) {
	h, client := start(t, Allowlist{checkMethod: {"job"}})
	tests := []struct {
		name, token string
		want        codes.Code
	}{
		{"allowed caller", "tok-job", codes.OK},
		{"valid token, not on allowlist", "tok-ai", codes.PermissionDenied},
		{"unknown token", "tok-evil", codes.Unauthenticated},
		{"empty token", "", codes.Unauthenticated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := client(tt.token).Check(t.Context(), &healthpb.HealthCheckRequest{})
			if got := status.Code(err); got != tt.want {
				t.Fatalf("code = %v, want %v (%v)", got, tt.want, err)
			}
		})
	}
	if h.caller != "job" {
		t.Fatalf("Caller(ctx) = %q, want job", h.caller)
	}
}

func TestServer_MethodMissingFromAllowlistIsDenied(t *testing.T) {
	_, client := start(t, Allowlist{})
	_, err := client("tok-job").Check(t.Context(), &healthpb.HealthCheckRequest{})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("got %v", err)
	}
}

func TestDial_DefaultDeadline(t *testing.T) {
	h, client := start(t, Allowlist{checkMethod: {"job"}})
	if _, err := client("tok-job").Check(context.Background(), &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	if h.deadline <= 0 || h.deadline > DefaultTimeout {
		t.Fatalf("server saw deadline %v, want (0, %v]", h.deadline, DefaultTimeout)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := client("tok-job").Check(ctx, &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	if h.deadline <= DefaultTimeout {
		t.Fatalf("caller deadline must be kept, got %v", h.deadline)
	}
}

func TestToStatus(t *testing.T) {
	tests := []struct {
		err  error
		want codes.Code
	}{
		{nil, codes.OK},
		{fmt.Errorf("bad page size: %w", ErrInvalidArgument), codes.InvalidArgument},
		{fmt.Errorf("actor out of scope: %w", ErrPermissionDenied), codes.PermissionDenied},
		{fmt.Errorf("profile: %w", ErrNotFound), codes.NotFound},
		{context.DeadlineExceeded, codes.DeadlineExceeded},
		{status.Error(codes.AlreadyExists, "x"), codes.AlreadyExists},
		{errors.New("pq: password=secret"), codes.Internal},
	}
	for _, tt := range tests {
		got := ToStatus(tt.err)
		if status.Code(got) != tt.want {
			t.Fatalf("ToStatus(%v) = %v, want %v", tt.err, status.Code(got), tt.want)
		}
		if tt.want == codes.Internal && status.Convert(got).Message() != "internal error" {
			t.Fatal("internal errors must not leak their message")
		}
	}
}

func TestMatchToken(t *testing.T) {
	m := map[string]string{"a": "job"}
	if c, ok := matchToken(m, "a"); !ok || c != "job" {
		t.Fatal("exact token must match")
	}
	for _, bad := range []string{"", "ab", "A"} {
		if _, ok := matchToken(m, bad); ok {
			t.Fatalf("%q must not match", bad)
		}
	}
}
