package notify_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// TC-ADMIN-713: a flagged or removed job notifies the organization owner
// in-app (type system, kind job_moderated) and by email; without a contact
// the notification is in-app only.
func TestTC_ADMIN_713_JobModeratedNotifiesOwner(t *testing.T) {
	e := newEnv(t)
	owner := uuid.Must(uuid.NewV7())
	e.register(t, owner, "owner@example.com", "employer")
	job, org := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	e.tx(t, func(ctx context.Context, tx notify.Tx) error {
		return e.svc.OnJobModerated(ctx, tx, notify.JobModeration{
			JobID: job, OrganizationID: org, OwnerUserID: owner, JobTitle: "Frontend Intern",
			ModerationStatus: "rejected", Reason: "Lowongan palsu",
		})
	})
	ns := e.store.NotificationsOf(owner)
	if len(ns) != 2 {
		t.Fatalf("notifications = %+v", ns)
	}
	n := ns[1]
	if n.Type != domain.TypeSystem || n.Data["kind"] != notify.KindJobModerated || n.Data["job_id"] != job.String() ||
		n.Data["organization_id"] != org.String() || n.Data["job_title"] != "Frontend Intern" ||
		n.Data["moderation_status"] != "rejected" || n.Data["reason"] != "Lowongan palsu" || n.Channel != domain.ChannelBoth ||
		n.Title == "" || n.Body == nil {
		t.Fatalf("notification = %+v", n)
	}
	em := e.store.Emails()
	if len(em) != 2 || em[1].Template != mail.TemplateJobModerated || em[1].Recipient != "owner@example.com" {
		t.Fatalf("emails = %+v", em)
	}

	stranger := uuid.Must(uuid.NewV7())
	e.tx(t, func(ctx context.Context, tx notify.Tx) error {
		return e.svc.OnJobModerated(ctx, tx, notify.JobModeration{
			JobID: job, OrganizationID: org, OwnerUserID: stranger, JobTitle: "Frontend Intern",
			ModerationStatus: "flagged", Reason: "Cek gaji",
		})
	})
	ns = e.store.NotificationsOf(stranger)
	if len(ns) != 1 || ns[0].Data["moderation_status"] != "flagged" || ns[0].Channel != domain.ChannelInApp || len(e.store.Emails()) != 2 {
		t.Fatalf("without contact = %+v", ns)
	}
}
