package natsx

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// StartWithRetry starts c, retrying with a doubling delay (at most 30 s)
// while the producer has not created its stream yet (TDD §4.3: the producer
// creates it at startup) or JetStream does not answer, so a consumer's start
// does not depend on the producer's. Any other error (a missing permission,
// a bad configuration) is returned so the service stops and it is noticed.
func (c *Consumer) StartWithRetry(ctx context.Context, logger *slog.Logger) error {
	delay := time.Second
	for {
		err := c.Start(ctx)
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			// Shutting down: the start failed because of it.
			return ctx.Err()
		}
		if !TransientStartError(err) {
			return err
		}
		logger.WarnContext(ctx, "consumer not started; retrying", "durable", c.cfg.Durable, "error", err.Error(), "retry_in", delay.String())
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}
		delay = min(delay*2, 30*time.Second)
	}
}

// TransientStartError reports whether a consumer start may succeed later.
func TransientStartError(err error) bool {
	return errors.Is(err, jetstream.ErrStreamNotFound) || errors.Is(err, nats.ErrNoResponders) ||
		errors.Is(err, nats.ErrTimeout) || errors.Is(err, context.DeadlineExceeded)
}
