package notify

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// Registration is the data of findme.user.registered.v1.
type Registration struct {
	UserID   uuid.UUID
	Email    string
	FullName string
	Role     string
}

// OnUserRegistered builds the delivery-contact projection (ERD §11.2) and
// welcomes every non-admin account in-app and by email.
func (s *Service) OnUserRegistered(ctx context.Context, tx Tx, eventID uuid.UUID, r Registration) error {
	// A registration redelivered after the account's deletion must not
	// re-create its data.
	if erased, err := tx.IsErased(ctx, r.UserID); err != nil || erased {
		return err
	}
	if err := tx.UpsertContact(ctx, r.UserID, r.Email, eventID, s.now()); err != nil {
		return err
	}
	if r.Role == "admin" {
		return nil
	}
	body := "Akun kamu sudah siap. Lengkapi profil untuk mulai memakai FINDME."
	return s.Dispatch(ctx, tx, Request{
		UserID: r.UserID, Type: domain.TypeSystem,
		Title: "Selamat datang di FINDME", Body: &body,
		Data:  map[string]any{"kind": "welcome", "role": r.Role},
		Email: &EmailRequest{Template: mail.TemplateWelcome, Data: map[string]string{"name": r.FullName}},
	})
}

// OnUserDeleted erases the user's notifications, contact and preferences
// (ERD §15.4), cancels its queued emails and leaves a tombstone so late
// events about the user are dropped; email logs expire by schedule.
func (s *Service) OnUserDeleted(ctx context.Context, tx Tx, userID uuid.UUID) error {
	if err := tx.EraseUser(ctx, userID); err != nil {
		return err
	}
	return tx.MarkErased(ctx, userID, s.now())
}

// VerificationUpdate is the data of
// findme.organization.verification_updated.v1.
type VerificationUpdate struct {
	OrganizationID   uuid.UUID
	OrganizationType string
	OwnerUserID      uuid.UUID
	// Status is verified or rejected.
	Status string
	Reason *string
}

// OnOrganizationVerificationUpdated tells the organization owner about the
// admin decision (FR-901 organization_verified, FR-709, FR-710).
func (s *Service) OnOrganizationVerificationUpdated(ctx context.Context, tx Tx, v VerificationUpdate) error {
	data := map[string]any{
		"organization_id": v.OrganizationID.String(), "organization_type": v.OrganizationType, "status": v.Status,
	}
	email := map[string]string{"organization_type": v.OrganizationType}
	r := Request{UserID: v.OwnerUserID, Type: domain.TypeOrganizationVerified, Data: data}
	if v.Status == "verified" {
		data["kind"] = "organization_verified"
		body := "Organisasi kamu kini menampilkan lencana terverifikasi."
		r.Title, r.Body = "Organisasi kamu sudah terverifikasi", &body
		r.Email = &EmailRequest{Template: mail.TemplateOrganizationVerified, Data: email}
	} else {
		data["kind"] = "organization_rejected"
		body := "Perbarui data organisasi lalu ajukan verifikasi lagi."
		if v.Reason != nil {
			data["reason"] = *v.Reason
			email["reason"] = *v.Reason
			body = "Alasan: " + *v.Reason
		}
		r.Title, r.Body = "Verifikasi organisasi ditolak", &body
		r.Email = &EmailRequest{Template: mail.TemplateOrganizationRejected, Data: email}
	}
	return s.Dispatch(ctx, tx, r)
}
