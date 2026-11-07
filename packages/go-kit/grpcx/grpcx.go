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

// NewServer returns a gRPC server with recover, auth, allowlist and logging
// interceptors installed.
func NewServer(cfg ServerConfig, opts ...grpc.ServerOption) *grpc.Server {
	opts = append(opts, grpc.ChainUnaryInterceptor(
		recoverInterceptor(cfg.Logger),
		contextInterceptor,
		authInterceptor(cfg),
		logInterceptor(cfg.Logger),
	))
	return grpc.NewServer(opts...)
}

func recoverInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp any, err error) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.ErrorContext(ctx, "grpc panic recovered", "method", info.FullMethod, "panic", rec, "stack", string(debug.Stack()))
				err = status.Error(codes.Internal, "internal error")
			}
		}()
		return h(ctx, req)
	}
}

func contextInterceptor(ctx context.Context, req any, _ *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if v := first(md, mdRequestID); v != "" {
		ctx = kitlog.WithRequestID(ctx, v)
	}
	if v := first(md, mdTraceparent); v != "" {
		if parts := strings.Split(v, "-"); len(parts) == 4 && len(parts[1]) == 32 {
			ctx = kitlog.WithTraceID(ctx, parts[1])
		}
	}
	return h(ctx, req)
}

func authInterceptor(cfg ServerConfig) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		if slices.Contains(cfg.Exempt, info.FullMethod) {
			return h(ctx, req)
		}
		md, _ := metadata.FromIncomingContext(ctx)
		caller, ok := matchToken(cfg.CallerTokens, bearer(first(md, mdAuthorization)))
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "invalid service token")
		}
		if !slices.Contains(cfg.Allowlist[info.FullMethod], caller) {
			return nil, status.Error(codes.PermissionDenied, "rpc not allowed for caller")
		}
		return h(context.WithValue(ctx, callerKey{}, caller), req)
	}
}

func logInterceptor(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := h(ctx, req)
		caller, _ := Caller(ctx)
		logger.InfoContext(ctx, "grpc request", "method", info.FullMethod, "caller", caller,
			"code", status.Code(err).String(), "duration_ms", time.Since(start).Milliseconds())
		return resp, err
	}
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
	return inv(ctx, method, req, reply, cc, opts...)
}
