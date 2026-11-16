package applications

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/s3x"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// ApplyInput is an apply (FR-331) or, with Quick, a quick apply (FR-332).
type ApplyInput struct {
	Quick          bool
	ResumeID       uuid.UUID
	CoverLetter    *string
	Answers        map[string]string
	IdempotencyKey *string
}

// requestHash fingerprints the body of an apply, so a key sent again with
// another body is told apart from a retry (ADR-0020).
func (in ApplyInput) requestHash() (string, error) {
	b, err := json.Marshal(struct {
		Quick       bool              `json:"quick"`
		ResumeID    uuid.UUID         `json:"resume_id"`
		CoverLetter *string           `json:"cover_letter"`
		Answers     map[string]string `json:"answers"`
	}{in.Quick, in.ResumeID, in.CoverLetter, in.Answers})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

type submittedEvent struct {
	ApplicationID           uuid.UUID `json:"application_id"`
	JobID                   uuid.UUID `json:"job_id"`
	OrganizationID          uuid.UUID `json:"organization_id"`
	UserID                  uuid.UUID `json:"user_id"`
	AppliedAt               time.Time `json:"applied_at"`
	JobTitle                string    `json:"job_title"`
	OrganizationName        string    `json:"organization_name"`
	OrganizationOwnerUserID uuid.UUID `json:"organization_owner_user_id"`
}

// Apply submits an application with an immutable copy of the resume
// (FR-331, FR-332, FR-333, FR-341; TDD §6.1, ADR-0020). A retry with the
// first request's Idempotency-Key and body returns the original.
func (s *Service) Apply(ctx context.Context, a Actor, jobID uuid.UUID, in ApplyInput) (domain.Application, error) {
	if err := seeker(a); err != nil {
		return domain.Application{}, err
	}
	if in.Quick {
		in.CoverLetter, in.Answers = nil, nil
	}
	if in.CoverLetter != nil && strings.TrimSpace(*in.CoverLetter) == "" {
		in.CoverLetter = nil
	}
	if err := domain.ValidateApplyInput(in.CoverLetter, in.Answers); err != nil {
		return domain.Application{}, err
	}
	hash, err := in.requestHash()
	if err != nil {
		return domain.Application{}, err
	}
	if in.IdempotencyKey == nil {
		return s.apply(ctx, a, jobID, in, hash)
	}
	// Copies of one request in flight at the same time (a client retrying a
	// slow apply) share one execution, so the resume is copied once (NFR-410,
	// ADR-0035). A copy that arrives after it finished is a replay through
	// the stored key; across instances the unique index still decides.
	v, err, _ := s.inflight.Do(jobID.String()+"|"+a.UserID.String()+"|"+hash+"|"+*in.IdempotencyKey, func() (any, error) {
		return s.apply(ctx, a, jobID, in, hash)
	})
	if err != nil {
		return domain.Application{}, err
	}
	app, _ := v.(domain.Application)
	return app, nil
}

// apply is Apply for one validated request whose body hashes to hash.
func (s *Service) apply(ctx context.Context, a Actor, jobID uuid.UUID, in ApplyInput, hash string) (domain.Application, error) {
	// Refuse early, before the resume is copied: a second application (or
	// its replay, also after the job closed), then a job that takes no
	// applications.
	var err error
	var (
		replay *domain.Application
		target Target
	)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		prev, err := tx.ApplicationOf(ctx, jobID, a.UserID)
		if errors.Is(err, domain.ErrNotFound) {
			target, err = tx.ApplyTarget(ctx, jobID, domain.JobToday(s.now()))
			return err
		}
		if err != nil {
			return err
		}
		r, err := replayOf(prev, in.IdempotencyKey, hash)
		if err != nil {
			return err
		}
		replay = &r
		return nil
	})
	if err != nil {
		return domain.Application{}, err
	}
	if replay != nil {
		return *replay, nil
	}
	// A campus_only job takes applications from verified students of its
	// campus only (FR-802); everyone else is told it does not exist.
	if target.Audience != nil {
		if err := s.checkCampus(ctx, a.UserID, *target.Audience); err != nil {
			return domain.Application{}, err
		}
	}

	app := domain.Application{
		ID: newID(), JobID: jobID, UserID: a.UserID, Status: domain.AppSubmitted,
		CoverLetter: in.CoverLetter, Answers: in.Answers,
	}
	if in.IdempotencyKey != nil {
		app.IdempotencyKey, app.RequestHash = in.IdempotencyKey, &hash
	}
	app.Resume, err = s.snapshot(ctx, a.UserID, app.ID, in)
	if err != nil {
		if errors.Is(err, domain.ErrUnavailable) {
			s.d.Logger.WarnContext(ctx, "resume snapshot failed", "error", err.Error())
		}
		return domain.Application{}, err
	}

	app.AppliedAt = s.now()
	app.StatusUpdatedAt = app.AppliedAt
	// The job row is locked last (CountApplication re-checks that the job
	// still takes applications), so concurrent applies to one job wait on
	// each other only for that update and the commit, and a second copy of
	// an apply stops at the unique index before it (NFR-410, ADR-0035).
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.InsertApplication(ctx, app); err != nil {
			return err
		}
		if err := tx.AddEvent(ctx, outbox.Event{
			Subject: SubjectApplicationSubmitted, AggregateType: "application", AggregateID: app.ID,
			Data: submittedEvent{
				ApplicationID: app.ID, JobID: jobID, OrganizationID: target.OrganizationID, UserID: a.UserID, AppliedAt: app.AppliedAt,
				JobTitle: target.JobTitle, OrganizationName: target.OrganizationName, OrganizationOwnerUserID: target.OwnerUserID,
			},
		}); err != nil {
			return err
		}
		return tx.CountApplication(ctx, jobID, domain.JobToday(app.AppliedAt))
	})
	if err == nil {
		return app, nil
	}
	// Nothing refers to the copy: remove it. A cancelled request may have
	// failed during COMMIT, after the row was stored, so its copy stays (an
	// orphan is safer than an application without its resume). A
	// concurrent apply that won the race may be a replay of this one.
	if ctx.Err() == nil {
		s.dropSnapshot(ctx, app.Resume.ObjectKey)
	}
	if !errors.Is(err, domain.ErrAlreadyApplied) {
		return domain.Application{}, err
	}
	var won domain.Application
	if rerr := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		prev, err := tx.ApplicationOf(ctx, jobID, a.UserID)
		if err != nil {
			return err
		}
		won, err = replayOf(prev, in.IdempotencyKey, hash)
		return err
	}); rerr != nil {
		return domain.Application{}, rerr
	}
	return won, nil
}

// replayOf answers a second apply: the original application when it
// repeats the first request's key and body, else a conflict.
func replayOf(prev domain.Application, key *string, hash string) (domain.Application, error) {
	if key == nil || prev.IdempotencyKey == nil || *prev.IdempotencyKey != *key {
		return domain.Application{}, domain.ErrAlreadyApplied
	}
	if prev.RequestHash == nil || *prev.RequestHash != hash {
		return domain.Application{}, domain.ErrIdempotencyKeyReused
	}
	return prev, nil
}

// snapshot copies the chosen (or primary) resume into Job's bucket after
// checking its checksum and file type.
func (s *Service) snapshot(ctx context.Context, userID, appID uuid.UUID, in ApplyInput) (domain.ResumeSnapshot, error) {
	var want *uuid.UUID
	if !in.Quick {
		want = &in.ResumeID
	}
	f, err := s.d.Resumes.ApplicationResume(ctx, userID, want)
	if err != nil {
		return domain.ResumeSnapshot{}, err
	}
	body, err := s.d.Files.Download(ctx, f.DownloadURL, s.cfg.MaxResumeBytes)
	if err != nil {
		return domain.ResumeSnapshot{}, err
	}
	sum := sha256.Sum256(body)
	got := hex.EncodeToString(sum[:])
	if !strings.EqualFold(got, f.Checksum) {
		// A transfer that does not match what User stored: retry later.
		s.d.Logger.WarnContext(ctx, "resume snapshot checksum mismatch", "resume_id", f.ID.String())
		return domain.ResumeSnapshot{}, domain.ErrUnavailable
	}
	if _, err := s3x.SniffMagic(bytes.NewReader(body), s3x.ResumeKinds); err != nil {
		return domain.ResumeSnapshot{}, domain.ErrInvalidFile
	}
	key := SnapshotPrefix + appID.String()
	if err := s.d.Files.Put(ctx, key, f.ContentType, body); err != nil {
		return domain.ResumeSnapshot{}, err
	}
	return domain.ResumeSnapshot{SourceID: f.ID, ObjectKey: key, FileName: f.FileName, ContentType: f.ContentType, Checksum: got}, nil
}

// dropSnapshot deletes an unused copy; a failure is only logged.
func (s *Service) dropSnapshot(ctx context.Context, key string) {
	if err := s.d.Files.Delete(context.WithoutCancel(ctx), key); err != nil {
		s.d.Logger.WarnContext(ctx, "resume snapshot cleanup failed", "error", err.Error())
	}
}
