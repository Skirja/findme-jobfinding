package notify

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// KindJobModerated is the data.kind of the notification about an admin
// flag or removal of a job; the web app renders it from data.job_title,
// data.moderation_status (flagged or rejected) and data.reason.
const KindJobModerated = "job_moderated"

// JobModeration is the data of findme.job.moderated.v1.
type JobModeration struct {
	JobID          uuid.UUID
	OrganizationID uuid.UUID
	OwnerUserID    uuid.UUID
	JobTitle       string
	// ModerationStatus is flagged or rejected.
	ModerationStatus string
	Reason           string
}

// OnJobModerated tells the organization owner that an admin flagged or
// removed a job (FR-713, ADR-0029 §6): an in-app system notification and
// an email.
func (s *Service) OnJobModerated(ctx context.Context, tx Tx, m JobModeration) error {
	title, statusID, statusEN := "Lowongan kamu ditandai oleh admin", "ditandai", "flagged"
	if m.ModerationStatus == "rejected" {
		title, statusID, statusEN = "Lowongan kamu dihapus oleh admin", "dihapus", "removed"
	}
	body := m.JobTitle + ". Alasan: " + m.Reason
	return s.Dispatch(ctx, tx, Request{
		UserID: m.OwnerUserID, Type: domain.TypeSystem, Title: title, Body: &body,
		Data: map[string]any{
			"kind": KindJobModerated, "job_id": m.JobID.String(), "organization_id": m.OrganizationID.String(),
			"job_title": m.JobTitle, "moderation_status": m.ModerationStatus, "reason": m.Reason,
		},
		Email: &EmailRequest{Template: mail.TemplateJobModerated, Data: map[string]string{
			"job_title": m.JobTitle, "status_id": statusID, "status_en": statusEN, "reason": m.Reason,
		}},
	})
}
