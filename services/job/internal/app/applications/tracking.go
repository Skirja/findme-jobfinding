package applications

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// SeekerView is an application with its job and the job's presigned logo.
type SeekerView struct {
	SeekerApplication
	LogoURL *string
}

// SeekerPage is a page of the seeker's applications.
type SeekerPage struct {
	Items []SeekerView
	Total int64
}

// MyApplications lists the caller's applications (FR-334).
func (s *Service) MyApplications(ctx context.Context, a Actor, f SeekerFilter) (SeekerPage, error) {
	if err := seeker(a); err != nil {
		return SeekerPage{}, err
	}
	var page SeekerPage
	var rows []SeekerApplication
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		rows, page.Total, err = tx.SeekerApplications(ctx, a.UserID, f)
		return err
	})
	if err != nil {
		return SeekerPage{}, err
	}
	page.Items = make([]SeekerView, len(rows))
	for i, r := range rows {
		page.Items[i] = SeekerView{SeekerApplication: r, LogoURL: s.signedLogo(ctx, r.Job.LogoKey)}
	}
	return page, nil
}

// MyApplication reads one of the caller's applications (FR-335); anyone
// else's is ErrNotFound.
func (s *Service) MyApplication(ctx context.Context, a Actor, id uuid.UUID) (SeekerView, error) {
	if err := seeker(a); err != nil {
		return SeekerView{}, err
	}
	var row SeekerApplication
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		row, err = tx.SeekerApplication(ctx, a.UserID, id)
		return err
	})
	if err != nil {
		return SeekerView{}, err
	}
	return SeekerView{SeekerApplication: row, LogoURL: s.signedLogo(ctx, row.Job.LogoKey)}, nil
}

// ResumeDownload presigns the snapshot of an application for its
// applicant or a member of the job's organization (FR-341); anyone else
// gets ErrNotFound, so existence is not leaked.
func (s *Service) ResumeDownload(ctx context.Context, a Actor, id uuid.UUID) (string, time.Time, error) {
	var key string
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		ra, err := tx.ResumeAccess(ctx, id)
		if err != nil {
			return err
		}
		switch {
		case a.Role == domain.RoleSeeker && ra.UserID == a.UserID:
		case a.Role != domain.RoleSeeker:
			if _, ok := domain.TypeForRole(a.Role); !ok {
				return domain.ErrNotFound
			}
			m, err := tx.MemberByUser(ctx, a.UserID)
			if errors.Is(err, domain.ErrNotFound) || (err == nil && m.OrganizationID != ra.OrganizationID) {
				return domain.ErrNotFound
			}
			if err != nil {
				return err
			}
		default:
			return domain.ErrNotFound
		}
		key = ra.Resume.ObjectKey
		return nil
	})
	if err != nil {
		return "", time.Time{}, err
	}
	return s.d.Files.DownloadURL(ctx, key)
}

// ApplicantView is an applicant with their current profile and named
// badges; Profile is nil for a deleted account.
type ApplicantView struct {
	ApplicantRow
	Profile   *Profile
	AvatarURL *string
	// SkillBadges are the applicant's badges, newest first (FR-340).
	SkillBadges []NamedBadge
}

// ApplicantPage is a page of a job's applicants.
type ApplicantPage struct {
	Items []ApplicantView
	Total int64
}

// Applicants lists a job's applicants for members of its organization
// (FR-336, FR-340); another organization's job is ErrNotFound.
func (s *Service) Applicants(ctx context.Context, a Actor, jobID uuid.UUID, f ApplicantFilter) (ApplicantPage, error) {
	var page ApplicantPage
	var rows []ApplicantRow
	err := s.member(ctx, a, func(ctx context.Context, tx Tx, org domain.Organization) error {
		if err := tx.JobOfOrganization(ctx, org.ID, jobID); err != nil {
			return err
		}
		var err error
		rows, page.Total, err = tx.Applicants(ctx, jobID, f)
		return err
	})
	if err != nil {
		return ApplicantPage{}, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	profiles := map[uuid.UUID]Profile{}
	if len(ids) > 0 {
		pctx, cancel := context.WithTimeout(ctx, s.cfg.ProfileTimeout)
		profiles, err = s.d.Profiles.Profiles(pctx, ids)
		cancel()
		if err != nil {
			s.d.Logger.WarnContext(ctx, "applicant profiles unavailable", "error", err.Error())
			return ApplicantPage{}, err
		}
	}
	badges, err := s.nameBadges(ctx, rows)
	if err != nil {
		return ApplicantPage{}, err
	}
	page.Items = make([]ApplicantView, len(rows))
	for i, r := range rows {
		v := ApplicantView{ApplicantRow: r, SkillBadges: badges[i]}
		if p, ok := profiles[r.UserID]; ok {
			v.Profile = &p
			if p.AvatarKey != nil {
				if u, err := s.d.Media.AvatarURL(ctx, *p.AvatarKey); err == nil {
					v.AvatarURL = &u
				} else {
					s.d.Logger.WarnContext(ctx, "avatar presign failed", "error", err.Error())
				}
			}
		}
		page.Items[i] = v
	}
	return page, nil
}

type statusEvent struct {
	ApplicationID    uuid.UUID `json:"application_id"`
	JobID            uuid.UUID `json:"job_id"`
	UserID           uuid.UUID `json:"user_id"`
	Status           string    `json:"status"`
	StatusUpdatedAt  time.Time `json:"status_updated_at"`
	JobTitle         string    `json:"job_title"`
	OrganizationName string    `json:"organization_name"`
}

// TransitionError lists the applications of a bulk change whose status
// cannot move to the target (by their index in the request).
type TransitionError struct {
	Indexes []int
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("invalid status transition at %v", e.Indexes)
}

// Unwrap makes a TransitionError a domain.ErrConflict.
func (e *TransitionError) Unwrap() error { return domain.ErrConflict }

// UpdateStatus moves one application (FR-337); the change emits
// application.status_changed, which emails the seeker (FR-338).
func (s *Service) UpdateStatus(ctx context.Context, a Actor, id uuid.UUID, status domain.ApplicationStatus) (domain.Application, error) {
	out, err := s.BulkUpdateStatus(ctx, a, []uuid.UUID{id}, status)
	var te *TransitionError
	if errors.As(err, &te) {
		return domain.Application{}, domain.ErrConflict
	}
	if err != nil {
		return domain.Application{}, err
	}
	return out[0], nil
}

// BulkUpdateStatus moves several applications of the caller's
// organization at once, all or nothing (FR-339, ADR-0020). An id outside
// the organization makes it ErrNotFound; invalid transitions a
// *TransitionError.
func (s *Service) BulkUpdateStatus(ctx context.Context, a Actor, ids []uuid.UUID, status domain.ApplicationStatus) ([]domain.Application, error) {
	if len(ids) == 0 || len(ids) > domain.MaxBulkStatus || !status.Valid() || status == domain.AppSubmitted {
		return nil, domain.Invalid("status", domain.CodeInvalidValue)
	}
	seen := make(map[uuid.UUID]int, len(ids))
	for i, id := range ids {
		if _, dup := seen[id]; dup {
			return nil, domain.Invalid("application_ids", domain.CodeInvalidValue)
		}
		seen[id] = i
	}
	var out []domain.Application
	err := s.member(ctx, a, func(ctx context.Context, tx Tx, org domain.Organization) error {
		apps, err := tx.LockOrgApplications(ctx, org.ID, ids)
		if err != nil {
			return err
		}
		if len(apps) != len(ids) {
			return domain.ErrNotFound
		}
		var bad []int
		for _, app := range apps {
			if !app.Status.CanMoveTo(status) {
				bad = append(bad, seen[app.ID])
			}
		}
		if len(bad) > 0 {
			slices.Sort(bad)
			return &TransitionError{Indexes: bad}
		}
		now := s.now()
		byID := make(map[uuid.UUID]domain.Application, len(apps))
		for _, app := range apps {
			if err := tx.SetApplicationStatus(ctx, app.ID, status, now); err != nil {
				return err
			}
			if err := tx.AddEvent(ctx, outbox.Event{
				Subject: SubjectApplicationStatusChanged, AggregateType: "application", AggregateID: app.ID,
				Data: statusEvent{
					ApplicationID: app.ID, JobID: app.JobID, UserID: app.UserID, Status: string(status), StatusUpdatedAt: now,
					JobTitle: app.JobTitle, OrganizationName: app.OrganizationName,
				},
			}); err != nil {
				return err
			}
			app.Status, app.StatusUpdatedAt = status, now
			byID[app.ID] = app.Application
		}
		out = make([]domain.Application, len(ids))
		for i, id := range ids {
			out[i] = byID[id]
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ApplySkillProfile applies findme.user.skill_profile_updated.v1 to the
// applicant projection (ERD §12.3); an older or repeated version changes
// nothing. It reports whether the projection changed.
func (s *Service) ApplySkillProfile(ctx context.Context, eventID uuid.UUID, p SkillProfile) (bool, error) {
	var changed bool
	err := s.d.Store.InTx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		changed, err = s.ApplySkillProfileIn(ctx, tx, eventID, p)
		return err
	})
	return changed, err
}

// ApplySkillProfileIn is ApplySkillProfile inside a transaction the caller
// owns: the event consumer's, so the processed_events mark and the
// projection commit together (TDD §4.3).
func (s *Service) ApplySkillProfileIn(ctx context.Context, tx Tx, eventID uuid.UUID, p SkillProfile) (bool, error) {
	return tx.ApplySkillProfile(ctx, p, eventID, s.now())
}
