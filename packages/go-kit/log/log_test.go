package log

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func decode(t *testing.T, buf *bytes.Buffer) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		t.Fatalf("log line is not JSON: %v: %s", err, buf.String())
	}
	return m
}

func TestNew_AddsServiceAndContextIDs(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, Options{Service: "auth"})
	ctx := WithRequestID(t.Context(), "req-1")
	ctx = WithTraceID(ctx, "trace-1")
	ctx = WithUserID(ctx, "user-1")
	ctx = WithEventID(ctx, "evt-1")
	l.InfoContext(ctx, "hello")

	m := decode(t, &buf)
	want := map[string]string{
		"service": "auth", "request_id": "req-1", "trace_id": "trace-1",
		"user_id": "user-1", "event_id": "evt-1", "msg": "hello",
	}
	for k, v := range want {
		if m[k] != v {
			t.Fatalf("%s = %v, want %q", k, m[k], v)
		}
	}
}

func TestNew_OmitsMissingIDs(t *testing.T) {
	var buf bytes.Buffer
	New(&buf, Options{Service: "job"}).InfoContext(t.Context(), "x")
	m := decode(t, &buf)
	if _, ok := m["request_id"]; ok {
		t.Fatal("request_id must be absent when not in context")
	}
}

func TestNew_LevelFilters(t *testing.T) {
	var buf bytes.Buffer
	l := New(&buf, Options{Service: "s", Level: "warn"})
	l.Info("dropped")
	if buf.Len() != 0 {
		t.Fatalf("info must be filtered at warn level: %s", buf.String())
	}
	l.Warn("kept")
	if buf.Len() == 0 {
		t.Fatal("warn must be logged at warn level")
	}
}

func TestRedaction(t *testing.T) {
	tests := []struct {
		name, key, val, want string
	}{
		{"password", "password", "hunter2", Redacted},
		{"access token", "access_token", "eyJabc", Redacted},
		{"authorization header", "Authorization", "Bearer x", Redacted},
		{"cookie", "cookie", "a=b", Redacted},
		{"refresh session", "refresh_session", "abc", Redacted},
		{"email", "email", "budi@example.com", "b***@example.com"},
		{"invalid email", "user_email", "nope", Redacted},
		{"phone", "phone", "+62 812-3456-7890", "***90"},
		{"short phone", "phone", "12", Redacted},
		{"plain", "status", "ok", "ok"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			New(&buf, Options{Service: "s"}).Info("m", tt.key, tt.val)
			if got := decode(t, &buf)[tt.key]; got != tt.want {
				t.Fatalf("%s = %v, want %q", tt.key, got, tt.want)
			}
			if tt.want != tt.val && strings.Contains(buf.String(), `"`+tt.val+`"`) {
				t.Fatalf("raw value leaked: %s", buf.String())
			}
		})
	}
}

func TestParseLevel(t *testing.T) {
	cases := map[string]slog.Level{
		"debug": slog.LevelDebug, "INFO": slog.LevelInfo, "warning": slog.LevelWarn,
		"error": slog.LevelError, "": slog.LevelInfo, "bogus": slog.LevelInfo,
	}
	for in, want := range cases {
		if got := ParseLevel(in); got != want {
			t.Fatalf("ParseLevel(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestTraceparent(t *testing.T) {
	valid := "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	if got := TraceIDFromTraceparent(valid); got != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("got %q", got)
	}
	ctx := WithTraceparent(t.Context(), valid)
	if Traceparent(ctx) != valid || TraceID(ctx) != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatal("valid traceparent must be stored")
	}
	for _, bad := range []string{"", "garbage", "00-" + strings.Repeat("z", 32) + "-00f067aa0ba902b7-01",
		"00-" + strings.Repeat("0", 32) + "-00f067aa0ba902b7-01", "00-4bf92f3577b34da6a3ce929d0e0e4736-xyz-01"} {
		if got := TraceIDFromTraceparent(bad); got != "" {
			t.Fatalf("TraceIDFromTraceparent(%q) = %q, want empty", bad, got)
		}
		if Traceparent(WithTraceparent(t.Context(), bad)) != "" {
			t.Fatalf("invalid traceparent %q must not be stored", bad)
		}
	}
}
