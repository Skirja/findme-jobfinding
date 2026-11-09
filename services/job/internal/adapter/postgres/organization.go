package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// orgRow is the column set every organization read selects; the generated
// row types of those queries share it.
type orgRow = sqlc.OrganizationByIDRow

func toOrganization(r orgRow) (domain.Organization, error) {
	photos, err := fromJSON[[]domain.Photo](r.Photos)
	if err != nil {
		return domain.Organization{}, err
	}
	benefits, err := fromJSON[[]string](r.Benefits)
	if err != nil {
		return domain.Organization{}, err
	}
	culture, err := fromJSON[*domain.Culture](r.Culture)
	if err != nil {
		return domain.Organization{}, err
	}
	academic, err := fromJSON[*domain.AcademicMetadata](r.AcademicMetadata)
	if err != nil {
		return domain.Organization{}, err
	}
	if photos == nil {
		photos = []domain.Photo{}
	}
	if benefits == nil {
		benefits = []string{}
	}
	return domain.Organization{
		ID: r.ID, OwnerUserID: r.OwnerUserID, Type: domain.OrgType(r.Type), Name: r.Name, Slug: r.Slug,
		LogoKey: r.LogoUrl, Description: r.Description, Industry: r.Industry, Website: r.Website,
		City: r.LocationCity, Province: r.LocationProvince, EmployeeCount: r.EmployeeCount,
		Photos: photos, Benefits: benefits, Culture: culture, Academic: academic,
		VerificationStatus: domain.VerificationStatus(r.VerificationStatus), VerificationNote: r.VerificationNote,
		VerifiedAt: r.VerifiedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}, nil
}

// SlugsWithPrefix implements organization.Tx.
func (r *txRepo) SlugsWithPrefix(ctx context.Context, base string) ([]string, error) {
	return r.q.SlugsWithPrefix(ctx, base)
}

// InsertOrganization implements organization.Tx.
func (r *txRepo) InsertOrganization(ctx context.Context, o domain.Organization) error {
	err := r.q.InsertOrganization(ctx, sqlc.InsertOrganizationParams{
		ID: o.ID, OwnerUserID: o.OwnerUserID, Type: string(o.Type), Name: o.Name, Slug: o.Slug,
		Description: o.Description, Industry: o.Industry, Website: o.Website,
		LocationCity: o.City, LocationProvince: o.Province, EmployeeCount: o.EmployeeCount, CreatedAt: o.CreatedAt,
	})
	if uniqueIndex(err) == "idx_organizations_slug" {
		return domain.ErrSlugTaken
	}
	return err
}

// Organization implements organization.Tx.
func (r *txRepo) Organization(ctx context.Context, id uuid.UUID) (domain.Organization, error) {
	row, err := r.q.OrganizationByID(ctx, id)
	if err != nil {
		return domain.Organization{}, notFound(err)
	}
	return toOrganization(row)
}

// LockOrganization implements organization.Tx.
func (r *txRepo) LockOrganization(ctx context.Context, id uuid.UUID) (domain.Organization, error) {
	row, err := r.q.LockOrganization(ctx, id)
	if err != nil {
		return domain.Organization{}, notFound(err)
	}
	return toOrganization(orgRow(row))
}

// OrganizationBySlug implements organization.Tx.
func (r *txRepo) OrganizationBySlug(ctx context.Context, slug string) (domain.Organization, error) {
	row, err := r.q.OrganizationBySlug(ctx, slug)
	if err != nil {
		return domain.Organization{}, notFound(err)
	}
	return toOrganization(orgRow(row))
}

// Organizations implements organization.Tx.
func (r *txRepo) Organizations(ctx context.Context, ids []uuid.UUID) ([]domain.Organization, error) {
	rows, err := r.q.OrganizationsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Organization, len(rows))
	for i, row := range rows {
		if out[i], err = toOrganization(orgRow(row)); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// UpdateOrganization implements organization.Tx.
func (r *txRepo) UpdateOrganization(ctx context.Context, o domain.Organization, at time.Time) error {
	photos, err := toJSON(o.Photos)
	if err != nil {
		return err
	}
	benefits, err := toJSON(o.Benefits)
	if err != nil {
		return err
	}
	var culture, academic []byte
	if o.Culture != nil {
		if culture, err = toJSON(o.Culture); err != nil {
			return err
		}
	}
	if o.Academic != nil {
		if academic, err = toJSON(o.Academic); err != nil {
			return err
		}
	}
	return r.q.UpdateOrganization(ctx, sqlc.UpdateOrganizationParams{
		ID: o.ID, Name: o.Name, LogoUrl: o.LogoKey, Description: o.Description, Industry: o.Industry, Website: o.Website,
		LocationCity: o.City, LocationProvince: o.Province, EmployeeCount: o.EmployeeCount,
		Photos: photos, Benefits: benefits, Culture: culture, AcademicMetadata: academic,
		VerificationStatus: string(o.VerificationStatus), VerificationNote: o.VerificationNote, UpdatedAt: at,
	})
}

func toMember(m sqlc.OrganizationMember) domain.Member {
	return domain.Member{
		ID: m.ID, OrganizationID: m.OrganizationID, UserID: m.UserID, Role: domain.MemberRole(m.Role),
		InvitedAt: m.InvitedAt, JoinedAt: m.JoinedAt, CreatedAt: m.CreatedAt,
	}
}

// InsertMember implements organization.Tx.
func (r *txRepo) InsertMember(ctx context.Context, m domain.Member) error {
	err := r.q.InsertMember(ctx, sqlc.InsertMemberParams{
		ID: m.ID, OrganizationID: m.OrganizationID, UserID: m.UserID, Role: string(m.Role), InvitedAt: m.InvitedAt, JoinedAt: m.JoinedAt,
	})
	if uniqueIndex(err) == "idx_organization_members_user" {
		return domain.ErrDuplicate
	}
	return err
}

// DeleteStaleMemberships implements organization.Tx.
func (r *txRepo) DeleteStaleMemberships(ctx context.Context, userID uuid.UUID) error {
	return r.q.DeleteStaleMemberships(ctx, userID)
}

// MemberByUser implements organization.Tx.
func (r *txRepo) MemberByUser(ctx context.Context, userID uuid.UUID) (domain.Member, error) {
	m, err := r.q.MemberByUser(ctx, userID)
	if err != nil {
		return domain.Member{}, notFound(err)
	}
	return toMember(m), nil
}

// Member implements organization.Tx.
func (r *txRepo) Member(ctx context.Context, orgID, id uuid.UUID) (domain.Member, error) {
	m, err := r.q.MemberByID(ctx, sqlc.MemberByIDParams{OrganizationID: orgID, ID: id})
	if err != nil {
		return domain.Member{}, notFound(err)
	}
	return toMember(m), nil
}

// ListMembers implements organization.Tx.
func (r *txRepo) ListMembers(ctx context.Context, orgID uuid.UUID) ([]domain.Member, error) {
	rows, err := r.q.ListMembers(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Member, len(rows))
	for i, m := range rows {
		out[i] = domain.Member{
			ID: m.ID, OrganizationID: m.OrganizationID, UserID: m.UserID, Role: domain.MemberRole(m.Role),
			InvitedAt: m.InvitedAt, JoinedAt: m.JoinedAt, CreatedAt: m.CreatedAt,
		}
		if m.Email != "" {
			e := m.Email
			out[i].Email = &e
		}
	}
	return out, nil
}

// DeleteMember implements organization.Tx.
func (r *txRepo) DeleteMember(ctx context.Context, orgID, id uuid.UUID) (bool, error) {
	n, err := r.q.DeleteMember(ctx, sqlc.DeleteMemberParams{OrganizationID: orgID, ID: id})
	return n > 0, err
}

func toInvitation(i sqlc.OrganizationInvitation) domain.Invitation {
	return domain.Invitation{
		ID: i.ID, OrganizationID: i.OrganizationID, Email: i.Email, Role: domain.MemberRole(i.Role), TokenHash: i.TokenHash,
		InvitedBy: i.InvitedBy, ExpiresAt: i.ExpiresAt, AcceptedAt: i.AcceptedAt, AcceptedBy: i.AcceptedBy,
		RevokedAt: i.RevokedAt, CreatedAt: i.CreatedAt,
	}
}

// InsertInvitation implements organization.Tx.
func (r *txRepo) InsertInvitation(ctx context.Context, i domain.Invitation) error {
	return r.q.InsertInvitation(ctx, sqlc.InsertInvitationParams{
		ID: i.ID, OrganizationID: i.OrganizationID, Email: i.Email, Role: string(i.Role), TokenHash: i.TokenHash,
		InvitedBy: i.InvitedBy, ExpiresAt: i.ExpiresAt, CreatedAt: i.CreatedAt,
	})
}

// RevokeOpenInvitations implements organization.Tx.
func (r *txRepo) RevokeOpenInvitations(ctx context.Context, orgID uuid.UUID, email string, at time.Time) error {
	return r.q.RevokeOpenInvitations(ctx, sqlc.RevokeOpenInvitationsParams{OrganizationID: orgID, Email: email, RevokedAt: &at})
}

// PendingInvitations implements organization.Tx.
func (r *txRepo) PendingInvitations(ctx context.Context, orgID uuid.UUID, now time.Time) ([]domain.Invitation, error) {
	rows, err := r.q.ListPendingInvitations(ctx, sqlc.ListPendingInvitationsParams{OrganizationID: orgID, Now: now})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Invitation, len(rows))
	for i, row := range rows {
		out[i] = toInvitation(row)
	}
	return out, nil
}

// RevokePendingInvitation implements organization.Tx.
func (r *txRepo) RevokePendingInvitation(ctx context.Context, orgID, id uuid.UUID, now time.Time) (bool, error) {
	n, err := r.q.RevokePendingInvitation(ctx, sqlc.RevokePendingInvitationParams{OrganizationID: orgID, ID: id, Now: now})
	return n > 0, err
}

// CountPendingInvitations implements organization.Tx.
func (r *txRepo) CountPendingInvitations(ctx context.Context, orgID uuid.UUID, now time.Time) (int, error) {
	n, err := r.q.CountPendingInvitations(ctx, sqlc.CountPendingInvitationsParams{OrganizationID: orgID, Now: now})
	return int(n), err
}

// Invitation implements organization.Tx.
func (r *txRepo) Invitation(ctx context.Context, tokenHash string) (domain.Invitation, error) {
	i, err := r.q.InvitationByHash(ctx, tokenHash)
	if err != nil {
		return domain.Invitation{}, notFound(err)
	}
	return toInvitation(i), nil
}

// LockInvitation implements organization.Tx.
func (r *txRepo) LockInvitation(ctx context.Context, tokenHash string) (domain.Invitation, error) {
	i, err := r.q.LockInvitationByHash(ctx, tokenHash)
	if err != nil {
		return domain.Invitation{}, notFound(err)
	}
	return toInvitation(i), nil
}

// MarkInvitationAccepted implements organization.Tx.
func (r *txRepo) MarkInvitationAccepted(ctx context.Context, id, userID uuid.UUID, at time.Time) error {
	return r.q.MarkInvitationAccepted(ctx, sqlc.MarkInvitationAcceptedParams{ID: id, AcceptedAt: &at, AcceptedBy: &userID})
}
