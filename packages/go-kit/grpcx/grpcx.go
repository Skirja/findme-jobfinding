// Package grpcx builds the internal gRPC servers and clients (TDD §4.2,
// ADR-0006). A caller sends its own service token as
// "authorization: Bearer <token>" metadata; the provider maps the token to a
// caller name with a constant-time comparison and checks a per-RPC
// allowlist. Callers always set a deadline (default 2 s).
package grpcx

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
)

// DefaultTimeout is the deadline applied when the caller set none.
const DefaultTimeout = 2 * time.Second

// Metadata keys propagated on every call.
const (
	mdAuthorization = "authorization"
	mdRequestID     = "x-request-id"
	mdTraceparent   = "traceparent"
)

// Errors that map to gRPC status codes (TDD §4.2). App code wraps them.
var (
	ErrInvalidArgument  = errors.New("invalid argument")
	ErrPermissionDenied = errors.New("permission denied")
	ErrNotFound         = errors.New("not found")
)

// Allowlist maps a full method name ("/findme.user.v1.ProfileService/GetUserProfile")
// to the caller services allowed to call it. A method absent from the map
// is denied to everyone.
type Allowlist map[string][]string

type callerKey struct{}

// Caller returns the authenticated calling service name.
func Caller(ctx context.Context) (string, bool) {
	c, ok := ctx.Value(callerKey{}).(string)
	return c, ok
}

// ServerConfig configures NewServer.
type ServerConfig struct {
	// CallerTokens maps token → caller name (FINDME_<SVC>_GRPC_CALLER_TOKENS).
	CallerTokens map[string]string
	Allowlist    Allowlist
	Logger       *slog.Logger
	// Exempt lists full methods that skip auth, such as the gRPC health check.
	Exempt []string
}

// NewServer returns a gRPC server whose unary AND streaming RPCs all pass
// through the same chain: recover, request/trace context, service-token
// authentication, per-RPC allowlist, then one log line per call, including
// rejected ones.
func NewServer(cfg ServerConfig, opts ...grpc.ServerOption) *grpc.Server {
	opts = append(opts,
		grpc.ChainUnaryInterceptor(unaryInterceptor(cfg)),
		grpc.ChainStreamInterceptor(streamInterceptor(cfg)),
	)
	return grpc.NewServer(opts...)
}

func unaryInterceptor(cfg ServerConfig) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp any, err error) {
		err = cfg.guard(ctx, info.FullMethod, func(ctx context.Context) error {
			var herr error
			resp, herr = h(ctx, req)
			return herr
		})
		return resp, err
	}
}

func streamInterceptor(cfg ServerConfig) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, info *grpc.StreamServerInfo, h grpc.StreamHandler) error {
		return cfg.guard(ss.Context(), info.FullMethod, func(ctx context.Context) error {
			return h(srv, &ctxStream{ServerStream: ss, ctx: ctx})
		})
	}
}

// ctxStream carries the enriched context into a streaming handler.
type ctxStream struct {
	grpc.ServerStream
	ctx context.Context
}

func (s *ctxStream) Context() context.Context { return s.ctx }

// guard runs call for method after authenticating and authorizing the
// caller, recovering panics and logging the outcome.
func (cfg ServerConfig) guard(ctx context.Context, method string, call func(ctx context.Context) error) (err error) {
	start := time.Now()
	ctx = withIncomingContext(ctx)
	caller := ""
	defer func() {
		if rec := recover(); rec != nil {
			cfg.Logger.ErrorContext(ctx, "grpc panic recovered", "method", method, "panic", fmt.Sprint(rec), "stack", string(debug.Stack()))
			err = status.Error(codes.Internal, "internal error")
		}
		code := status.Code(err)
		level := slog.LevelInfo
		if code == codes.Unauthenticated || code == codes.PermissionDenied {
			level = slog.LevelWarn
		}
		cfg.Logger.Log(ctx, level, "grpc request", "method", method, "caller", caller,
			"code", code.String(), "duration_ms", time.Since(start).Milliseconds())
	}()
	if !slices.Contains(cfg.Exempt, method) {
		md, _ := metadata.FromIncomingContext(ctx)
		var ok bool
		caller, ok = matchToken(cfg.CallerTokens, bearer(first(md, mdAuthorization)))
		if !ok {
			return status.Error(codes.Unauthenticated, "invalid service token")
		}
		if !slices.Contains(cfg.Allowlist[method], caller) {
			return status.Error(codes.PermissionDenied, "rpc not allowed for caller")
		}
		ctx = context.WithValue(ctx, callerKey{}, caller)
	}
	return call(ctx)
}

func withIncomingContext(ctx context.Context) context.Context {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := first(md, mdRequestID); v != "" {
		ctx = kitlog.WithRequestID(ctx, v)
	}
	return kitlog.WithTraceparent(ctx, first(md, mdTraceparent))
}

// matchToken compares tok against every known token in constant time per
// entry, so timing does not reveal which prefix matched.
func matchToken(tokens map[string]string, tok string) (string, bool) {
	if tok == "" {
		return "", false
	}
	var found string
	for known, caller := range tokens {
		if subtle.ConstantTimeCompare([]byte(known), []byte(tok)) == 1 {
			found = caller
		}
	}
	return found, found != ""
}

func bearer(h string) string {
	scheme, tok, ok := strings.Cut(h, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(tok)
}

func first(md metadata.MD, k string) string {
	if v := md.Get(k); len(v) > 0 {
		return v[0]
	}
	return ""
}

// ToStatus converts an app error into a gRPC status error.
func ToStatus(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, ErrInvalidArgument):
		return status.Error(codes.InvalidArgument, "invalid argument")
	case errors.Is(err, ErrPermissionDenied):
		return status.Error(codes.PermissionDenied, "permission denied")
	case errors.Is(err, ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, context.DeadlineExceeded):
		return status.Error(codes.DeadlineExceeded, "deadline exceeded")
	case errors.Is(err, context.Canceled):
		return status.Error(codes.Canceled, "canceled")
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	return status.Error(codes.Internal, "internal error")
}

// tokenCreds sends the service token on every RPC.
type tokenCreds string

func (t tokenCreds) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{mdAuthorization: "Bearer " + string(t)}, nil
}

// RequireTransportSecurity is false: calls stay on the internal Docker
// network; mTLS is the documented upgrade path (ADR-0006).
func (tokenCreds) RequireTransportSecurity() bool { return false }

// Dial creates a client connection to addr that authenticates with token,
// applies DefaultTimeout when the context has no deadline and propagates
// the request and trace IDs.
func Dial(addr, token string, opts ...grpc.DialOption) (*grpc.ClientConn, error) {
	opts = append([]grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithPerRPCCredentials(tokenCreds(token)),
		grpc.WithChainUnaryInterceptor(deadlineInterceptor, propagateInterceptor),
	}, opts...)
	return grpc.NewClient(addr, opts...)
}

func deadlineInterceptor(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, inv grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}
	return inv(ctx, method, req, reply, cc, opts...)
}

func propagateInterceptor(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, inv grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	if id := kitlog.RequestID(ctx); id != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, mdRequestID, id)
	}
	if tp := kitlog.Traceparent(ctx); tp != "" {
		ctx = metadata.AppendToOutgoingContext(ctx, mdTraceparent, tp)
	}
	return inv(ctx, method, req, reply, cc, opts...)
}
