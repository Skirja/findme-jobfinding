package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/admin"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// AdminStore implements admin.Store over the job schema.
type AdminStore struct{ s *Store }

// NewAdminStore builds an AdminStore over pool.
func NewAdminStore(pool *pgxpool.Pool) *AdminStore {
	return &AdminStore{s: NewStore(pool)}
}

// InTx implements admin.Store.
func (a *AdminStore) InTx(ctx context.Context, fn func(ctx context.Context, tx admin.Tx) error) error {
	return a.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, adminRepo{a.s.repo(tx)})
	})
}

// adminRepo adds the admin queries to the shared transaction repository;
// LockOrganization and AddEvent come from it.
type adminRepo struct{ *txRepo }

var _ admin.Tx = adminRepo{}

func ptrString[T ~string](v *T) *string {
	if v == nil {
		return nil
	}
	s := string(*v)
	return &s
}

// ListOrganizations implements admin.Tx.
func (r adminRepo) ListOrganizations(ctx context.Context, f admin.OrgFilter, p admin.Page) ([]domain.Organization, int64, error) {
	arg := sqlc.AdminListOrganizationsParams{
		Status: ptrString(f.Status), OrgType: ptrString(f.Type), PageOffset: toInt32(p.Offset), PageLimit: toInt32(p.Limit),
	}
	rows, err := r.q.AdminListOrganizations(ctx, arg)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		total, err := r.q.AdminCountOrganizations(ctx, sqlc.AdminCountOrganizationsParams{Status: arg.Status, OrgType: arg.OrgType})
		return nil, total, err
	}
	out := make([]domain.Organization, len(rows))
	for i, row := range rows {
		if out[i], err = toOrganization(orgRow{
			ID: row.ID, OwnerUserID: row.OwnerUserID, Type: row.Type, Name: row.Name, Slug: row.Slug, LogoUrl: row.LogoUrl,
			Description: row.Description, Industry: row.Industry, Website: row.Website, LocationCity: row.LocationCity,
			LocationProvince: row.LocationProvince, EmployeeCount: row.EmployeeCount, Photos: row.Photos, Benefits: row.Benefits,
			Culture: row.Culture, AcademicMetadata: row.AcademicMetadata, VerificationStatus: row.VerificationStatus,
			VerificationNote: row.VerificationNote, VerifiedAt: row.VerifiedAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		}); err != nil {
			return nil, 0, err
		}
	}
	return out, rows[0].Total, nil
}

// SetVerification implements admin.Tx.
func (r adminRepo) SetVerification(ctx context.Context, o domain.Organization, at time.Time) error {
	return r.q.AdminSetVerification(ctx, sqlc.AdminSetVerificationParams{
		ID: o.ID, VerificationStatus: string(o.VerificationStatus), VerificationNote: o.VerificationNote,
		VerifiedAt: o.VerifiedAt, UpdatedAt: at,
	})
}

// adminJobRow is the column set of the admin job reads.
type adminJobRow = sqlc.AdminLockJobRow

func toAdminJob(r adminJobRow) admin.Job {
	return admin.Job{
		ID: r.ID, OrganizationID: r.OrganizationID, OrganizationName: r.OrganizationName, OwnerUserID: r.OwnerUserID,
		Title: r.Title, Slug: r.Slug, Status: domain.JobStatus(r.Status), Moderation: domain.Moderation(r.ModerationStatus),
		Reason: r.ModerationReason, ModeratedBy: r.ModeratedBy, ModeratedAt: r.ModeratedAt,
		EmploymentType: domain.EmploymentType(r.EmploymentType), City: r.LocationCity, PostedAt: r.PostedAt, CreatedAt: r.CreatedAt,
		OrganizationSlug: r.OrganizationSlug, Description: r.Description, Requirements: r.Requirements,
	}
}

// ListJobs implements admin.Tx.
func (r adminRepo) ListJobs(ctx context.Context, f admin.JobFilter, p admin.Page) ([]admin.Job, int64, error) {
	arg := sqlc.AdminListJobsParams{
		Moderation: ptrString(f.Moderation), OrganizationID: f.OrganizationID,
		PageOffset: toInt32(p.Offset), PageLimit: toInt32(p.Limit),
	}
	rows, err := r.q.AdminListJobs(ctx, arg)
	if err != nil {
		return nil, 0, err
	}
	if len(rows) == 0 {
		total, err := r.q.AdminCountJobs(ctx, sqlc.AdminCountJobsParams{Moderation: arg.Moderation, OrganizationID: arg.OrganizationID})
		return nil, total, err
	}
	out := make([]admin.Job, len(rows))
	for i, row := range rows {
		out[i] = toAdminJob(adminJobRow{
			ID: row.ID, OrganizationID: row.OrganizationID, OrganizationName: row.OrganizationName, OwnerUserID: row.OwnerUserID,
			Title: row.Title, Slug: row.Slug, Status: row.Status, ModerationStatus: row.ModerationStatus,
			ModerationReason: row.ModerationReason, ModeratedBy: row.ModeratedBy, ModeratedAt: row.ModeratedAt,
			EmploymentType: row.EmploymentType, LocationCity: row.LocationCity, PostedAt: row.PostedAt, CreatedAt: row.CreatedAt,
			OrganizationSlug: row.OrganizationSlug, Description: row.Description, Requirements: row.Requirements,
		})
	}
	return out, rows[0].Total, nil
}

// LockJob implements admin.Tx.
func (r adminRepo) LockJob(ctx context.Context, id uuid.UUID) (admin.Job, error) {
	row, err := r.q.AdminLockJob(ctx, id)
	if err != nil {
		return admin.Job{}, notFound(err)
	}
	return toAdminJob(row), nil
}

// SetModeration implements admin.Tx.
func (r adminRepo) SetModeration(ctx context.Context, j admin.Job) error {
	return r.q.AdminSetModeration(ctx, sqlc.AdminSetModerationParams{
		ID: j.ID, ModerationStatus: string(j.Moderation), ModerationReason: j.Reason,
		ModeratedBy: j.ModeratedBy, ModeratedAt: j.ModeratedAt,
	})
}

// Stats implements admin.Tx.
func (r adminRepo) Stats(ctx context.Context, from, to time.Time) (admin.Stats, error) {
	s, err := r.q.AdminStats(ctx, sqlc.AdminStatsParams{DayStart: from, DayEnd: to})
	if err != nil {
		return admin.Stats{}, err
	}
	return admin.Stats(s), nil
}
