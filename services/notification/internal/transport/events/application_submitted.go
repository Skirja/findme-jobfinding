package eventstransport

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectApplicationSubmitted tells the seeker and the employer about a new
// application (API.md §14, FR-331; TDD §6.1).
const SubjectApplicationSubmitted = "findme.application.submitted.v1"

type submittedData struct {
	ApplicationID           uuid.UUID `json:"application_id"`
	JobID                   uuid.UUID `json:"job_id"`
	OrganizationID          uuid.UUID `json:"organization_id"`
	UserID                  uuid.UUID `json:"user_id"`
	AppliedAt               time.Time `json:"applied_at"`
	JobTitle                string    `json:"job_title"`
	OrganizationName        string    `json:"organization_name"`
	OrganizationOwnerUserID uuid.UUID `json:"organization_owner_user_id"`
}

// applicationSubmitted builds two in-app notifications and no email
// (ADR-0020): the seeker's confirmation and the organization owner's
// notice of a new applicant.
func applicationSubmitted(raw []byte) ([]notify.Request, error) {
	var d submittedData
	if err := json.Unmarshal(raw, &d); err != nil || d.ApplicationID == uuid.Nil || d.JobID == uuid.Nil || d.UserID == uuid.Nil ||
		d.OrganizationID == uuid.Nil || d.OrganizationOwnerUserID == uuid.Nil || d.AppliedAt.IsZero() ||
		!validName(d.JobTitle) || !validName(d.OrganizationName) {
		return nil, malformed(SubjectApplicationSubmitted)
	}
	data := func(kind string) map[string]any {
		return map[string]any{
			"kind": kind, "application_id": d.ApplicationID.String(), "job_id": d.JobID.String(),
			"organization_id": d.OrganizationID.String(), "job_title": d.JobTitle, "organization_name": d.OrganizationName,
		}
	}
	seekerBody := "Lamaran kamu untuk " + d.JobTitle + " di " + d.OrganizationName + " sudah terkirim."
	ownerBody := "Ada pelamar baru untuk " + d.JobTitle + "."
	return []notify.Request{
		{UserID: d.UserID, Type: domain.TypeApplicationStatus, Title: "Lamaran terkirim", Body: &seekerBody, Data: data("application_submitted")},
		{UserID: d.OrganizationOwnerUserID, Type: domain.TypeApplicationStatus, Title: "Pelamar baru", Body: &ownerBody, Data: data("application_received")},
	}, nil
}
