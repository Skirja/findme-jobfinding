package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Public search reads (slice S7): JobStore also implements jobs.SearchStore.

var _ jobs.SearchStore = (*JobStore)(nil)

// read runs one read statement.
func (j *JobStore) read(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	return j.s.tx.InTx(ctx, func(_ context.Context, tx pgx.Tx) error { return fn(sqlc.New(tx)) })
}

// trigramThreshold is the word similarity of a typo-tolerant match
// (FR-318).
const trigramThreshold = "0.5"

// readSearch runs a keyword read with the search trigram threshold.
func (j *JobStore) readSearch(ctx context.Context, fn func(q *sqlc.Queries) error) error {
	return j.read(ctx, func(q *sqlc.Queries) error {
		if err := q.SetSearchThreshold(ctx, trigramThreshold); err != nil {
			return err
		}
		return fn(q)
	})
}

// strs converts a list of string-typed values for a text[] parameter.
func strs[T ~string](in []T) []string {
	out := make([]string, len(in))
	for i, v := range in {
		out[i] = string(v)
	}
	return out
}

// sortKey is the ORDER BY switch of SearchPublicJobs.
func sortKey(s jobs.SearchSort) string {
	switch s {
	case jobs.SortRelevance:
		return "relevance"
	case jobs.SortSalary:
		return "salary"
	}
	return "posted"
}

func remote(b *bool) pgtype.Bool {
	if b == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *b, Valid: true}
}

func searchParams(f jobs.SearchFilter) sqlc.SearchPublicJobsParams {
	return sqlc.SearchPublicJobsParams{
		Today: f.Today, Q: f.Q, EmploymentTypes: strs(f.EmploymentTypes), ExperienceLevels: strs(f.ExperienceLevels),
		City: f.City, Province: f.Province, IsRemote: remote(f.IsRemote), SalaryMin: f.SalaryMin, SalaryMax: f.SalaryMax,
		CategoryID: f.CategoryID, OrganizationID: f.OrganizationID, ExperienceYears: f.ExperienceYearsMax,
		Sort: sortKey(f.Sort), PageOffset: toInt32(f.Offset), PageLimit: toInt32(f.Limit),
		Campuses: campusIDs(f.Campuses),
	}
}

// campusIDs is never nil: ANY over a NULL array matches nothing either,
// but an empty array states it.
func campusIDs(ids []uuid.UUID) []uuid.UUID {
	if ids == nil {
		return []uuid.UUID{}
	}
	return ids
}

func orgCard(id uuid.UUID, typ, name, slug string, logo *string, status string) jobs.OrgCard {
	return jobs.OrgCard{
		ID: id, Type: domain.OrgType(typ), Name: name, Slug: slug, LogoKey: logo,
		Verification: domain.VerificationStatus(status),
	}
}

// SearchJobs implements jobs.SearchStore.
func (j *JobStore) SearchJobs(ctx context.Context, f jobs.SearchFilter) ([]jobs.Hit, int64, error) {
	var rows []sqlc.SearchPublicJobsRow
	if err := j.readSearch(ctx, func(q *sqlc.Queries) error {
		var err error
		rows, err = q.SearchPublicJobs(ctx, searchParams(f))
		return err
	}); err != nil {
		return nil, 0, err
	}
	var total int64
	out := make([]jobs.Hit, 0, len(rows))
	for _, r := range rows {
		total = r.Total
		job, err := toJob(jobRow{
			ID: r.ID, OrganizationID: r.OrganizationID, CategoryID: r.CategoryID, Title: r.Title, Slug: r.Slug,
			Description: r.Description, Requirements: r.Requirements, EmploymentType: r.EmploymentType,
			ExperienceLevel: r.ExperienceLevel, LocationCity: r.LocationCity, LocationProvince: r.LocationProvince,
			IsRemote: r.IsRemote, SalaryMin: r.SalaryMin, SalaryMax: r.SalaryMax, Currency: r.Currency,
			DurationMonths: r.DurationMonths, StartDate: r.StartDate, ApplicationDeadline: r.ApplicationDeadline,
			ExperienceYearsMin: r.ExperienceYearsMin, RequiredSkills: r.RequiredSkills, NiceToHaveSkills: r.NiceToHaveSkills,
			IsFeatured: r.IsFeatured, IsSponsored: r.IsSponsored, Status: r.Status, ModerationStatus: r.ModerationStatus,
			Visibility: r.Visibility, AudienceOrganizationID: r.AudienceOrganizationID, ViewCount: r.ViewCount,
			ApplicationCount: r.ApplicationCount, PostedAt: r.PostedAt, ClosedAt: r.ClosedAt,
			CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		})
		if err != nil {
			return nil, 0, err
		}
		out = append(out, jobs.Hit{
			Job: job,
			Org: orgCard(r.OrganizationID, r.OrgType, r.OrgName, r.OrgSlug, r.OrgLogoKey, r.OrgVerificationStatus),
		})
	}
	return out, total, nil
}

// CountJobs implements jobs.SearchStore.
func (j *JobStore) CountJobs(ctx context.Context, f jobs.SearchFilter) (int64, error) {
	p := searchParams(f)
	var n int64
	err := j.readSearch(ctx, func(q *sqlc.Queries) error {
		var err error
		n, err = q.CountPublicJobs(ctx, sqlc.CountPublicJobsParams{
			Today: p.Today, Q: p.Q, EmploymentTypes: p.EmploymentTypes, ExperienceLevels: p.ExperienceLevels,
			City: p.City, Province: p.Province, IsRemote: p.IsRemote, SalaryMin: p.SalaryMin, SalaryMax: p.SalaryMax,
			CategoryID: p.CategoryID, OrganizationID: p.OrganizationID, ExperienceYears: p.ExperienceYears,
			Campuses: p.Campuses,
		})
		return err
	})
	return n, err
}

// PublicJob implements jobs.SearchStore.
func (j *JobStore) PublicJob(ctx context.Context, slug string) (jobs.PublicJob, error) {
	var r sqlc.PublicJobBySlugRow
	if err := j.read(ctx, func(q *sqlc.Queries) error {
		var err error
		r, err = q.PublicJobBySlug(ctx, slug)
		return notFound(err)
	}); err != nil {
		return jobs.PublicJob{}, err
	}
	job, err := toJob(jobRow{
		ID: r.ID, OrganizationID: r.OrganizationID, CategoryID: r.CategoryID, Title: r.Title, Slug: r.Slug,
		Description: r.Description, Requirements: r.Requirements, EmploymentType: r.EmploymentType,
		ExperienceLevel: r.ExperienceLevel, LocationCity: r.LocationCity, LocationProvince: r.LocationProvince,
		IsRemote: r.IsRemote, SalaryMin: r.SalaryMin, SalaryMax: r.SalaryMax, Currency: r.Currency,
		DurationMonths: r.DurationMonths, StartDate: r.StartDate, ApplicationDeadline: r.ApplicationDeadline,
		ExperienceYearsMin: r.ExperienceYearsMin, RequiredSkills: r.RequiredSkills, NiceToHaveSkills: r.NiceToHaveSkills,
		IsFeatured: r.IsFeatured, IsSponsored: r.IsSponsored, Status: r.Status, ModerationStatus: r.ModerationStatus,
		Visibility: r.Visibility, AudienceOrganizationID: r.AudienceOrganizationID, ViewCount: r.ViewCount,
		ApplicationCount: r.ApplicationCount, PostedAt: r.PostedAt, ClosedAt: r.ClosedAt,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	})
	if err != nil {
		return jobs.PublicJob{}, err
	}
	out := jobs.PublicJob{Hit: jobs.Hit{
		Job: job,
		Org: orgCard(r.OrganizationID, r.OrgType, r.OrgName, r.OrgSlug, r.OrgLogoKey, r.OrgVerificationStatus),
	}}
	if r.CategoryID != nil && r.CategoryName != nil && r.CategorySlug != nil {
		out.Category = &domain.Category{ID: *r.CategoryID, Name: *r.CategoryName, Slug: *r.CategorySlug}
	}
	return out, nil
}

// SimilarJobs implements jobs.SearchStore.
func (j *JobStore) SimilarJobs(ctx context.Context, job domain.Job, today time.Time, limit int) ([]jobs.Similar, error) {
	var rows []sqlc.SimilarPublicJobsRow
	if err := j.read(ctx, func(q *sqlc.Queries) error {
		var err error
		rows, err = q.SimilarPublicJobs(ctx, sqlc.SimilarPublicJobsParams{
			ID: job.ID, Today: today, CategoryID: job.CategoryID, EmploymentType: string(job.EmploymentType),
			PageLimit: toInt32(limit),
		})
		return err
	}); err != nil {
		return nil, err
	}
	out := make([]jobs.Similar, 0, len(rows))
	for _, r := range rows {
		s := jobs.Similar{
			ID: r.ID, Slug: r.Slug, Title: r.Title, OrgName: r.OrganizationName,
			EmploymentType: domain.EmploymentType(r.EmploymentType), City: r.LocationCity, IsRemote: r.IsRemote,
		}
		if r.PostedAt != nil {
			s.PostedAt = *r.PostedAt
		}
		out = append(out, s)
	}
	return out, nil
}

// AddView implements jobs.SearchStore.
func (j *JobStore) AddView(ctx context.Context, id uuid.UUID) (int32, error) {
	var n int32
	err := j.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		var err error
		n, err = sqlc.New(tx).AddJobView(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrNotFound
		}
		return err
	})
	return n, err
}
