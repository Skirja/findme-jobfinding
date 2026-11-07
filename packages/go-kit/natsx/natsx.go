// Package natsx wraps NATS JetStream for FINDME (TDD §4.3, ADR-0007):
// connecting with the per-service user, idempotent stream provisioning, an
// outbox publisher that sets Nats-Msg-Id, and a durable pull consumer that
// deduplicates through processed_events and routes poison messages to the
// DLQ.
package natsx

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// Stream defaults decided by the owner on 2026-11-07 (TDD §4.3).
const (
	StreamMaxAge     = 7 * 24 * time.Hour
	DuplicateWindow  = 2 * time.Minute
	DLQStream        = "FINDME_DLQ"
	DLQSubjectPrefix = "findme.dlq."
	DLQMaxAge        = 14 * 24 * time.Hour
)

// Options configures Connect.
type Options struct {
	URL      string
	User     string
	Password string
	// Name identifies the connection in NATS monitoring, e.g. "findme-job".
	Name string
}

// Connect opens a connection and a JetStream context. It reconnects
// forever; readiness reports the connection status.
func Connect(o Options) (*nats.Conn, jetstream.JetStream, error) {
	opts := []nats.Option{nats.Name(o.Name), nats.MaxReconnects(-1), nats.ReconnectWait(2 * time.Second)}
	if o.User != "" {
		opts = append(opts, nats.UserInfo(o.User, o.Password))
	}
	nc, err := nats.Connect(o.URL, opts...)
	if err != nil {
		return nil, nil, fmt.Errorf("natsx: connect: %w", err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, nil, fmt.Errorf("natsx: jetstream: %w", err)
	}
	return nc, js, nil
}

// Ping is a readiness probe for the connection.
func Ping(nc *nats.Conn) func(context.Context) error {
	return func(ctx context.Context) error {
		if !nc.IsConnected() {
			return fmt.Errorf("natsx: not connected")
		}
		return nc.FlushWithContext(ctx)
	}
}

// StreamConfig returns the standard config for a producing service's
// stream, e.g. StreamConfig("FINDME_JOB", "findme.job.>", "findme.application.>").
func StreamConfig(name string, subjects ...string) jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:       name,
		Subjects:   subjects,
		Storage:    jetstream.FileStorage,
		Replicas:   1,
		Retention:  jetstream.LimitsPolicy,
		MaxAge:     StreamMaxAge,
		Duplicates: DuplicateWindow,
	}
}

// DLQStreamConfig is the shared dead-letter stream.
func DLQStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:     DLQStream,
		Subjects: []string{DLQSubjectPrefix + ">"},
		Storage:  jetstream.FileStorage,
		Replicas: 1,
		MaxAge:   DLQMaxAge,
	}
}

// EnsureStream creates or updates a stream; safe to call on every start.
func EnsureStream(ctx context.Context, js jetstream.JetStream, cfg jetstream.StreamConfig) error {
	if _, err := js.CreateOrUpdateStream(ctx, cfg); err != nil {
		return fmt.Errorf("natsx: ensure stream %s: %w", cfg.Name, err)
	}
	return nil
}

// Publisher publishes outbox rows (implements outbox.Publisher).
type Publisher struct{ JS jetstream.JetStream }

// Publish sends payload with Nats-Msg-Id = msgID, so a retried publish
// inside the duplicate window is dropped by the server.
func (p Publisher) Publish(ctx context.Context, subject string, payload []byte, msgID string) error {
	msg := &nats.Msg{Subject: subject, Data: payload, Header: nats.Header{}}
	msg.Header.Set("Content-Type", "application/cloudevents+json")
	if _, err := p.JS.PublishMsg(ctx, msg, jetstream.WithMsgID(msgID)); err != nil {
		return fmt.Errorf("natsx: publish %s: %w", subject, err)
	}
	return nil
}
