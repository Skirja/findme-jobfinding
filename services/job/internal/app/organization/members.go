package organization

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Members lists the members of the caller's organization (any member).
func (s *Service) Members(ctx context.Context, a Actor) ([]domain.Member, error) {
	var out []domain.Member
	err := s.within(ctx, a, anyMember, false, func(ctx context.Context, sc *scope) error {
		var err error
		out, err = sc.tx.ListMembers(ctx, sc.org.ID)
		return err
	})
	return out, err
}

// RemoveMember removes a member (FR-227; managers only). The owner cannot
// be removed; a member of another organization is ErrNotFound.
func (s *Service) RemoveMember(ctx context.Context, a Actor, memberID uuid.UUID) error {
	return s.within(ctx, a, managers, true, func(ctx context.Context, sc *scope) error {
		m, err := sc.tx.Member(ctx, sc.org.ID, memberID)
		if err != nil {
			return err
		}
		if m.Role == domain.MemberOwner {
			return domain.ErrConflict
		}
		ok, err := sc.tx.DeleteMember(ctx, sc.org.ID, memberID)
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
}

// InviteInput is a member invitation (FR-226).
type InviteInput struct {
	Email string
	Role  domain.MemberRole
	// Locale is the email and link language: en, or id by default.
	Locale string
}

// Invite creates an invitation and emails a single-use link valid for
// InviteTTL (managers only). The role must belong to the organization type.
// An open invitation of the same address is revoked first. The email is
// sent after the commit, with retries; a delivery failure is logged and the
// manager can invite again.
func (s *Service) Invite(ctx context.Context, a Actor, in InviteInput) (domain.Invitation, error) {
	var (
		inv     domain.Invitation
		token   string
		orgName string
	)
	err := s.within(ctx, a, managers, true, func(ctx context.Context, sc *scope) error {
		if !domain.CanInvite(sc.org.Type, in.Role) {
			return domain.Invalid("role", domain.CodeInvalidValue)
		}
		email := domain.NormalizeEmail(in.Email)
		now := s.now()
		if err := sc.tx.RevokeOpenInvitations(ctx, sc.org.ID, email, now); err != nil {
			return err
		}
		pending, err := sc.tx.CountPendingInvitations(ctx, sc.org.ID, now)
		if err != nil {
			return err
		}
		if pending >= s.cfg.MaxPendingInvitations {
			return domain.ErrLimitReached
		}
		token, err = newToken()
		if err != nil {
			return err
		}
		inv = domain.Invitation{
			ID: newID(), OrganizationID: sc.org.ID, Email: email, Role: in.Role, TokenHash: HashToken(token),
			InvitedBy: a.UserID, ExpiresAt: now.Add(s.cfg.InviteTTL), CreatedAt: now,
		}
		orgName = sc.org.Name
		return sc.tx.InsertInvitation(ctx, inv)
	})
	if err != nil {
		return domain.Invitation{}, err
	}
	locale := "id"
	if in.Locale == "en" {
		locale = "en"
	}
	s.send(ctx, Invite{
		To: inv.Email, Locale: locale, OrganizationName: orgName,
		Link:           s.webLink(locale, "/invitations/accept?token="+url.QueryEscape(token)),
		IdempotencyKey: "org-invite:" + inv.TokenHash,
	})
	return inv, nil
}

// Invitations lists the pending invitations (managers only).
func (s *Service) Invitations(ctx context.Context, a Actor) ([]domain.Invitation, error) {
	var out []domain.Invitation
	err := s.within(ctx, a, managers, false, func(ctx context.Context, sc *scope) error {
		var err error
		out, err = sc.tx.PendingInvitations(ctx, sc.org.ID, s.now())
		return err
	})
	return out, err
}

// RevokeInvitation revokes a pending invitation (managers only).
func (s *Service) RevokeInvitation(ctx context.Context, a Actor, id uuid.UUID) error {
	return s.within(ctx, a, managers, false, func(ctx context.Context, sc *scope) error {
		ok, err := sc.tx.RevokePendingInvitation(ctx, sc.org.ID, id, s.now())
		if err != nil {
			return err
		}
		if !ok {
			return domain.ErrNotFound
		}
		return nil
	})
}

// AcceptInvitation joins the caller to the invitation's organization with
// the invited role (FR-226). Holding the emailed token proves the address.
// The account role must match the organization type and the caller must
// not belong to an organization already.
func (s *Service) AcceptInvitation(ctx context.Context, a Actor, token string) (View, error) {
	t, err := orgType(a)
	if err != nil {
		return View{}, err
	}
	var (
		org  domain.Organization
		role domain.MemberRole
	)
	hash := HashToken(token)
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		// Lock order is organization, then invitation, as in Invite (which
		// locks the organization and then updates its invitations); the
		// reverse order could deadlock with a re-invitation.
		found, err := tx.Invitation(ctx, hash)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrInviteInvalid
		}
		if err != nil {
			return err
		}
		o, err := tx.LockOrganization(ctx, found.OrganizationID)
		if errors.Is(err, domain.ErrNotFound) {
			return domain.ErrInviteInvalid
		}
		if err != nil {
			return err
		}
		inv, err := tx.LockInvitation(ctx, hash)
		if err != nil {
			return err
		}
		now := s.now()
		if !inv.Usable(now) {
			return domain.ErrInviteInvalid
		}
		if o.Type != t {
			return domain.ErrRoleNotAllowed
		}
		if err := ensureFree(ctx, tx, a.UserID); err != nil {
			return err
		}
		invited := inv.CreatedAt
		if err := tx.InsertMember(ctx, domain.Member{
			ID: newID(), OrganizationID: o.ID, UserID: a.UserID, Role: inv.Role, InvitedAt: &invited, JoinedAt: &now, CreatedAt: now,
		}); err != nil {
			return err
		}
		org, role = o, inv.Role
		return tx.MarkInvitationAccepted(ctx, inv.ID, a.UserID, now)
	})
	if err != nil {
		return View{}, err
	}
	return s.view(ctx, org, role)
}

// HashToken is the stored form of an invitation token (SHA-256, hex).
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// webLink is an absolute link to a web page in the email's locale (`/en`
// prefix for English).
func (s *Service) webLink(locale, path string) string {
	if locale == "en" {
		path = "/en" + path
	}
	return s.cfg.WebOrigin + path
}

// mailAttempts is how many times an invitation email is tried; the
// idempotency key makes a retry safe if an earlier try was delivered.
const mailAttempts = 3

// send delivers the email in the background, after the response.
func (s *Service) send(ctx context.Context, i Invite) {
	bg := context.WithoutCancel(ctx)
	s.d.Background(func() {
		var err error
		for attempt := range mailAttempts {
			if attempt > 0 {
				time.Sleep(time.Duration(attempt) * s.cfg.MailRetryDelay)
			}
			sendCtx, cancel := context.WithTimeout(bg, 15*time.Second)
			err = s.d.Mailer.SendInvite(sendCtx, i)
			cancel()
			if err == nil {
				return
			}
			if errors.Is(err, ErrPermanent) {
				break
			}
		}
		s.d.Logger.ErrorContext(bg, "send member invitation", "error", err.Error())
	})
}
