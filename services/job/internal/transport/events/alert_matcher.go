package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
)

// SubjectJobPosted is a published job (API.md §14, FR-304).
const SubjectJobPosted = "findme.job.posted.v1"

// AlertMatcherConsumer reads Job's own published jobs for the instant
// alerts of saved searches (FR-355, ADR-0021).
var AlertMatcherConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_JOB",
	Durable:  "job-alert-matcher",
	Subjects: []string{SubjectJobPosted},
}

// InstantMatcher alerts the instant searches a posted job matches.
type InstantMatcher interface {
	MatchPostedIn(ctx context.Context, tx saved.Tx, jobID uuid.UUID) (int, error)
}

// SavedBinder binds the saved store to the consumer's transaction.
type SavedBinder interface {
	Bind(tx pgx.Tx) saved.Tx
}

// AlertMatcherHandler records the instant alerts of a posted job and their
// events in the consumer's transaction, together with the processed_events
// mark (TDD §4.3). A campus_only job is not alerted until S10. Malformed
// data is permanent (DLQ).
func AlertMatcherHandler(svc InstantMatcher, store SavedBinder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d struct {
			JobID      uuid.UUID `json:"job_id"`
			Visibility string    `json:"visibility"`
		}
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.JobID == uuid.Nil || d.Visibility == "" {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectJobPosted)
		}
		if d.Visibility != "public" {
			return nil
		}
		_, err := svc.MatchPostedIn(ctx, store.Bind(tx), d.JobID)
		return err
	}
}
