package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectApplicationStatusChanged tells the seeker an organization moved
// their application (API.md §14, FR-337, FR-338).
const SubjectApplicationStatusChanged = "findme.application.status_changed.v1"

// ApplicationsConsumer reads the application events of Job's stream with
// one durable (S8).
var ApplicationsConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_JOB",
	Durable:  "notification-applications",
	Subjects: []string{SubjectApplicationSubmitted, SubjectApplicationStatusChanged},
}

// maxName is the schema bound of job_title and organization_name.
const maxName = 255

// statusNames are the status words of the messages (id, en).
var statusNames = map[string][2]string{
	"reviewed":    {"sedang ditinjau", "under review"},
	"shortlisted": {"masuk daftar pendek", "shortlisted"},
	"interview":   {"tahap wawancara", "interview"},
	"offered":     {"mendapat tawaran", "offered"},
	"rejected":    {"tidak dilanjutkan", "not selected"},
}

func validName(s string) bool { return s != "" && utf8.RuneCountInString(s) <= maxName }

type statusChangedData struct {
	ApplicationID    uuid.UUID `json:"application_id"`
	JobID            uuid.UUID `json:"job_id"`
	UserID           uuid.UUID `json:"user_id"`
	Status           string    `json:"status"`
	StatusUpdatedAt  time.Time `json:"status_updated_at"`
	JobTitle         string    `json:"job_title"`
	OrganizationName string    `json:"organization_name"`
}

// statusChanged builds the seeker's in-app notification and email
// (FR-338).
func statusChanged(raw []byte) (notify.Request, error) {
	var d statusChangedData
	if err := json.Unmarshal(raw, &d); err != nil || d.ApplicationID == uuid.Nil || d.JobID == uuid.Nil || d.UserID == uuid.Nil ||
		d.StatusUpdatedAt.IsZero() || !validName(d.JobTitle) || !validName(d.OrganizationName) {
		return notify.Request{}, malformed(SubjectApplicationStatusChanged)
	}
	names, ok := statusNames[d.Status]
	if !ok {
		return notify.Request{}, malformed(SubjectApplicationStatusChanged)
	}
	body := "Lamaran kamu untuk " + d.JobTitle + " di " + d.OrganizationName + " sekarang " + names[0] + "."
	return notify.Request{
		UserID: d.UserID, Type: domain.TypeApplicationStatus,
		Title: "Status lamaran diperbarui", Body: &body,
		Data: map[string]any{
			"kind": "application_status_changed", "application_id": d.ApplicationID.String(), "job_id": d.JobID.String(),
			"status": d.Status, "job_title": d.JobTitle, "organization_name": d.OrganizationName,
		},
		Email: &notify.EmailRequest{Template: mail.TemplateApplicationStatus, Data: map[string]string{
			"job_title": d.JobTitle, "organization_name": d.OrganizationName, "status_id": names[0], "status_en": names[1],
			"application_id": d.ApplicationID.String(),
		}},
	}, nil
}

// ApplicationsHandler routes the application events and dispatches them in
// the consumer's transaction. Malformed data is permanent (DLQ).
func ApplicationsHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var (
			reqs []notify.Request
			err  error
		)
		switch ev.Type {
		case SubjectApplicationSubmitted:
			reqs, err = applicationSubmitted(ev.Data)
		case SubjectApplicationStatusChanged:
			var r notify.Request
			r, err = statusChanged(ev.Data)
			reqs = []notify.Request{r}
		default:
			return fmt.Errorf("%w: unexpected subject %q", natsx.ErrPermanent, ev.Type)
		}
		if err != nil {
			return err
		}
		bound := store.Bind(tx)
		for _, r := range reqs {
			if err := svc.Dispatch(ctx, bound, r); err != nil {
				return err
			}
		}
		return nil
	}
}
