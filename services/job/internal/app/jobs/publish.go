package jobs

import (
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// SubjectJobPosted is the event of a published job (API.md §14).
const SubjectJobPosted = "findme.job.posted.v1"

// postedEvent is the data of findme.job.posted.v1
// (contracts/events/job/posted.v1.schema.json).
type postedEvent struct {
	JobID                  uuid.UUID  `json:"job_id"`
	OrganizationID         uuid.UUID  `json:"organization_id"`
	Visibility             string     `json:"visibility"`
	AudienceOrganizationID *uuid.UUID `json:"audience_organization_id"`
	PostedAt               time.Time  `json:"posted_at"`
}

// Publish moves a draft to active with a post entitlement (FR-304, FR-522,
// TDD §6.2). The job row is locked for the whole publish, so concurrent
// publishes of one job run one after another and only the first holds a
// post. Inside the transaction the job is validated again, a post is
// reserved, the job is stored active with findme.job.posted.v1; after the
// commit the reservation is committed (retried in the background when
// Payment does not answer). A failed transaction releases the reservation.
func (s *Service) Publish(ctx context.Context, a Actor, id uuid.UUID) (View, error) {
	var (
		out      domain.Job
		cat      *domain.Category
		reserved bool
		gen      int32
		orgID    uuid.UUID
	)
	err := s.within(ctx, a, func(ctx context.Context, sc scope) error {
		orgID = sc.org.ID
		j, err := sc.tx.LockJob(ctx, sc.org.ID, id)
		if err != nil {
			return err
		}
		if j.Status != domain.JobDraft {
			return domain.ErrConflict
		}
		now := s.now()
		if err := domain.ValidateJob(j); err != nil {
			return err
		}
		if err := domain.ValidateDeadline(j, domain.JobToday(now)); err != nil {
			return err
		}
		if err := checkReferences(ctx, sc, j); err != nil {
			return err
		}
		if err := s.checkPremium(ctx, sc.org.ID, j.IsFeatured, j.IsSponsored); err != nil {
			return err
		}
		gen, err = s.d.Entitlements.Reserve(ctx, sc.org.ID, j.ID, requestKey("job-publish", j.ID.String(), newID().String()))
		if err != nil {
			return err
		}
		reserved = true
		if err := j.Publish(now); err != nil {
			return err
		}
		if err := sc.tx.UpdateJob(ctx, j); err != nil {
			return err
		}
		if err := sc.tx.AddEvent(ctx, outbox.Event{
			Subject: SubjectJobPosted, AggregateType: "job", AggregateID: j.ID,
			Data: postedEvent{
				JobID: j.ID, OrganizationID: j.OrganizationID, Visibility: string(j.Visibility),
				AudienceOrganizationID: j.AudienceOrgID, PostedAt: *j.PostedAt,
			},
		}); err != nil {
			return err
		}
		out = j
		cat, err = category(ctx, sc.tx, j)
		return err
	})
	if err != nil {
		if reserved {
			s.release(orgID, id, gen)
		}
		return View{}, err
	}
	s.commit(ctx, orgID, id, gen)
	return s.view(ctx, out, cat)
}

// release gives a held post back after a failed publish. A failure is
// logged; Payment expires the reservation anyway.
func (s *Service) release(orgID, jobID uuid.UUID, gen int32) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	key := requestKey("job-release", jobID.String(), strconv.Itoa(int(gen)))
	if err := s.d.Entitlements.Release(ctx, orgID, jobID, gen, key); err != nil {
		s.d.Logger.WarnContext(ctx, "release entitlement failed", "job_id", jobID, "generation", gen, "error", err)
	}
}

// commit finalizes the reservation of a stored publish. When Payment does
// not answer, the commit is retried in the background with a doubling
// delay; a refused commit (stale generation) is logged and not retried.
// When the service stops (Run returns), a pending retry makes one last
// attempt at once and Run waits for it, so a deploy does not drop it.
func (s *Service) commit(ctx context.Context, orgID, jobID uuid.UUID, gen int32) {
	key := requestKey("job-commit", jobID.String(), strconv.Itoa(int(gen)))
	err := s.d.Entitlements.Commit(ctx, orgID, jobID, gen, key)
	if err == nil {
		return
	}
	if !errors.Is(err, domain.ErrUnavailable) {
		s.d.Logger.ErrorContext(ctx, "commit entitlement refused", "job_id", jobID, "generation", gen, "error", err)
		return
	}
	s.stopMu.Lock()
	if s.stopped {
		// Run has returned or is draining: nothing would wait for a
		// background retry, so make the last attempt now.
		s.stopMu.Unlock()
		cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.d.Entitlements.Commit(cctx, orgID, jobID, gen, key); err != nil {
			s.d.Logger.Error("commit entitlement not done before shutdown", "job_id", jobID, "generation", gen, "error", err)
		}
		return
	}
	s.pending.Add(1)
	s.stopMu.Unlock()
	s.d.Background(func() {
		defer s.pending.Done()
		delay := s.cfg.CommitRetryDelay
		for range s.cfg.CommitRetries {
			stopping := false
			select {
			case <-time.After(delay):
			case <-s.stop:
				stopping = true
			}
			delay *= 2
			cctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			err := s.d.Entitlements.Commit(cctx, orgID, jobID, gen, key)
			cancel()
			switch {
			case err == nil:
				return
			case !errors.Is(err, domain.ErrUnavailable):
				s.d.Logger.Error("commit entitlement refused", "job_id", jobID, "generation", gen, "error", err)
				return
			case stopping:
				s.d.Logger.Error("commit entitlement not done before shutdown", "job_id", jobID, "generation", gen)
				return
			}
		}
		s.d.Logger.Error("commit entitlement gave up", "job_id", jobID, "generation", gen)
	})
}

// ApplyPlanChange drops the featured and sponsored flags the
// organization's current plan no longer allows (FR-514). It runs on
// findme.subscription.expired.v1 and re-reads the entitlements, so a plan
// that replaced the expired one keeps what it allows.
func (s *Service) ApplyPlanChange(ctx context.Context, orgID uuid.UUID) error {
	e, err := s.d.Entitlements.Get(ctx, orgID)
	if err != nil {
		return err
	}
	if e.Featured && e.Sponsored {
		return nil
	}
	return s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		n, err := tx.ClearPremium(ctx, orgID, !e.Featured, !e.Sponsored, s.now())
		if err == nil && n > 0 {
			s.d.Logger.InfoContext(ctx, "premium flags cleared", "organization_id", orgID, "jobs", n)
		}
		return err
	})
}

// ExpireDue marks active jobs whose application deadline has passed as
// expired; it returns how many changed.
func (s *Service) ExpireDue(ctx context.Context) (int64, error) {
	var n int64
	now := s.now()
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		n, err = tx.ExpireJobs(ctx, domain.JobToday(now), now)
		return err
	})
	return n, err
}

// Run expires due jobs at start and then every ExpiryInterval until ctx
// ends; it then lets pending commit retries make their last attempt and
// waits for them.
func (s *Service) Run(ctx context.Context) error {
	t := time.NewTicker(s.cfg.ExpiryInterval)
	defer t.Stop()
	defer s.drain()
	for {
		if n, err := s.ExpireDue(ctx); err != nil {
			s.d.Logger.ErrorContext(ctx, "expire jobs failed", "error", err)
		} else if n > 0 {
			s.d.Logger.InfoContext(ctx, "jobs expired", "count", n)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-t.C:
		}
	}
}

// drain stops background commit retries: each makes its last attempt at
// once, and drain waits for them. Later commits retry inline (see commit).
func (s *Service) drain() {
	s.stopMu.Lock()
	if !s.stopped {
		s.stopped = true
		close(s.stop)
	}
	s.stopMu.Unlock()
	s.pending.Wait()
}

// MaxActivePage caps a page of ListActive.
const MaxActivePage = 500

// MaxActiveCampuses caps the campus organizations of one ListActive call.
const MaxActiveCampuses = 50

// ListActive pages through active public jobs for AI matching (FR-601).
// The token is the keyset position of the last job of the previous page.
func (s *Service) ListActive(ctx context.Context, since *time.Time, campuses []uuid.UUID, token string, size int) ([]domain.Job, string, error) {
	switch {
	case size <= 0:
		size = 100
	case size > MaxActivePage:
		size = MaxActivePage
	}
	var after *Cursor
	if token != "" {
		c, err := decodeCursor(token)
		if err != nil {
			return nil, "", err
		}
		after = &c
	}
	var out []domain.Job
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.ActiveJobs(ctx, since, after, campuses, size+1)
		return err
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) > size {
		out = out[:size]
		last := out[size-1]
		next = encodeCursor(Cursor{PostedAt: *last.PostedAt, ID: last.ID})
	}
	return out, next, nil
}

func encodeCursor(c Cursor) string {
	return base64.RawURLEncoding.EncodeToString([]byte(strconv.FormatInt(c.PostedAt.UnixMicro(), 10) + "|" + c.ID.String()))
}

func decodeCursor(token string) (Cursor, error) {
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return Cursor{}, ErrBadPageToken
	}
	ts, id, ok := strings.Cut(string(b), "|")
	if !ok {
		return Cursor{}, ErrBadPageToken
	}
	micros, err := strconv.ParseInt(ts, 10, 64)
	if err != nil {
		return Cursor{}, ErrBadPageToken
	}
	u, err := uuid.Parse(id)
	if err != nil {
		return Cursor{}, ErrBadPageToken
	}
	return Cursor{PostedAt: time.UnixMicro(micros).UTC(), ID: u}, nil
}

// Application is one application of a seeker (S8).
type Application struct {
	ID, JobID uuid.UUID
	Status    string
	AppliedAt time.Time
}

// Applications returns the jobs a seeker applied to (FR-601), newest
// first.
func (s *Service) Applications(ctx context.Context, userID uuid.UUID) ([]Application, error) {
	var out []Application
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.SeekerApplicationRefs(ctx, userID)
		return err
	})
	return out, err
}

// JobSummary is the display data of one job for Chat (ADR-0023).
type JobSummary struct {
	ID, OrganizationID uuid.UUID
	Title, Slug        string
	Status             string
	// RequiredSkills, NiceSkills, Visibility and AudienceOrgID serve AI's
	// skill gap against a job (S13, ADR-0025 §13).
	RequiredSkills, NiceSkills []uuid.UUID
	Visibility                 domain.Visibility
	AudienceOrgID              *uuid.UUID
	// Listed is true for an active, non-rejected job of a live
	// organization.
	Listed bool
}

// MaxJobSummaries caps the ids of one JobSummaries call.
const MaxJobSummaries = 100

// JobSummaries returns the display data of jobs for Chat (FR-402,
// FR-403); unknown and deleted jobs are left out.
func (s *Service) JobSummaries(ctx context.Context, ids []uuid.UUID) ([]JobSummary, error) {
	var out []JobSummary
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out, err = tx.JobSummaries(ctx, ids)
		return err
	})
	return out, err
}
