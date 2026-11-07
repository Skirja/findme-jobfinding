package outbox

import (
	"context"
	"log/slog"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
)

// Publisher sends one message to the broker. natsx.Publisher implements it
// over JetStream; msgID becomes the Nats-Msg-Id header.
type Publisher interface {
	Publish(ctx context.Context, subject string, payload []byte, msgID string) error
}

// DispatcherConfig tunes the poll loop. Zero values get defaults.
type DispatcherConfig struct {
	BatchSize    int32         // default 100
	PollInterval time.Duration // default 500ms
	// Retention is how long published rows are kept (ERD §15.3: 7 days).
	Retention      time.Duration
	CleanupEvery   time.Duration // default 1h
	MaxBackoff     time.Duration // default 5m
	PublishTimeout time.Duration // default 5s
}

func (c *DispatcherConfig) defaults() {
	if c.BatchSize <= 0 {
		c.BatchSize = 100
	}
	if c.PollInterval <= 0 {
		c.PollInterval = 500 * time.Millisecond
	}
	if c.Retention <= 0 {
		c.Retention = 7 * 24 * time.Hour
	}
	if c.CleanupEvery <= 0 {
		c.CleanupEvery = time.Hour
	}
	if c.MaxBackoff <= 0 {
		c.MaxBackoff = 5 * time.Minute
	}
	if c.PublishTimeout <= 0 {
		c.PublishTimeout = 5 * time.Second
	}
}

// Dispatcher publishes pending outbox rows.
type Dispatcher struct {
	tx     pgtx.Runner
	store  Store
	pub    Publisher
	logger *slog.Logger
	cfg    DispatcherConfig
	now    func() time.Time
}

// NewDispatcher creates a Dispatcher.
func NewDispatcher(tx pgtx.Runner, store Store, pub Publisher, logger *slog.Logger, cfg DispatcherConfig) *Dispatcher {
	cfg.defaults()
	return &Dispatcher{tx: tx, store: store, pub: pub, logger: logger, cfg: cfg, now: time.Now}
}

// Run polls until ctx is done.
func (d *Dispatcher) Run(ctx context.Context) {
	poll := time.NewTicker(d.cfg.PollInterval)
	defer poll.Stop()
	cleanup := time.NewTicker(d.cfg.CleanupEvery)
	defer cleanup.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-poll.C:
			for {
				n, err := d.DispatchOnce(ctx)
				if err != nil {
					d.logger.ErrorContext(ctx, "outbox dispatch failed", "error", err.Error())
					break
				}
				if n < int(d.cfg.BatchSize) {
					break
				}
			}
		case <-cleanup.C:
			n, err := d.store.DeletePublishedBefore(ctx, d.now().Add(-d.cfg.Retention))
			if err != nil {
				d.logger.ErrorContext(ctx, "outbox cleanup failed", "error", err.Error())
			} else if n > 0 {
				d.logger.InfoContext(ctx, "outbox cleanup", "deleted", n)
			}
		}
	}
}

// DispatchOnce claims one batch, publishes the rows in order and records
// the outcome in the same transaction. It stops at the first failed
// publish. It returns the number of rows published.
func (d *Dispatcher) DispatchOnce(ctx context.Context) (int, error) {
	published := 0
	err := d.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		rows, err := d.store.ClaimBatch(ctx, tx, d.cfg.BatchSize)
		if err != nil {
			return err
		}
		for _, r := range rows {
			pctx, cancel := context.WithTimeout(ctx, d.cfg.PublishTimeout)
			perr := d.pub.Publish(pctx, r.Subject, r.Payload, r.ID.String())
			cancel()
			if perr == nil {
				if err := d.store.MarkPublished(ctx, tx, r.ID); err != nil {
					return err
				}
				published++
				continue
			}
			d.logger.WarnContext(ctx, "outbox publish failed", "event_id", r.ID.String(),
				"subject", r.Subject, "attempt", r.AttemptCount+1, "error", perr.Error())
			next := d.now().Add(Backoff(r.AttemptCount+1, d.cfg.MaxBackoff))
			if err := d.store.MarkFailed(ctx, tx, r.ID, truncate(perr.Error(), 500), next); err != nil {
				return err
			}
			// The broker is likely down: stop here so the transaction and its
			// row locks are not held through one timeout per remaining row.
			// The untouched rows stay due and are claimed again next poll.
			break
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return published, nil
}

// Backoff is exponential from 1 s, doubling per attempt, capped at max.
func Backoff(attempt int32, maxDelay time.Duration) time.Duration {
	if attempt < 1 {
		attempt = 1
	}
	if attempt > 30 {
		return maxDelay
	}
	return min(time.Second<<(attempt-1), maxDelay)
}

// truncate cuts s to at most n bytes without splitting a UTF-8 sequence
// (Postgres rejects invalid UTF-8 in text columns).
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}
