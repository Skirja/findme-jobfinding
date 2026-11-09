package profile

import (
	"context"
	"time"
)

// Kicker wakes the parse worker; Kick never blocks.
type Kicker struct{ ch chan struct{} }

// NewKicker creates a Kicker.
func NewKicker() *Kicker { return &Kicker{ch: make(chan struct{}, 1)} }

// Kick wakes the worker if it is idle.
func (k *Kicker) Kick() {
	select {
	case k.ch <- struct{}{}:
	default:
	}
}

// RunParser parses pending resumes until ctx ends. It wakes on a kick and
// every interval, so resumes queued by another replica, or whose lease
// expired, are picked up too. Errors are logged; the loop keeps going.
func RunParser(ctx context.Context, s *Service, k *Kicker, interval time.Duration) error {
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		for {
			worked, err := s.ParseNext(ctx)
			if err != nil {
				s.d.Logger.ErrorContext(ctx, "resume parse", "error", err)
			}
			if !worked || err != nil || ctx.Err() != nil {
				break
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-k.ch:
		case <-t.C:
		}
	}
}
