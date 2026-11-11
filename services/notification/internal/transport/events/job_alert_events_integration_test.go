//go:build integration

package eventstransport_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
	eventstransport "github.com/Skirja/findme-jobfinding/services/notification/internal/transport/events"
)

func alertEvent(user uuid.UUID, search string, jobs ...[3]string) string {
	ids := make([]string, len(jobs))
	items := make([]string, len(jobs))
	for i, j := range jobs {
		ids[i] = `"` + j[0] + `"`
		items[i] = `{"id":"` + j[0] + `","slug":"` + j[1] + `","title":"` + j[2] + `","organization_name":"Tech Startup"}`
	}
	return `{"saved_search_id":"` + search + `","user_id":"` + user.String() + `","job_ids":[` + strings.Join(ids, ",") +
		`],"alert_frequency":"daily","saved_search_name":"Frontend Jakarta","jobs":[` + strings.Join(items, ",") + `]}`
}

// TC-JOB-355: job.alert_triggered gives the seeker a job_alert in-app
// notification and email once per event; the job_alerts preference turns
// both off; malformed data is permanent.
func TestTC_JOB_355_JobAlertConsumer(t *testing.T) {
	e := newEnv(t)
	contactsH := eventstransport.ContactsHandler(e.svc, e.store)
	seeker, quiet := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for id, email := range map[uuid.UUID]string{seeker: "budi@example.com", quiet: "sari@example.com"} {
		if err := e.deliver(t, contacts, contactsH, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, registered(id, email, "seeker")); err != nil {
			t.Fatal(err)
		}
	}
	if eventstransport.JobAlertConsumer.Stream != "FINDME_JOB" {
		t.Fatalf("stream = %s", eventstransport.JobAlertConsumer.Stream)
	}
	h := eventstransport.JobAlertHandler(e.svc, e.store)
	consumer := eventstransport.JobAlertConsumer.Durable
	search := uuid.NewString()
	one, two := uuid.NewString(), uuid.NewString()

	ev := alertEvent(seeker, search, [3]string{one, "frontend-intern-tech", "Frontend Intern"}, [3]string{two, "ui-intern-tech", "UI Intern"})
	id := uuid.Must(uuid.NewV7())
	for range 2 {
		if err := e.deliver(t, consumer, h, id, eventstransport.SubjectJobAlertTriggered, ev); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND type = 'job_alert' AND data->>'kind' = 'job_alert'
		AND data->>'saved_search_id' = $2 AND jsonb_array_length(data->'jobs') = 2`, seeker, search); n != 1 {
		t.Fatalf("alert notifications = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1 AND recipient_email = 'budi@example.com'`, mail.TemplateJobAlert); n != 1 {
		t.Fatalf("alert emails = %d, want 1", n)
	}
	// The subject names the first job and counts the others (both languages).
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1 AND recipient_email = 'budi@example.com'
		AND subject = 'Lowongan baru untuk pencarian kamu: Frontend Intern dan 1 lainnya / New jobs for your saved search: Frontend Intern and 1 more'`,
		mail.TemplateJobAlert); n != 1 {
		t.Fatalf("alert subject not as expected")
	}

	// The job_alerts preference turns the notice and the email off.
	off := false
	if _, err := e.svc.UpdatePreferences(t.Context(), quiet, domain.PreferencesPatch{JobAlerts: &off}); err != nil {
		t.Fatal(err)
	}
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectJobAlertTriggered,
		alertEvent(quiet, search, [3]string{one, "frontend-intern-tech", "Frontend Intern"})); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND type = 'job_alert'`, quiet); n != 0 {
		t.Fatalf("quiet notifications = %d", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1 AND recipient_email = 'sari@example.com'`, mail.TemplateJobAlert); n != 0 {
		t.Fatalf("quiet emails = %d", n)
	}

	for _, bad := range []string{`{`,
		`{"saved_search_id":"` + search + `","user_id":"` + seeker.String() + `","job_ids":[],"alert_frequency":"daily","saved_search_name":"x","jobs":[]}`,
		strings.Replace(ev, `"daily"`, `"hourly"`, 1),
		strings.Replace(ev, `"Frontend Jakarta"`, `""`, 1),
		strings.Replace(ev, `"title":"UI Intern"`, `"title":""`, 1),
		strings.Replace(ev, `"slug":"ui-intern-tech"`, `"slug":"../seeker/settings"`, 1),
	} {
		if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectJobAlertTriggered, bad); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
}
