package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
)

// SubjectJobPosted is consumed from Job's stream (API.md §14).
const SubjectJobPosted = "findme.job.posted.v1"

// JobPostedConsumer marks recommendation lists stale when a job is
// published (FR-606, ADR-0025 §5).
var JobPostedConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_JOB",
	Durable:  "ai-job-posted",
	Subjects: []string{SubjectJobPosted},
}

// Invalidator marks the lists generated before a time stale, inside the
// consumer's transaction.
type Invalidator interface {
	InvalidateRecommendations(ctx context.Context, tx pgx.Tx, postedAt time.Time) error
	InvalidateCampusRecommendations(ctx context.Context, tx pgx.Tx, campus uuid.UUID, postedAt time.Time) error
}

type jobPosted struct {
	JobID      uuid.UUID  `json:"job_id"`
	Visibility string     `json:"visibility"`
	Audience   *uuid.UUID `json:"audience_organization_id"`
	PostedAt   time.Time  `json:"posted_at"`
}

// Visibilities of findme.job.posted.v1.
const (
	visibilityPublic     = "public"
	visibilityCampusOnly = "campus_only"
)

// JobPostedHandler applies findme.job.posted.v1.
func JobPostedHandler(inv Invalidator) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d jobPosted
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.JobID == uuid.Nil || d.PostedAt.IsZero() {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectJobPosted)
		}
		switch {
		case d.Visibility == visibilityPublic:
			return inv.InvalidateRecommendations(ctx, tx, d.PostedAt.UTC())
		case d.Visibility == visibilityCampusOnly && d.Audience != nil:
			// Only the lists of that campus's verified students can change.
			return inv.InvalidateCampusRecommendations(ctx, tx, *d.Audience, d.PostedAt.UTC())
		}
		return nil
	}
}
