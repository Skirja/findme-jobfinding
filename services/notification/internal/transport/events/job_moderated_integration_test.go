//go:build integration

package eventstransport_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	eventstransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/events"
)

func jobModerated(job, org, owner uuid.UUID, status, reason string) string {
	return `{"job_id":"` + job.String() + `","organization_id":"` + org.String() + `","owner_user_id":"` + owner.String() +
		`","job_title":"Frontend Intern","moderation_status":"` + status + `","reason":"` + reason + `","moderated_at":"2026-11-13T08:00:00Z"}`
}

// TC-ADMIN-713, TC-NOTIF-909: findme.job.moderated.v1 notifies the
// organization owner in-app (system, kind job_moderated) and by email
// exactly once; malformed data is permanent (DLQ).
func TestTC_ADMIN_713_JobModeratedConsumer(t *testing.T) {
	e := newEnv(t)
	owner := uuid.Must(uuid.NewV7())
	if err := e.deliver(t, contacts, eventstransport.ContactsHandler(e.svc, e.store), uuid.Must(uuid.NewV7()),
		eventstransport.SubjectUserRegistered, registered(owner, "owner@example.com", "employer")); err != nil {
		t.Fatal(err)
	}
	if eventstransport.JobModeratedConsumer.Durable != "notification-job-moderated" || eventstransport.JobModeratedConsumer.Stream != "FINDME_JOB" ||
		len(eventstransport.JobModeratedConsumer.Subjects) != 1 || eventstransport.JobModeratedConsumer.Subjects[0] != "findme.job.moderated.v1" {
		t.Fatalf("consumer = %+v", eventstransport.JobModeratedConsumer)
	}
	h := eventstransport.JobModeratedHandler(e.svc, e.store)
	job, org, id := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for range 2 {
		if err := e.deliver(t, eventstransport.JobModeratedConsumer.Durable, h, id, eventstransport.SubjectJobModerated,
			jobModerated(job, org, owner, "rejected", "Lowongan palsu")); err != nil {
			t.Fatal(err)
		}
	}
	var kind, jobID, status, reason, channel string
	err := e.pool.QueryRow(t.Context(), `SELECT data->>'kind', data->>'job_id', data->>'moderation_status', data->>'reason', channel
		FROM notification.notifications WHERE user_id = $1 AND type = 'system' AND data->>'kind' <> 'welcome'`, owner).
		Scan(&kind, &jobID, &status, &reason, &channel)
	if err != nil || kind != "job_moderated" || jobID != job.String() || status != "rejected" || reason != "Lowongan palsu" || channel != "both" {
		t.Fatalf("notification = %q %q %q %q %q, %v", kind, jobID, status, reason, channel, err)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1`, mail.TemplateJobModerated); n != 1 {
		t.Fatalf("moderation emails = %d", n)
	}
	for _, bad := range []string{
		`{`,
		jobModerated(job, org, owner, "approved", "x"),
		jobModerated(job, org, owner, "flagged", ""),
		`{"job_id":"x","organization_id":"` + org.String() + `","owner_user_id":"` + owner.String() + `","job_title":"T","moderation_status":"flagged","reason":"r","moderated_at":"2026-11-13T08:00:00Z"}`,
		`{"job_id":"` + job.String() + `","organization_id":"` + org.String() + `","owner_user_id":"` + owner.String() + `","job_title":"","moderation_status":"flagged","reason":"r","moderated_at":"2026-11-13T08:00:00Z"}`,
	} {
		if err := e.deliver(t, eventstransport.JobModeratedConsumer.Durable, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectJobModerated, bad); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
}
