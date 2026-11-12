package talent

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// CandidateView is one talent pool candidate with their current profile.
type CandidateView struct {
	Match
	Profile   CandidateProfile
	AvatarURL *string
}

// CandidatePage is a page of the talent pool.
type CandidatePage struct {
	Items []CandidateView
	Total int64
}

// Search lists the talent pool for an entitled employer (FR-361, FR-363).
// The display data is read fresh from User; a candidate whose profile is
// gone is left out of the page.
func (s *Service) Search(ctx context.Context, a Actor, f Filter) (CandidatePage, error) {
	if f.Q != nil {
		q := strings.TrimSpace(*f.Q)
		if q == "" {
			f.Q = nil
		} else {
			f.Q = &q
		}
	}
	if f.LocationCity != nil {
		c := strings.TrimSpace(*f.LocationCity)
		if c == "" {
			f.LocationCity = nil
		} else {
			f.LocationCity = &c
		}
	}
	var (
		rows []Match
		page CandidatePage
	)
	err := s.employer(ctx, a, func(ctx context.Context, tx Tx, _ domain.Organization) error {
		var err error
		rows, page.Total, err = tx.SearchTalent(ctx, f)
		return err
	})
	if err != nil {
		return CandidatePage{}, err
	}
	if len(rows) == 0 {
		return page, nil
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	pctx, cancel := context.WithTimeout(ctx, s.cfg.ProfileTimeout)
	profiles, err := s.d.Profiles.Candidates(pctx, ids)
	cancel()
	if err != nil {
		return CandidatePage{}, err
	}
	page.Items = make([]CandidateView, 0, len(rows))
	for _, r := range rows {
		p, ok := profiles[r.UserID]
		if !ok {
			continue
		}
		v := CandidateView{Match: r, Profile: p}
		if p.AvatarKey != nil {
			u, err := s.d.Media.AvatarURL(ctx, *p.AvatarKey)
			if err != nil {
				s.d.Logger.WarnContext(ctx, "avatar presign failed", "error", err.Error())
			} else {
				v.AvatarURL = &u
			}
		}
		page.Items = append(page.Items, v)
	}
	return page, nil
}

// InviteRequest is the body of an invitation.
type InviteRequest struct {
	JobID   uuid.UUID
	Message *string
}

// Invite invites a talent pool candidate to apply to one of the caller's
// open jobs (FR-362, FR-363). It is idempotent per organization,
// candidate and job: it reports created false and returns the existing
// invitation unchanged when one is sent, accepted or declined. An expired
// invitation is renewed like a new one (ADR-0028).
func (s *Service) Invite(ctx context.Context, a Actor, userID uuid.UUID, req InviteRequest) (Invitation, bool, error) {
	var (
		org     domain.Organization
		stored  *Invitation
		target  Target
		inv     Invitation
		created bool
		done    bool
	)
	// First pass: the gate, then the stored invitation (a repeat answers
	// with it whatever changed since), then the checks of a new one. A
	// public job is written in the same transaction.
	err := s.employer(ctx, a, func(ctx context.Context, tx Tx, o domain.Organization) error {
		org = o
		if old, err := tx.CandidateInvitationOf(ctx, o.ID, userID, req.JobID); err == nil {
			if old.Effective(s.now()) != StatusExpired {
				inv, done = old, true
				return nil
			}
			stored = &old
		} else if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		msg, err := s.cleanMessage(req.Message)
		if err != nil {
			return err
		}
		if target, err = s.checkInvite(ctx, tx, o.ID, userID, req.JobID); err != nil {
			return err
		}
		inv = s.newInvitation(o.ID, userID, target.JobID, msg, stored)
		if target.Audience != nil {
			return nil
		}
		done = true
		inv, created, err = s.writeInvitation(ctx, tx, inv, stored != nil)
		return err
	})
	if err != nil || done {
		return inv, created, err
	}
	// A campus-only job reaches only the campus's verified students
	// (FR-802); the check runs outside any transaction.
	ok, err := s.d.Campus.CampusAccess(ctx, userID, *target.Audience)
	if err != nil {
		return Invitation{}, false, err
	}
	if !ok {
		return Invitation{}, false, domain.Invalid("job_id", CodeJobNotEligible)
	}
	// Second pass: the job and the candidate are checked again under share
	// locks, so a job closed or a candidate who left the pool during the
	// campus check gets no invitation.
	err = s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		if _, err := s.checkInvite(ctx, tx, org.ID, userID, req.JobID); err != nil {
			return err
		}
		var err error
		inv, created, err = s.writeInvitation(ctx, tx, inv, stored != nil)
		return err
	})
	if err != nil {
		return Invitation{}, false, err
	}
	return inv, created, nil
}

// newInvitation is a sent invitation from now on; a renewal keeps the id
// of the expired one.
func (s *Service) newInvitation(orgID, userID, jobID uuid.UUID, msg *string, expired *Invitation) Invitation {
	now := s.now()
	inv := Invitation{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: orgID, UserID: userID, JobID: jobID, Message: msg,
		Status: StatusSent, CreatedAt: now, ExpiresAt: now.Add(s.cfg.InvitationTTL),
	}
	if expired != nil {
		inv.ID = expired.ID
	}
	return inv
}

// writeInvitation stores a new invitation, or renews the expired one. When
// a concurrent call got there first it returns that invitation with
// created false.
func (s *Service) writeInvitation(ctx context.Context, tx Tx, inv Invitation, renew bool) (Invitation, bool, error) {
	var (
		written bool
		err     error
	)
	if renew {
		written, err = tx.RenewCandidateInvitation(ctx, inv)
	} else {
		written, err = tx.InsertCandidateInvitation(ctx, inv)
	}
	if err != nil || written {
		return inv, written, err
	}
	inv, err = tx.CandidateInvitationOf(ctx, inv.OrganizationID, inv.UserID, inv.JobID)
	return inv, false, err
}

// checkInvite locks and checks the candidate and the job of a new
// invitation: a candidate outside the pool is ErrNotFound, a job that is
// not the organization's or does not accept applications today a
// validation error on job_id.
func (s *Service) checkInvite(ctx context.Context, tx Tx, orgID, userID, jobID uuid.UUID) (Target, error) {
	visible, err := tx.TalentVisible(ctx, userID)
	if err != nil {
		return Target{}, err
	}
	if !visible {
		return Target{}, domain.ErrNotFound
	}
	target, err := tx.InviteTarget(ctx, orgID, jobID, domain.JobToday(s.d.Clock()))
	if errors.Is(err, domain.ErrNotFound) {
		return Target{}, domain.Invalid("job_id", CodeJobNotFound)
	}
	if err != nil {
		return Target{}, err
	}
	if !target.Open {
		return Target{}, domain.Invalid("job_id", CodeJobNotOpen)
	}
	return target, nil
}

// InvitationView is a seeker's invitation with the presigned logo of the
// inviting organization.
type InvitationView struct {
	SeekerInvitation
	LogoURL *string
}

// InvitationPage is a page of the seeker's invitations.
type InvitationPage struct {
	Items []InvitationView
	Total int64
}

func seeker(a Actor) error {
	if a.Role != domain.RoleSeeker {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

func (s *Service) view(ctx context.Context, i SeekerInvitation) InvitationView {
	// An active job past its deadline takes no applications: it is reported
	// expired before the expiry sweep runs (ADR-0028).
	if i.Job.Status == domain.JobActive && i.Job.Deadline != nil && i.Job.Deadline.Before(domain.JobToday(s.now())) {
		i.Job.Status = domain.JobExpired
	}
	v := InvitationView{SeekerInvitation: i}
	if i.Org.LogoKey != nil {
		u, err := s.d.Media.LogoURL(ctx, *i.Org.LogoKey)
		if err != nil {
			s.d.Logger.WarnContext(ctx, "logo presign failed", "error", err.Error())
		} else {
			v.LogoURL = &u
		}
	}
	return v
}

// MyInvitations lists the caller's invitations, newest first (FR-362).
func (s *Service) MyInvitations(ctx context.Context, a Actor, limit, offset int) (InvitationPage, error) {
	if err := seeker(a); err != nil {
		return InvitationPage{}, err
	}
	var (
		rows []SeekerInvitation
		page InvitationPage
	)
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		rows, page.Total, err = tx.SeekerInvitations(ctx, a.UserID, limit, offset)
		return err
	})
	if err != nil {
		return InvitationPage{}, err
	}
	page.Items = make([]InvitationView, len(rows))
	for i, r := range rows {
		page.Items[i] = s.view(ctx, r)
	}
	return page, nil
}

// Respond records the seeker's answer to a sent, unexpired invitation
// (FR-362): accepted or declined. Any other state is ErrConflict; another
// user's invitation is ErrNotFound.
func (s *Service) Respond(ctx context.Context, a Actor, id uuid.UUID, status string) (InvitationView, error) {
	if err := seeker(a); err != nil {
		return InvitationView{}, err
	}
	if status != StatusAccepted && status != StatusDeclined {
		return InvitationView{}, domain.Invalid("status", domain.CodeInvalidValue)
	}
	var out SeekerInvitation
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		inv, err := tx.LockSeekerInvitation(ctx, a.UserID, id)
		if err != nil {
			return err
		}
		now := s.now()
		if inv.Effective(now) != StatusSent {
			return domain.ErrConflict
		}
		if err := tx.SetCandidateInvitationStatus(ctx, id, status, now); err != nil {
			return err
		}
		out, err = tx.SeekerInvitation(ctx, a.UserID, id)
		return err
	})
	if err != nil {
		return InvitationView{}, err
	}
	return s.view(ctx, out), nil
}

// Now is the clock the API uses to report expired invitations.
func (s *Service) Now() time.Time { return s.now() }

// ApplyProfileIn applies findme.user.talent_profile_updated.v1 to the
// projection inside the event consumer's transaction (TDD §4.3); an older
// or repeated version changes nothing. It reports whether the projection
// changed.
func (s *Service) ApplyProfileIn(ctx context.Context, tx Tx, eventID uuid.UUID, p Profile) (bool, error) {
	if !p.Discoverable {
		// A seeker who left the pool keeps no searchable data here.
		p.FullName, p.Headline, p.City, p.EmploymentTypes, p.ExperienceLevels = "", nil, nil, nil, nil
	}
	return tx.ApplyTalentProfile(ctx, p, eventID, s.now())
}

// ForgetUserIn applies findme.user.deleted.v1 inside the event consumer's
// transaction: the user leaves the projection and their invitations are
// erased.
func (s *Service) ForgetUserIn(ctx context.Context, tx Tx, userID uuid.UUID) error {
	return tx.ForgetTalentUser(ctx, userID, s.now())
}
