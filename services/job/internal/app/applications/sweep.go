package applications

import (
	"context"
	"time"
)

// sweepBatch is how many keys one reference check reads.
const sweepBatch = 500

// SweepSnapshots removes the resume copies that no application refers to
// and that are older than SweepGrace: copies of an apply whose process
// died, or whose cancelled COMMIT did not store the row (ADR-0020). It
// returns how many it removed; a failed delete is logged and retried on the
// next sweep.
func (s *Service) SweepSnapshots(ctx context.Context) (int, error) {
	keys, err := s.d.Files.Stale(ctx, s.now().Add(-s.cfg.SweepGrace))
	if err != nil {
		return 0, err
	}
	removed := 0
	for start := 0; start < len(keys); start += sweepBatch {
		part := keys[start:min(start+sweepBatch, len(keys))]
		var used map[string]bool
		if err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
			var err error
			used, err = tx.ReferencedSnapshots(ctx, part)
			return err
		}); err != nil {
			return removed, err
		}
		for _, k := range part {
			if used[k] {
				continue
			}
			if err := s.d.Files.Delete(ctx, k); err != nil {
				s.d.Logger.WarnContext(ctx, "orphan resume copy not removed", "key", k, "error", err.Error())
				continue
			}
			removed++
		}
	}
	return removed, nil
}

// Run sweeps orphan resume copies every SweepInterval until ctx ends.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(s.cfg.SweepInterval)
	defer t.Stop()
	for {
		if n, err := s.SweepSnapshots(ctx); err != nil {
			s.d.Logger.ErrorContext(ctx, "resume copy sweep failed", "error", err.Error())
		} else if n > 0 {
			s.d.Logger.InfoContext(ctx, "orphan resume copies removed", "count", n)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
