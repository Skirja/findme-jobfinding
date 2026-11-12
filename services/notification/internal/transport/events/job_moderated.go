package eventstransport

import (
	"context"
	"encoding/json"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
)

// SubjectJobModerated tells the organization owner that an admin flagged
// or removed a job (API.md §14, FR-713, ADR-0029 §6).
const SubjectJobModerated = "findme.job.moderated.v1"

// JobModeratedConsumer is the durable on Job's stream (S17).
var JobModeratedConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_JOB",
	Durable:  "notification-job-moderated",
	Subjects: []string{SubjectJobModerated},
}

type jobModerated struct {
	JobID            uuid.UUID `json:"job_id"`
	OrganizationID   uuid.UUID `json:"organization_id"`
	OwnerUserID      uuid.UUID `json:"owner_user_id"`
	JobTitle         string    `json:"job_title"`
	ModerationStatus string    `json:"moderation_status"`
	Reason           string    `json:"reason"`
	ModeratedAt      time.Time `json:"moderated_at"`
}

// Schema bounds of findme.job.moderated.v1.
const (
	maxJobTitle         = 255
	maxModerationReason = 500
)

func (d jobModerated) valid() bool {
	return d.JobID != uuid.Nil && d.OrganizationID != uuid.Nil && d.OwnerUserID != uuid.Nil &&
		d.JobTitle != "" && utf8.RuneCountInString(d.JobTitle) <= maxJobTitle &&
		(d.ModerationStatus == "flagged" || d.ModerationStatus == "rejected") &&
		d.Reason != "" && utf8.RuneCountInString(d.Reason) <= maxModerationReason && !d.ModeratedAt.IsZero()
}

// JobModeratedHandler applies the event in the consumer's transaction.
// Malformed data is permanent (DLQ).
func JobModeratedHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d jobModerated
		if err := json.Unmarshal(ev.Data, &d); err != nil || !d.valid() {
			return malformed(SubjectJobModerated)
		}
		return svc.OnJobModerated(ctx, store.Bind(tx), notify.JobModeration{
			JobID: d.JobID, OrganizationID: d.OrganizationID, OwnerUserID: d.OwnerUserID, JobTitle: d.JobTitle,
			ModerationStatus: d.ModerationStatus, Reason: d.Reason,
		})
	}
}
