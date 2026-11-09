//go:build integration

package service

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

type emptyStore struct{}

func (emptyStore) Insert(context.Context, pgx.Tx, outbox.Record) error { return nil }
func (emptyStore) ClaimBatch(context.Context, pgx.Tx, int32) ([]outbox.Record, error) {
	return nil, nil
}
func (emptyStore) MarkPublished(context.Context, pgx.Tx, uuid.UUID) error { return nil }
func (emptyStore) MarkFailed(context.Context, pgx.Tx, uuid.UUID, string, time.Time) error {
	return nil
}
func (emptyStore) DeletePublishedBefore(context.Context, time.Time) (int64, error) { return 0, nil }
func (emptyStore) TryMark(context.Context, pgx.Tx, string, uuid.UUID, string) (bool, error) {
	return true, nil
}
func (emptyStore) DeleteProcessedBefore(context.Context, time.Time) (int64, error) { return 0, nil }

func freePort(t *testing.T) int {
	t.Helper()
	var lc net.ListenConfig
	l, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().(*net.TCPAddr).Port
}

// TestRun wires a service against real Postgres, Valkey and NATS: it must
// become ready, provision its stream and the DLQ, call Setup, and stop
// cleanly when the context ends.
func TestRun(t *testing.T) {
	pg := testkit.StartPostgres(t)
	redisURL := testkit.StartValkey(t)
	natsURL := testkit.StartNATS(t)
	port, grpcPort := freePort(t), freePort(t)
	stream := natsx.StreamConfig("FINDME_TEST", "findme.test.>")

	setupCalled := false
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Spec{
			Name: "job", HTTPPort: port, DatabaseURL: pg.ServiceURL("job"), RedisURL: redisURL,
			NATS:     &NATSSpec{URL: natsURL, Stream: &stream, Consumes: true},
			GRPC:     &GRPCSpec{Port: grpcPort},
			OpenAPI:  func() (*openapi3.T, error) { return &openapi3.T{OpenAPI: "3.1.0", Paths: openapi3.NewPaths()}, nil },
			MountAPI: func(chi.Router, *Deps) error { return nil },
			Events:   func(*pgxpool.Pool) EventStore { return emptyStore{} },
			Setup: func(_ context.Context, d *Deps) error {
				setupCalled = d.Pool != nil && d.JS != nil && d.GRPC != nil && d.Group != nil
				return nil
			},
		})
	}()

	url := fmt.Sprintf("http://127.0.0.1:%d/readyz", port)
	deadline := time.Now().Add(20 * time.Second)
	for {
		req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("service never became ready")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if !setupCalled {
		t.Fatal("Setup must run with every dependency wired")
	}

	_, js, err := natsx.Connect(natsx.Options{URL: natsURL})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"FINDME_TEST", natsx.DLQStream} {
		if _, err := js.Stream(t.Context(), name); err != nil {
			t.Fatalf("stream %s not provisioned: %v", name, err)
		}
	}

	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run returned %v after cancel", err)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("Run did not stop")
	}
}
