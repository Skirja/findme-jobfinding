package grpcx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
)

type syncWriter struct {
	mu sync.Mutex
	w  *bytes.Buffer
}

func (s *syncWriter) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w.Write(p)
}

const watchMethod = "/grpc.health.v1.Health/Watch"

func TestServer_StreamingRPCsAreAuthenticated(t *testing.T) {
	_, client := start(t, Allowlist{watchMethod: {"job"}})
	for _, tc := range []struct {
		token string
		want  codes.Code
	}{{"", codes.Unauthenticated}, {"tok-ai", codes.PermissionDenied}, {"tok-job", codes.OK}} {
		ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
		stream, err := client(tc.token).Watch(ctx, &healthpb.HealthCheckRequest{})
		if err == nil {
			_, err = stream.Recv()
		}
		cancel()
		if got := status.Code(err); got != tc.want {
			t.Fatalf("Watch with token %q: code %v, want %v (%v)", tc.token, got, tc.want, err)
		}
	}
}

func TestServer_LogsRejectedCalls(t *testing.T) {
	_, client, logs := startWithLog(t, Allowlist{checkMethod: {"job"}})
	_, _ = client("tok-evil").Check(t.Context(), &healthpb.HealthCheckRequest{})
	_, _ = client("tok-ai").Check(t.Context(), &healthpb.HealthCheckRequest{})
	out := logs.String()
	for _, want := range []string{`"code":"Unauthenticated"`, `"code":"PermissionDenied"`, `"caller":"ai"`, checkMethod} {
		if !strings.Contains(out, want) {
			t.Fatalf("log must record rejected calls; missing %s in: %s", want, out)
		}
	}
	if strings.Contains(out, "tok-evil") {
		t.Fatal("tokens must never be logged")
	}
}

func TestDial_PropagatesTraceparent(t *testing.T) {
	h, client := start(t, Allowlist{checkMethod: {"job"}})
	ctx := kitlog.WithTraceparent(t.Context(), "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	if _, err := client("tok-job").Check(ctx, &healthpb.HealthCheckRequest{}); err != nil {
		t.Fatal(err)
	}
	if h.traceID != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("provider trace id = %q", h.traceID)
	}
}

const checkMethod = "/grpc.health.v1.Health/Check"

type recordingHealth struct {
	*health.Server
	caller   string
	traceID  string
	deadline time.Duration
}

func (h *recordingHealth) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	h.caller, _ = Caller(ctx)
	h.traceID = kitlog.TraceID(ctx)
	if d, ok := ctx.Deadline(); ok {
		h.deadline = time.Until(d)
	}
	return h.Server.Check(ctx, req)
}

func start(t *testing.T, allow Allowlist) (*recordingHealth, func(token string) healthpb.HealthClient) {
	h, dial, _ := startWithLog(t, allow)
	return h, dial
}

func startWithLog(t *testing.T, allow Allowlist) (*recordingHealth, func(token string) healthpb.HealthClient, *bytes.Buffer) {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	logs := &bytes.Buffer{}
	srv := NewServer(ServerConfig{
		CallerTokens: map[string]string{"tok-job": "job", "tok-ai": "ai"},
		Allowlist:    allow,
		Logger:       slog.New(slog.NewJSONHandler(&syncWriter{w: logs}, nil)),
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
	}, logs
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
