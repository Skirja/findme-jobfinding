package eventstransport

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
)

// SubjectOrganizationVerificationUpdated notifies the organization owner
// of an admin verification decision (API.md §14, FR-709, FR-710).
const SubjectOrganizationVerificationUpdated = "findme.organization.verification_updated.v1"

// OrganizationVerificationConsumer is the durable on Job's stream.
var OrganizationVerificationConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_JOB",
	Durable:  "notification-organization-verification",
	Subjects: []string{SubjectOrganizationVerificationUpdated},
}

type verificationUpdated struct {
	OrganizationID uuid.UUID `json:"organization_id"`
	Type           string    `json:"type"`
	OwnerUserID    uuid.UUID `json:"owner_user_id"`
	Status         string    `json:"status"`
	Reason         *string   `json:"reason"`
}

// maxReason is the schema bound of reason.
const maxReason = 2000

// OrganizationVerificationHandler applies the event in the consumer's
// transaction. Malformed data is permanent (DLQ).
func OrganizationVerificationHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var d verificationUpdated
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.OrganizationID == uuid.Nil || d.OwnerUserID == uuid.Nil ||
			(d.Type != "company" && d.Type != "campus") || (d.Status != "verified" && d.Status != "rejected") ||
			(d.Reason != nil && len([]rune(*d.Reason)) > maxReason) {
			return malformed(SubjectOrganizationVerificationUpdated)
		}
		return svc.OnOrganizationVerificationUpdated(ctx, store.Bind(tx), notify.VerificationUpdate{
			OrganizationID: d.OrganizationID, OrganizationType: d.Type, OwnerUserID: d.OwnerUserID,
			Status: d.Status, Reason: d.Reason,
		})
	}
}
