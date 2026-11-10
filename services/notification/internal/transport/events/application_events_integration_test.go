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

// TC-JOB-338: application.status_changed gives the seeker an in-app
// notification and an email, once per event; application.submitted gives
// the seeker and the organization owner an in-app notice; malformed data is
// permanent.
func TestTC_JOB_338_ApplicationConsumer(t *testing.T) {
	e := newEnv(t)
	contactsH := eventstransport.ContactsHandler(e.svc, e.store)
	seeker, owner := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for id, email := range map[uuid.UUID]string{seeker: "budi@example.com", owner: "hr@example.com"} {
		role := "seeker"
		if id == owner {
			role = "employer"
		}
		if err := e.deliver(t, contacts, contactsH, uuid.Must(uuid.NewV7()), eventstransport.SubjectUserRegistered, registered(id, email, role)); err != nil {
			t.Fatal(err)
		}
	}
	h := eventstransport.ApplicationsHandler(e.svc, e.store)
	consumer := eventstransport.ApplicationsConsumer.Durable
	if eventstransport.ApplicationsConsumer.Stream != "FINDME_JOB" {
		t.Fatalf("stream = %s", eventstransport.ApplicationsConsumer.Stream)
	}
	app, job := uuid.NewString(), uuid.NewString()

	changed := `{"application_id":"` + app + `","job_id":"` + job + `","user_id":"` + seeker.String() +
		`","status":"shortlisted","status_updated_at":"2026-11-10T08:00:00Z","job_title":"Frontend Intern","organization_name":"Tech Startup"}`
	id := uuid.Must(uuid.NewV7())
	for range 2 {
		if err := e.deliver(t, consumer, h, id, eventstransport.SubjectApplicationStatusChanged, changed); err != nil {
			t.Fatal(err)
		}
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND type = 'application_status' AND data->>'kind' = 'application_status_changed' AND data->>'status' = 'shortlisted'`, seeker); n != 1 {
		t.Fatalf("status notifications = %d, want 1", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE template_name = $1 AND recipient_email = 'budi@example.com'`, mail.TemplateApplicationStatus); n != 1 {
		t.Fatalf("status emails = %d, want 1", n)
	}

	submitted := `{"application_id":"` + app + `","job_id":"` + job + `","organization_id":"` + uuid.NewString() + `","user_id":"` + seeker.String() +
		`","applied_at":"2026-11-10T07:00:00Z","job_title":"Frontend Intern","organization_name":"Tech Startup","organization_owner_user_id":"` + owner.String() + `"}`
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectApplicationSubmitted, submitted); err != nil {
		t.Fatal(err)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND data->>'kind' = 'application_submitted'`, seeker); n != 1 {
		t.Fatalf("seeker submitted notices = %d", n)
	}
	if n := e.count(t, `SELECT count(*) FROM notification.notifications WHERE user_id = $1 AND data->>'kind' = 'application_received'`, owner); n != 1 {
		t.Fatalf("owner received notices = %d", n)
	}
	// Submitting sends no email (only status changes do, FR-338).
	if n := e.count(t, `SELECT count(*) FROM notification.email_logs WHERE recipient_email = 'hr@example.com'`); n != 1 {
		t.Fatalf("owner emails = %d, want only the welcome", n)
	}

	for _, bad := range []string{`{`, `{"application_id":"` + app + `","status":"hired"}`,
		`{"application_id":"` + app + `","job_id":"` + job + `","user_id":"` + seeker.String() + `","status":"reviewed","status_updated_at":"2026-11-10T08:00:00Z","job_title":"","organization_name":"X"}`} {
		if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectApplicationStatusChanged, bad); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("malformed %q = %v", bad, err)
		}
	}
	if err := e.deliver(t, consumer, h, uuid.Must(uuid.NewV7()), eventstransport.SubjectApplicationSubmitted, `{"application_id":"x"}`); !errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("malformed submitted = %v", err)
	}
}
