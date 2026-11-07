// Package log builds the structured JSON logger shared by every FINDME
// service (TDD §16) and the redaction rules that keep secrets and personal
// data out of logs (TDD §5.6).
package log

import (
	"context"
	"io"
	"log/slog"
	"strings"
)

type ctxKey int

const (
	keyRequestID ctxKey = iota
	keyTraceID
	keyUserID
	keyEventID
)

// Options configures New.
type Options struct {
	// Service is written as the "service" attribute on every record.
	Service string
	// Level is one of debug, info, warn, error. Unknown values mean info.
	Level string
}

// New returns a JSON logger that writes to w, redacts sensitive attributes
// and enriches every record with the correlation IDs found in its context.
func New(w io.Writer, opts Options) *slog.Logger {
	h := slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level:       ParseLevel(opts.Level),
		ReplaceAttr: ReplaceAttr,
	})
	return slog.New(&contextHandler{Handler: h}).With("service", opts.Service)
}

// ParseLevel maps a level name to a slog.Level. Unknown names map to info.
func ParseLevel(s string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// WithRequestID stores the request ID for log enrichment.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// WithTraceID stores the W3C trace ID for log enrichment.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyTraceID, id)
}

// WithUserID stores the authenticated user ID for log enrichment.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyUserID, id)
}

// WithEventID stores the event ID being consumed for log enrichment.
func WithEventID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyEventID, id)
}

// RequestID returns the request ID stored in ctx, or "".
func RequestID(ctx context.Context) string { return str(ctx, keyRequestID) }

// TraceID returns the trace ID stored in ctx, or "".
func TraceID(ctx context.Context) string { return str(ctx, keyTraceID) }

func str(ctx context.Context, k ctxKey) string {
	v, _ := ctx.Value(k).(string)
	return v
}

type contextHandler struct{ slog.Handler }

func (h *contextHandler) Handle(ctx context.Context, r slog.Record) error {
	for _, f := range []struct {
		key string
		k   ctxKey
	}{
		{"request_id", keyRequestID},
		{"trace_id", keyTraceID},
		{"user_id", keyUserID},
		{"event_id", keyEventID},
	} {
		if v := str(ctx, f.k); v != "" {
			r.AddAttrs(slog.String(f.key, v))
		}
	}
	return h.Handler.Handle(ctx, r)
}

func (h *contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &contextHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h *contextHandler) WithGroup(name string) slog.Handler {
	return &contextHandler{Handler: h.Handler.WithGroup(name)}
}
