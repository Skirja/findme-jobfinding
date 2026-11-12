package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// TalentStore implements talent.Store over the job schema.
type TalentStore struct{ s *Store }

// NewTalentStore builds a TalentStore over pool.
func NewTalentStore(pool *pgxpool.Pool) *TalentStore {
	return &TalentStore{s: NewStore(pool)}
}

// InTx implements talent.Store.
func (t *TalentStore) InTx(ctx context.Context, fn func(ctx context.Context, tx talent.Tx) error) error {
	return t.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, t.s.repo(tx))
	})
}

// Bind returns the talent Tx over a transaction the caller owns (the event
// consumer's).
func (t *TalentStore) Bind(tx pgx.Tx) talent.Tx { return t.s.repo(tx) }

var _ talent.Tx = (*txRepo)(nil)

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// likeText makes LIKE wildcards in a search term literal (the escaping of
// the campus search).
func likeText(q *string) *string {
	if q == nil {
		return nil
	}
	p := campusLike.Replace(*q)
	return &p
}

func uuidText(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

// SearchTalent implements talent.Tx.
func (r *txRepo) SearchTalent(ctx context.Context, f talent.Filter) ([]talent.Match, int64, error) {
	rows, err := r.q.SearchTalent(ctx, sqlc.SearchTalentParams{
		Q: likeText(f.Q), SkillID: uuidText(f.SkillID), BadgeSkillID: uuidText(f.BadgeSkillID), MinAtsScore: f.MinAtsScore,
		LocationCity: f.LocationCity, EmploymentType: f.EmploymentType, ExperienceLevel: f.ExperienceLevel,
		PageLimit: toInt32(f.Limit), PageOffset: toInt32(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]talent.Match, len(rows))
	var total int64
	for i, row := range rows {
		out[i] = talent.Match{UserID: row.UserID}
		if row.AtsScore != nil {
			v := int32(*row.AtsScore)
			out[i].AtsScore = &v
		}
		total = row.Total
	}
	return out, total, nil
}

// TalentVisible implements talent.Tx: a user without a projection row is
// not in the pool.
func (r *txRepo) TalentVisible(ctx context.Context, userID uuid.UUID) (bool, error) {
	v, err := r.q.TalentVisible(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return v, err
}

// InviteTarget implements talent.Tx.
func (r *txRepo) InviteTarget(ctx context.Context, orgID, jobID uuid.UUID, today time.Time) (talent.Target, error) {
	row, err := r.q.InviteTarget(ctx, sqlc.InviteTargetParams{ID: jobID, OrganizationID: orgID, Today: today})
	if err != nil {
		return talent.Target{}, notFound(err)
	}
	return talent.Target{JobID: row.ID, Open: row.Open, Audience: row.AudienceOrganizationID}, nil
}

func invitation(id, org, user, job uuid.UUID, msg *string, status string, created, expires time.Time) talent.Invitation {
	return talent.Invitation{
		ID: id, OrganizationID: org, UserID: user, JobID: job, Message: msg, Status: status, CreatedAt: created, ExpiresAt: expires,
	}
}

// InsertCandidateInvitation implements talent.Tx.
func (r *txRepo) InsertCandidateInvitation(ctx context.Context, inv talent.Invitation) (bool, error) {
	_, err := r.q.InsertCandidateInvitation(ctx, sqlc.InsertCandidateInvitationParams{
		ID: inv.ID, OrganizationID: inv.OrganizationID, UserID: inv.UserID, JobID: inv.JobID, Message: inv.Message,
		CreatedAt: inv.CreatedAt, ExpiresAt: inv.ExpiresAt,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return err == nil, err
}

// RenewCandidateInvitation implements talent.Tx.
func (r *txRepo) RenewCandidateInvitation(ctx context.Context, inv talent.Invitation) (bool, error) {
	n, err := r.q.RenewCandidateInvitation(ctx, sqlc.RenewCandidateInvitationParams{
		ID: inv.ID, Message: inv.Message, CreatedAt: inv.CreatedAt, ExpiresAt: inv.ExpiresAt,
	})
	return n > 0, err
}

// CandidateInvitationOf implements talent.Tx.
func (r *txRepo) CandidateInvitationOf(ctx context.Context, orgID, userID, jobID uuid.UUID) (talent.Invitation, error) {
	i, err := r.q.CandidateInvitationOf(ctx, sqlc.CandidateInvitationOfParams{OrganizationID: orgID, UserID: userID, JobID: jobID})
	if err != nil {
		return talent.Invitation{}, notFound(err)
	}
	return invitation(i.ID, i.OrganizationID, i.UserID, i.JobID, i.Message, i.Status, i.CreatedAt, i.ExpiresAt), nil
}

// SeekerInvitations implements talent.Tx.
func (r *txRepo) SeekerInvitations(ctx context.Context, userID uuid.UUID, limit, offset int) ([]talent.SeekerInvitation, int64, error) {
	rows, err := r.q.SeekerInvitations(ctx, sqlc.SeekerInvitationsParams{UserID: userID, PageLimit: toInt32(limit), PageOffset: toInt32(offset)})
	if err != nil {
		return nil, 0, err
	}
	out := make([]talent.SeekerInvitation, len(rows))
	var total int64
	for k, i := range rows {
		out[k] = talent.SeekerInvitation{
			Invitation: invitation(i.ID, i.OrganizationID, i.UserID, i.JobID, i.Message, i.Status, i.CreatedAt, i.ExpiresAt),
			Job:        talent.JobRef{Slug: i.JobSlug, Title: i.JobTitle, Status: domain.JobStatus(i.JobStatus)},
			Org:        talent.OrgRef{Name: i.OrgName, Slug: i.OrgSlug, LogoKey: i.OrgLogoKey},
			Applied:    i.Applied,
		}
		total = i.Total
	}
	return out, total, nil
}

// SeekerInvitation implements talent.Tx.
func (r *txRepo) SeekerInvitation(ctx context.Context, userID, id uuid.UUID) (talent.SeekerInvitation, error) {
	i, err := r.q.SeekerInvitation(ctx, sqlc.SeekerInvitationParams{ID: id, UserID: userID})
	if err != nil {
		return talent.SeekerInvitation{}, notFound(err)
	}
	return talent.SeekerInvitation{
		Invitation: invitation(i.ID, i.OrganizationID, i.UserID, i.JobID, i.Message, i.Status, i.CreatedAt, i.ExpiresAt),
		Job:        talent.JobRef{Slug: i.JobSlug, Title: i.JobTitle, Status: domain.JobStatus(i.JobStatus)},
		Org:        talent.OrgRef{Name: i.OrgName, Slug: i.OrgSlug, LogoKey: i.OrgLogoKey},
		Applied:    i.Applied,
	}, nil
}

// LockSeekerInvitation implements talent.Tx.
func (r *txRepo) LockSeekerInvitation(ctx context.Context, userID, id uuid.UUID) (talent.Invitation, error) {
	i, err := r.q.LockSeekerInvitation(ctx, sqlc.LockSeekerInvitationParams{ID: id, UserID: userID})
	if err != nil {
		return talent.Invitation{}, notFound(err)
	}
	return invitation(i.ID, i.OrganizationID, i.UserID, i.JobID, i.Message, i.Status, i.CreatedAt, i.ExpiresAt), nil
}

// SetCandidateInvitationStatus implements talent.Tx.
func (r *txRepo) SetCandidateInvitationStatus(ctx context.Context, id uuid.UUID, status string, at time.Time) error {
	return r.q.SetCandidateInvitationStatus(ctx, sqlc.SetCandidateInvitationStatusParams{ID: id, Status: status, RespondedAt: &at})
}

// ApplyTalentProfile implements talent.Tx.
func (r *txRepo) ApplyTalentProfile(ctx context.Context, p talent.Profile, eventID uuid.UUID, at time.Time) (bool, error) {
	types, err := toJSON(nonNilStrings(p.EmploymentTypes))
	if err != nil {
		return false, err
	}
	levels, err := toJSON(nonNilStrings(p.ExperienceLevels))
	if err != nil {
		return false, err
	}
	var name *string
	if p.FullName != "" {
		name = &p.FullName
	}
	n, err := r.q.ApplyTalentProfile(ctx, sqlc.ApplyTalentProfileParams{
		UserID: p.UserID, TalentVisible: p.Discoverable, FullName: name, Headline: p.Headline, LocationCity: p.City,
		EmploymentTypes: types, ExperienceLevels: levels, TalentVersion: p.Version, TalentSourceEventID: &eventID, UpdatedAt: at,
	})
	return n > 0, err
}

// ForgetTalentUser implements talent.Tx.
func (r *txRepo) ForgetTalentUser(ctx context.Context, userID uuid.UUID, at time.Time) error {
	if err := r.q.TombstoneApplicantProjection(ctx, sqlc.TombstoneApplicantProjectionParams{UserID: userID, UpdatedAt: at}); err != nil {
		return err
	}
	return r.q.DeleteCandidateInvitationsOfUser(ctx, userID)
}
