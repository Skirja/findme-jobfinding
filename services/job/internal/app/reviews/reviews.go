package reviews

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Limits of a review (ADR-0032 §3, §5).
const (
	MinRating = 1
	MaxRating = 5
	MaxTitle  = 120
	MinBody   = 20
	MaxBody   = 5000
	MaxReason = 500
)

// Deps are the ports of the service.
type Deps struct {
	Store Store
	Clock func() time.Time
}

// Service implements the company review use cases.
type Service struct {
	d Deps
}

// New builds the service.
func New(d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	return &Service{d: d}
}

// now is the current time at the database's precision (microseconds).
func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

// CreateInput is the body of a new review.
type CreateInput struct {
	Ratings Ratings
	// Title is optional; a blank one is stored as nil.
	Title *string
	Body  string
}

// clean checks and trims the input (ADR-0032 §3).
func (in CreateInput) clean() (CreateInput, error) {
	var fields []domain.FieldError
	add := func(field, code string) { fields = append(fields, domain.FieldError{Field: field, Code: code}) }
	for _, r := range []struct {
		field string
		v     int
	}{
		{"rating_overall", in.Ratings.Overall},
		{"rating_culture", in.Ratings.Culture},
		{"rating_compensation", in.Ratings.Compensation},
		{"rating_work_life_balance", in.Ratings.WorkLifeBalance},
	} {
		if r.v < MinRating || r.v > MaxRating {
			add(r.field, domain.CodeOutOfRange)
		}
	}
	out := CreateInput{Ratings: in.Ratings}
	if in.Title != nil {
		if t := strings.TrimSpace(*in.Title); t != "" {
			if utf8.RuneCountInString(t) > MaxTitle {
				add("title", domain.CodeOutOfRange)
			}
			out.Title = &t
		}
	}
	out.Body = strings.TrimSpace(in.Body)
	switch n := utf8.RuneCountInString(out.Body); {
	case n < MinBody:
		add("body", domain.CodeTooShort)
	case n > MaxBody:
		add("body", domain.CodeOutOfRange)
	}
	if len(fields) > 0 {
		return CreateInput{}, &domain.ValidationError{Fields: fields}
	}
	return out, nil
}

// Create stores a pending review of a company by a seeker (FR-1101). Any
// other role is domain.ErrRoleNotAllowed; a campus, unknown or deleted
// organization domain.ErrNotFound; a seeker without an offered application
// to a job of the company domain.ErrForbidden; a second review of the
// same company domain.ErrDuplicate.
func (s *Service) Create(ctx context.Context, a Actor, orgID uuid.UUID, in CreateInput) (Review, error) {
	if a.Role != domain.RoleSeeker || a.UserID == uuid.Nil {
		return Review{}, domain.ErrRoleNotAllowed
	}
	in, err := in.clean()
	if err != nil {
		return Review{}, err
	}
	var out Review
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.Company(ctx, orgID); err != nil {
			return err
		}
		// The one-review rule comes first: a second review is a duplicate
		// even when the evidence of the first one is gone (ADR-0032 §2).
		switch done, err := tx.HasReview(ctx, orgID, a.UserID); {
		case err != nil:
			return err
		case done:
			return domain.ErrDuplicate
		}
		app, err := tx.OfferedApplication(ctx, orgID, a.UserID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return domain.ErrForbidden
			}
			return err
		}
		out, err = tx.InsertReview(ctx, Review{
			OrganizationID: orgID, UserID: a.UserID, ApplicationID: &app, Ratings: in.Ratings,
			Title: in.Title, Body: in.Body, Status: StatusPending,
		})
		return err
	})
	if err != nil {
		return Review{}, err
	}
	return out, nil
}

// Summary is the rating summary of a company (FR-1103).
type Summary struct {
	Count int64
	// Averages rounded to one decimal; nil without a rating.
	AverageOverall, AverageCulture, AverageCompensation, AverageWorkLifeBalance *float64
	// Distribution counts the overall ratings 1-5 (index 0 is rating 1).
	Distribution [5]int64
}

func average(a Agg) *float64 {
	if a.N == 0 {
		return nil
	}
	v := math.Round(float64(a.Sum)*10/float64(a.N)) / 10
	return &v
}

// Summarize turns the aggregates into the summary: averages rounded to one
// decimal (half away from zero), nil for a rating nobody gave.
func Summarize(t Totals) Summary {
	return Summary{
		Count:                  t.Count,
		AverageOverall:         average(t.Overall),
		AverageCulture:         average(t.Culture),
		AverageCompensation:    average(t.Compensation),
		AverageWorkLifeBalance: average(t.WorkLifeBalance),
		Distribution:           t.Distribution,
	}
}

// PublicPage is the rating summary and one page of approved reviews.
type PublicPage struct {
	Summary Summary
	Reviews []Review
}

// List returns the rating summary over every approved review of a company
// and one page of them, newest first (FR-1102, FR-1103). A campus,
// unknown or deleted organization is domain.ErrNotFound. It needs no
// caller.
func (s *Service) List(ctx context.Context, orgID uuid.UUID, limit, offset int) (PublicPage, error) {
	var out PublicPage
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if err := tx.Company(ctx, orgID); err != nil {
			return err
		}
		t, err := tx.ApprovedTotals(ctx, orgID)
		if err != nil {
			return err
		}
		out.Summary = Summarize(t)
		out.Reviews, err = tx.ApprovedReviews(ctx, orgID, limit, offset)
		return err
	})
	if err != nil {
		return PublicPage{}, err
	}
	return out, nil
}

// authorize lets only an identified admin through.
func authorize(a Actor) error {
	if a.Role != domain.RoleAdmin || a.UserID == uuid.Nil {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// AdminPage is one page of the moderation queue.
type AdminPage struct {
	Items []AdminReview
	// Next is the offset of the next page; empty on the last page.
	Next  string
	Total int64
}

// ListForModeration lists reviews for the moderation queue, oldest first
// (FR-1104). An empty status means pending.
func (s *Service) ListForModeration(ctx context.Context, a Actor, f Filter, p Page) (AdminPage, error) {
	if err := authorize(a); err != nil {
		return AdminPage{}, err
	}
	if f.Status == "" {
		f.Status = StatusPending
	}
	if !f.Status.valid() {
		return AdminPage{}, domain.Invalid("status", domain.CodeInvalidValue)
	}
	var out AdminPage
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		out.Items, out.Total, err = tx.ListForModeration(ctx, f, p)
		return err
	})
	if err != nil {
		return AdminPage{}, err
	}
	if end := p.Offset + len(out.Items); len(out.Items) > 0 && int64(end) < out.Total {
		out.Next = strconv.Itoa(end)
	}
	return out, nil
}

// Decision is the admin decision on a review.
type Decision string

// Decisions (ADR-0032 §5).
const (
	DecisionApprove Decision = "approve"
	DecisionReject  Decision = "reject"
)

// transition is the status a decision leads to from from, or false when
// the decision does not apply: approve from pending or rejected, reject
// from pending or approved.
func transition(from Status, d Decision) (Status, bool) {
	switch d {
	case DecisionApprove:
		return StatusApproved, from == StatusPending || from == StatusRejected
	case DecisionReject:
		return StatusRejected, from == StatusPending || from == StatusApproved
	}
	return "", false
}

// Moderate approves or rejects a review (FR-1104) and returns it with the
// status it had before, read under the same row lock as the update. The
// reject reason is required (1-500 characters after trimming) and is not
// stored here: Admin logs it. A decision that does not apply is
// domain.ErrConflict; an unknown review domain.ErrNotFound.
func (s *Service) Moderate(ctx context.Context, a Actor, id uuid.UUID, d Decision, reason string) (AdminReview, Status, error) {
	if err := authorize(a); err != nil {
		return AdminReview{}, "", err
	}
	if d != DecisionApprove && d != DecisionReject {
		return AdminReview{}, "", domain.Invalid("decision", domain.CodeInvalidValue)
	}
	if d == DecisionReject {
		t := strings.TrimSpace(reason)
		switch {
		case t == "":
			return AdminReview{}, "", domain.Invalid("reason", domain.CodeRequired)
		case utf8.RuneCountInString(t) > MaxReason:
			return AdminReview{}, "", domain.Invalid("reason", domain.CodeOutOfRange)
		}
	}
	now := s.now()
	var (
		r    AdminReview
		prev Status
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		if r, err = tx.LockReview(ctx, id); err != nil {
			return err
		}
		prev = r.Status
		next, ok := transition(r.Status, d)
		if !ok {
			return domain.ErrConflict
		}
		by := a.UserID
		r.Status, r.ModeratedBy, r.ModeratedAt, r.UpdatedAt = next, &by, &now, now
		return tx.SetStatus(ctx, r.Review)
	})
	if err != nil {
		return AdminReview{}, "", err
	}
	return r, prev, nil
}

// Int32 narrows a rating, checked to be 1-5, for a response or a message.
func Int32(v int) int32 {
	return int32(min(max(v, 0), MaxRating))
}
