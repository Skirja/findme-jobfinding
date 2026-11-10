package saved

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// alertEvent is the data of findme.job.alert_triggered.v1.
type alertEvent struct {
	SavedSearchID   uuid.UUID         `json:"saved_search_id"`
	UserID          uuid.UUID         `json:"user_id"`
	JobIDs          []uuid.UUID       `json:"job_ids"`
	AlertFrequency  string            `json:"alert_frequency"`
	SavedSearchName string            `json:"saved_search_name"`
	Jobs            []domain.AlertJob `json:"jobs"`
}

// alert records one alert of a search and publishes its event in tx: the
// job_alerts row (which keeps the jobs from being alerted again), the
// search's last_alert_at and the outbox event (FR-355).
func (s *Service) alert(ctx context.Context, tx Tx, searchID, userID uuid.UUID, name string, f domain.AlertFrequency, jobs []domain.AlertJob) error {
	now := s.now()
	if err := tx.RecordAlert(ctx, searchID, jobs, now); err != nil {
		return err
	}
	ids := make([]uuid.UUID, len(jobs))
	for i, j := range jobs {
		ids[i] = j.ID
	}
	return tx.AddEvent(ctx, outbox.Event{
		Subject: SubjectAlertTriggered, AggregateType: "saved_search", AggregateID: searchID,
		Data: alertEvent{
			SavedSearchID: searchID, UserID: userID, JobIDs: ids, AlertFrequency: string(f),
			SavedSearchName: name, Jobs: jobs,
		},
	})
}

// MatchPostedIn alerts every instant search that a just-posted job
// matches, in the caller's transaction (the consumer of
// findme.job.posted.v1). A search already alerted to the job is skipped, so
// a redelivered event changes nothing. It returns the number of alerts.
func (s *Service) MatchPostedIn(ctx context.Context, tx Tx, jobID uuid.UUID) (int, error) {
	if err := tx.PrepareMatching(ctx); err != nil {
		return 0, err
	}
	matches, err := tx.InstantMatches(ctx, jobID, s.today())
	if err != nil {
		return 0, err
	}
	for _, m := range matches {
		if err := s.alert(ctx, tx, m.SearchID, m.UserID, m.SearchName, domain.AlertInstant, []domain.AlertJob{m.Job}); err != nil {
			return 0, err
		}
	}
	return len(matches), nil
}

// MatchPosted is MatchPostedIn in its own transaction.
func (s *Service) MatchPosted(ctx context.Context, jobID uuid.UUID) (int, error) {
	var n int
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		n, err = s.MatchPostedIn(ctx, tx, jobID)
		return err
	})
	return n, err
}

// windows are the due cut-offs at now.
func (s *Service) windows() Windows {
	now := s.now()
	return Windows{Daily: now.Add(-24 * time.Hour), Weekly: now.Add(-7 * 24 * time.Hour)}
}

// RunDigest sends the daily and weekly digests that are due (FR-355): each
// due search, locked so another replica skips it, gets one alert with its
// newest MaxAlertJobs new matches. A search without new matches is left
// due and checked again on the next run, and so is a search whose digest
// failed (logged). It returns the number of alerts.
func (s *Service) RunDigest(ctx context.Context) (int, error) {
	w := s.windows()
	sent := 0
	after := uuid.Nil
	for {
		var ids []uuid.UUID
		if err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
			var err error
			ids, err = tx.DueSearchIDs(ctx, w, after, s.cfg.DigestBatch)
			return err
		}); err != nil {
			return sent, err
		}
		for _, id := range ids {
			// One failing search must not hold back the others: it is logged
			// and retried on the next run.
			ok, err := s.digest(ctx, id, w)
			if err != nil {
				if ctx.Err() != nil {
					return sent, ctx.Err()
				}
				s.d.Logger.ErrorContext(ctx, "job alert digest of a saved search failed", "saved_search_id", id.String(), "error", err.Error())
				continue
			}
			if ok {
				sent++
			}
		}
		if len(ids) < s.cfg.DigestBatch {
			return sent, nil
		}
		after = ids[len(ids)-1]
	}
}

// digest sends one search's digest in its own transaction.
func (s *Service) digest(ctx context.Context, id uuid.UUID, w Windows) (bool, error) {
	sent := false
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		ds, err := tx.LockDueSearch(ctx, id, w)
		if errors.Is(err, domain.ErrNotFound) {
			return nil // no longer due, or another replica has it
		}
		if err != nil {
			return err
		}
		if err := tx.PrepareMatching(ctx); err != nil {
			return err
		}
		jobs, err := tx.DigestMatches(ctx, ds.ID, s.today(), s.now().Add(-s.cfg.Retention), s.cfg.MaxAlertJobs)
		if err != nil || len(jobs) == 0 {
			return err
		}
		sent = true
		return s.alert(ctx, tx, ds.ID, ds.UserID, ds.Name, ds.Frequency, jobs)
	})
	return sent, err
}

// SweepAlerts deletes the alerts older than the retention (ERD §15).
func (s *Service) SweepAlerts(ctx context.Context) (int64, error) {
	var n int64
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		n, err = tx.DeleteAlertsBefore(ctx, s.now().Add(-s.cfg.Retention))
		return err
	})
	return n, err
}

// Run sends due digests and sweeps old alerts every DigestInterval until
// ctx ends.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(s.cfg.DigestInterval)
	defer t.Stop()
	for {
		if n, err := s.RunDigest(ctx); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			s.d.Logger.ErrorContext(ctx, "job alert digest failed", "error", err.Error())
		} else if n > 0 {
			s.d.Logger.InfoContext(ctx, "job alert digests sent", "count", n)
		}
		if _, err := s.SweepAlerts(ctx); err != nil {
			s.d.Logger.ErrorContext(ctx, "job alert retention failed", "error", err.Error())
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}
