package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectJobAlertTriggered tells a seeker that new jobs match a saved
// search (API.md §14, FR-355). Job decides the match and the frequency;
// Notification only delivers (ADR-0021).
const SubjectJobAlertTriggered = "findme.job.alert_triggered.v1"

// JobAlertConsumer reads the job alerts of Job's stream (S9).
var JobAlertConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_JOB",
	Durable:  "notification-job-alerts",
	Subjects: []string{SubjectJobAlertTriggered},
}

// jobSlug is the shape of a job slug (contracts/openapi/job/search.yaml); the
// email link is built from it.
var jobSlug = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Schema bounds of the alert event.
const (
	maxAlertJobs       = 20
	maxSavedSearchName = 100
)

type alertJob struct {
	ID               uuid.UUID `json:"id"`
	Slug             string    `json:"slug"`
	Title            string    `json:"title"`
	OrganizationName string    `json:"organization_name"`
}

type alertData struct {
	SavedSearchID   uuid.UUID   `json:"saved_search_id"`
	UserID          uuid.UUID   `json:"user_id"`
	JobIDs          []uuid.UUID `json:"job_ids"`
	AlertFrequency  string      `json:"alert_frequency"`
	SavedSearchName string      `json:"saved_search_name"`
	Jobs            []alertJob  `json:"jobs"`
}

func (d alertData) valid() bool {
	if d.SavedSearchID == uuid.Nil || d.UserID == uuid.Nil || len(d.Jobs) == 0 || len(d.Jobs) > maxAlertJobs ||
		len(d.JobIDs) != len(d.Jobs) || d.SavedSearchName == "" || utf8.RuneCountInString(d.SavedSearchName) > maxSavedSearchName {
		return false
	}
	switch d.AlertFrequency {
	case "instant", "daily", "weekly":
	default:
		return false
	}
	for i, j := range d.Jobs {
		if j.ID == uuid.Nil || j.ID != d.JobIDs[i] || !validName(j.Slug) || !jobSlug.MatchString(j.Slug) || !validName(j.Title) || !validName(j.OrganizationName) {
			return false
		}
	}
	return true
}

// jobAlert builds the seeker's job_alert notification and email.
func jobAlert(raw []byte) (notify.Request, error) {
	var d alertData
	if err := json.Unmarshal(raw, &d); err != nil || !d.valid() {
		return notify.Request{}, malformed(SubjectJobAlertTriggered)
	}
	titles := make([]string, len(d.Jobs))
	jobs := make([]map[string]string, len(d.Jobs))
	for i, j := range d.Jobs {
		titles[i] = j.Title + " (" + j.OrganizationName + ")"
		jobs[i] = map[string]string{"id": j.ID.String(), "slug": j.Slug, "title": j.Title, "organization_name": j.OrganizationName}
	}
	count := strconv.Itoa(len(d.Jobs))
	body := count + " lowongan baru cocok dengan pencarian \"" + d.SavedSearchName + "\": " + strings.Join(titles, ", ") + "."
	email := map[string]string{
		"saved_search_name": d.SavedSearchName, "count": count, "job_list": strings.Join(titles, "; "),
	}
	// The subject names the first job; more jobs are counted.
	first := d.Jobs[0].Title
	email["headline_id"], email["headline_en"] = first, first
	if more := len(d.Jobs) - 1; more > 0 {
		email["headline_id"] = first + " dan " + strconv.Itoa(more) + " lainnya"
		email["headline_en"] = first + " and " + strconv.Itoa(more) + " more"
	}
	if len(d.Jobs) == 1 {
		email["job_slug"] = d.Jobs[0].Slug
	}
	return notify.Request{
		UserID: d.UserID, Type: domain.TypeJobAlert,
		Title: "Lowongan baru untuk pencarian kamu", Body: &body,
		Data: map[string]any{
			"kind": "job_alert", "saved_search_id": d.SavedSearchID.String(), "saved_search_name": d.SavedSearchName,
			"alert_frequency": d.AlertFrequency, "jobs": jobs,
		},
		Email: &notify.EmailRequest{Template: mail.TemplateJobAlert, Data: email},
	}, nil
}

// JobAlertHandler dispatches a job alert in the consumer's transaction.
// The job_alerts preference (FR-907) applies in Dispatch. Malformed data is
// permanent (DLQ).
func JobAlertHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		if ev.Type != SubjectJobAlertTriggered {
			return fmt.Errorf("%w: unexpected subject %q", natsx.ErrPermanent, ev.Type)
		}
		r, err := jobAlert(ev.Data)
		if err != nil {
			return err
		}
		return svc.Dispatch(ctx, store.Bind(tx), r)
	}
}
