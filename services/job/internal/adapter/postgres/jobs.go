package postgres

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/pgtx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// JobStore implements jobs.Store over the job schema.
type JobStore struct{ s *Store }

// NewJobStore builds a JobStore over pool.
func NewJobStore(pool *pgxpool.Pool) *JobStore {
	return &JobStore{s: &Store{tx: pgtx.Pool{DB: pool}, outbox: outbox.NewWriter("job", NewEventStore(pool))}}
}

// InTx implements jobs.Store.
func (j *JobStore) InTx(ctx context.Context, fn func(ctx context.Context, tx jobs.Tx) error) error {
	return j.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, j.s.repo(tx))
	})
}

var _ jobs.Tx = (*txRepo)(nil)

// jobRow is the column set every job read selects; the generated row types
// of those queries share it and convert to it.
type jobRow = sqlc.JobByIDRow

func toJob(r jobRow) (domain.Job, error) {
	req, err := fromJSON[[]uuid.UUID](r.RequiredSkills)
	if err != nil {
		return domain.Job{}, err
	}
	nice, err := fromJSON[[]uuid.UUID](r.NiceToHaveSkills)
	if err != nil {
		return domain.Job{}, err
	}
	return domain.Job{
		ID: r.ID, OrganizationID: r.OrganizationID, CategoryID: r.CategoryID, Title: r.Title, Slug: r.Slug,
		Description: r.Description, Requirements: r.Requirements,
		EmploymentType: domain.EmploymentType(r.EmploymentType), ExperienceLevel: domain.ExperienceLevel(r.ExperienceLevel),
		City: r.LocationCity, Province: r.LocationProvince, IsRemote: r.IsRemote,
		SalaryMin: r.SalaryMin, SalaryMax: r.SalaryMax, Currency: r.Currency, DurationMonths: r.DurationMonths,
		StartDate: utcDate(r.StartDate), Deadline: utcDate(r.ApplicationDeadline), ExperienceYearsMin: r.ExperienceYearsMin,
		RequiredSkills: req, NiceSkills: nice, IsFeatured: r.IsFeatured, IsSponsored: r.IsSponsored,
		Status: domain.JobStatus(r.Status), Moderation: domain.Moderation(r.ModerationStatus),
		Visibility: domain.Visibility(r.Visibility), AudienceOrgID: r.AudienceOrganizationID,
		ViewCount: r.ViewCount, ApplicationCount: r.ApplicationCount,
		PostedAt: r.PostedAt, ClosedAt: r.ClosedAt, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}, nil
}

// utcDate normalizes a DATE column to UTC midnight of that calendar day.
func utcDate(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	y, m, d := t.Date()
	v := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	return &v
}

// skillsJSON stores a skill list; an empty list is NULL.
func skillsJSON(ids []uuid.UUID) ([]byte, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	return toJSON(ids)
}

func toJobs[R any](rows []R, conv func(R) jobRow) ([]domain.Job, error) {
	out := make([]domain.Job, 0, len(rows))
	for _, r := range rows {
		j, err := toJob(conv(r))
		if err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, nil
}

// Category implements jobs.Tx.
func (r *txRepo) Category(ctx context.Context, id uuid.UUID) (domain.Category, error) {
	c, err := r.q.CategoryByID(ctx, id)
	if err != nil {
		return domain.Category{}, notFound(err)
	}
	return domain.Category{ID: c.ID, Name: c.Name, Slug: c.Slug, ParentID: c.ParentID}, nil
}

// Categories implements jobs.Tx.
func (r *txRepo) Categories(ctx context.Context) ([]domain.Category, error) {
	rows, err := r.q.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Category, len(rows))
	for i, c := range rows {
		out[i] = domain.Category{ID: c.ID, Name: c.Name, Slug: c.Slug, ParentID: c.ParentID}
	}
	return out, nil
}

// JobSlugsWithPrefix implements jobs.Tx.
func (r *txRepo) JobSlugsWithPrefix(ctx context.Context, base string) ([]string, error) {
	return r.q.JobSlugsWithPrefix(ctx, base)
}

// InsertJob implements jobs.Tx.
func (r *txRepo) InsertJob(ctx context.Context, j domain.Job) error {
	req, err := skillsJSON(j.RequiredSkills)
	if err != nil {
		return err
	}
	nice, err := skillsJSON(j.NiceSkills)
	if err != nil {
		return err
	}
	err = r.q.InsertJob(ctx, sqlc.InsertJobParams{
		ID: j.ID, OrganizationID: j.OrganizationID, CategoryID: j.CategoryID, Title: j.Title, Slug: j.Slug,
		Description: j.Description, Requirements: j.Requirements, EmploymentType: string(j.EmploymentType),
		ExperienceLevel: string(j.ExperienceLevel), LocationCity: j.City, LocationProvince: j.Province,
		IsRemote: j.IsRemote, SalaryMin: j.SalaryMin, SalaryMax: j.SalaryMax, Currency: j.Currency,
		DurationMonths: j.DurationMonths, StartDate: j.StartDate, ApplicationDeadline: j.Deadline,
		ExperienceYearsMin: j.ExperienceYearsMin, RequiredSkills: req, NiceToHaveSkills: nice,
		IsFeatured: j.IsFeatured, IsSponsored: j.IsSponsored, Status: string(j.Status),
		ModerationStatus: string(j.Moderation), Visibility: string(j.Visibility),
		AudienceOrganizationID: j.AudienceOrgID, CreatedAt: j.CreatedAt,
	})
	if uniqueIndex(err) == "idx_jobs_slug" {
		return domain.ErrSlugTaken
	}
	return err
}

// Job implements jobs.Tx.
func (r *txRepo) Job(ctx context.Context, orgID, id uuid.UUID) (domain.Job, error) {
	row, err := r.q.JobInOrganization(ctx, sqlc.JobInOrganizationParams{ID: id, OrganizationID: orgID})
	if err != nil {
		return domain.Job{}, notFound(err)
	}
	return toJob(jobRow(row))
}

// LockJob implements jobs.Tx.
func (r *txRepo) LockJob(ctx context.Context, orgID, id uuid.UUID) (domain.Job, error) {
	row, err := r.q.LockJobInOrganization(ctx, sqlc.LockJobInOrganizationParams{ID: id, OrganizationID: orgID})
	if err != nil {
		return domain.Job{}, notFound(err)
	}
	return toJob(jobRow(row))
}

// JobByID implements jobs.Tx.
func (r *txRepo) JobByID(ctx context.Context, id uuid.UUID) (domain.Job, error) {
	row, err := r.q.JobByID(ctx, id)
	if err != nil {
		return domain.Job{}, notFound(err)
	}
	return toJob(row)
}

// UpdateJob implements jobs.Tx.
func (r *txRepo) UpdateJob(ctx context.Context, j domain.Job) error {
	req, err := skillsJSON(j.RequiredSkills)
	if err != nil {
		return err
	}
	nice, err := skillsJSON(j.NiceSkills)
	if err != nil {
		return err
	}
	return r.q.UpdateJob(ctx, sqlc.UpdateJobParams{
		ID: j.ID, CategoryID: j.CategoryID, Title: j.Title, Description: j.Description, Requirements: j.Requirements,
		EmploymentType: string(j.EmploymentType), ExperienceLevel: string(j.ExperienceLevel),
		LocationCity: j.City, LocationProvince: j.Province, IsRemote: j.IsRemote, SalaryMin: j.SalaryMin,
		SalaryMax: j.SalaryMax, Currency: j.Currency, DurationMonths: j.DurationMonths, StartDate: j.StartDate,
		ApplicationDeadline: j.Deadline, ExperienceYearsMin: j.ExperienceYearsMin, RequiredSkills: req,
		NiceToHaveSkills: nice, IsFeatured: j.IsFeatured, IsSponsored: j.IsSponsored, Status: string(j.Status),
		Visibility: string(j.Visibility), AudienceOrganizationID: j.AudienceOrgID, PostedAt: j.PostedAt,
		ClosedAt: j.ClosedAt, UpdatedAt: j.UpdatedAt,
	})
}

// DeleteJob implements jobs.Tx.
func (r *txRepo) DeleteJob(ctx context.Context, orgID, id uuid.UUID, at time.Time) (bool, error) {
	n, err := r.q.SoftDeleteJob(ctx, sqlc.SoftDeleteJobParams{ID: id, OrganizationID: orgID, DeletedAt: &at})
	return n == 1, err
}

// ListJobs implements jobs.Tx.
func (r *txRepo) ListJobs(ctx context.Context, orgID uuid.UUID, f jobs.ListFilter) ([]domain.Job, error) {
	var status *string
	if f.Status != nil {
		s := string(*f.Status)
		status = &s
	}
	rows, err := r.q.ListOrganizationJobs(ctx, sqlc.ListOrganizationJobsParams{
		OrganizationID: orgID, Status: status, ByApplications: f.ByApplications,
		PageLimit: toInt32(f.Limit), PageOffset: toInt32(f.Offset),
	})
	if err != nil {
		return nil, err
	}
	return toJobs(rows, func(r sqlc.ListOrganizationJobsRow) jobRow { return jobRow(r) })
}

// CountJobs implements jobs.Tx.
func (r *txRepo) CountJobs(ctx context.Context, orgID uuid.UUID) (map[domain.JobStatus]int64, error) {
	rows, err := r.q.CountOrganizationJobsByStatus(ctx, orgID)
	if err != nil {
		return nil, err
	}
	out := map[domain.JobStatus]int64{}
	for _, row := range rows {
		out[domain.JobStatus(row.Status)] = row.N
	}
	return out, nil
}

// ActiveJobs implements jobs.Tx.
func (r *txRepo) ActiveJobs(ctx context.Context, since *time.Time, after *jobs.Cursor, limit int) ([]domain.Job, error) {
	p := sqlc.ListActiveJobsParams{PostedSince: since, PageLimit: toInt32(limit)}
	if after != nil {
		p.AfterPosted, p.AfterID = &after.PostedAt, after.ID
	}
	rows, err := r.q.ListActiveJobs(ctx, p)
	if err != nil {
		return nil, err
	}
	return toJobs(rows, func(r sqlc.ListActiveJobsRow) jobRow { return jobRow(r) })
}

// ExpireJobs implements jobs.Tx.
func (r *txRepo) ExpireJobs(ctx context.Context, today, at time.Time) (int64, error) {
	return r.q.ExpireJobs(ctx, sqlc.ExpireJobsParams{At: at, Today: today})
}

// ClearPremium implements jobs.Tx.
func (r *txRepo) ClearPremium(ctx context.Context, orgID uuid.UUID, featured, sponsored bool, at time.Time) (int64, error) {
	return r.q.ClearPremiumFlags(ctx, sqlc.ClearPremiumFlagsParams{
		OrganizationID: orgID, ClearFeatured: featured, ClearSponsored: sponsored, At: at,
	})
}

// AddEvent implements jobs.Tx.
func (r *txRepo) AddEvent(ctx context.Context, e outbox.Event) error {
	_, err := r.outbox.Add(ctx, r.tx, e)
	return err
}

// toInt32 clamps a page bound to the int32 range of the query parameter.
func toInt32(n int) int32 {
	switch {
	case n < 0:
		return 0
	case n > math.MaxInt32:
		return math.MaxInt32
	}
	return int32(n)
}

// PublicActiveJobs implements organization.Tx.
func (r *txRepo) PublicActiveJobs(ctx context.Context, orgID uuid.UUID, limit int) ([]organization.JobSummary, error) {
	rows, err := r.q.PublicActiveJobs(ctx, sqlc.PublicActiveJobsParams{OrganizationID: orgID, Limit: toInt32(limit)})
	if err != nil {
		return nil, err
	}
	out := make([]organization.JobSummary, len(rows))
	for i, row := range rows {
		out[i] = organization.JobSummary{ID: row.ID, Slug: row.Slug, Title: row.Title}
	}
	return out, nil
}
