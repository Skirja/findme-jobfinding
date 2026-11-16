package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres/sqlc"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// ApplicationStore implements applications.Store over the job schema.
type ApplicationStore struct{ s *Store }

// NewApplicationStore builds an ApplicationStore over pool.
func NewApplicationStore(pool *pgxpool.Pool) *ApplicationStore {
	return &ApplicationStore{s: NewStore(pool)}
}

// InTx implements applications.Store.
func (a *ApplicationStore) InTx(ctx context.Context, fn func(ctx context.Context, tx applications.Tx) error) error {
	return a.s.tx.InTx(ctx, func(ctx context.Context, tx pgx.Tx) error {
		return fn(ctx, a.s.repo(tx))
	})
}

var _ applications.Tx = (*txRepo)(nil)

// Bind returns the application Tx over a transaction the caller owns (the
// event consumer's).
func (a *ApplicationStore) Bind(tx pgx.Tx) applications.Tx { return a.s.repo(tx) }

// appCols are the application columns every read selects.
type appCols struct {
	ID, JobID, UserID    uuid.UUID
	Status               string
	CoverLetter          *string
	ResumeID             uuid.UUID
	Key, Name, Type, Sum string
	Answers              []byte
	IdempotencyKey, Hash *string
	AppliedAt, StatusAt  time.Time
}

func (c appCols) application() (domain.Application, error) {
	answers, err := fromJSON[map[string]string](c.Answers)
	if err != nil {
		return domain.Application{}, err
	}
	return domain.Application{
		ID: c.ID, JobID: c.JobID, UserID: c.UserID, Status: domain.ApplicationStatus(c.Status),
		CoverLetter: c.CoverLetter, Answers: answers,
		Resume:         domain.ResumeSnapshot{SourceID: c.ResumeID, ObjectKey: c.Key, FileName: c.Name, ContentType: c.Type, Checksum: c.Sum},
		IdempotencyKey: c.IdempotencyKey, RequestHash: c.Hash,
		AppliedAt: c.AppliedAt, StatusUpdatedAt: c.StatusAt,
	}, nil
}

// ApplyTarget implements applications.Tx.
func (r *txRepo) ApplyTarget(ctx context.Context, jobID uuid.UUID, today time.Time) (applications.Target, error) {
	t, err := r.q.ApplyTarget(ctx, sqlc.ApplyTargetParams{ID: jobID, Today: today})
	if err != nil {
		return applications.Target{}, notFound(err)
	}
	return applications.Target{
		JobID: t.ID, OrganizationID: t.OrganizationID, JobTitle: t.Title, OrganizationName: t.OrganizationName, OwnerUserID: t.OwnerUserID,
		Audience: t.AudienceOrganizationID,
	}, nil
}

// ApplicationOf implements applications.Tx.
func (r *txRepo) ApplicationOf(ctx context.Context, jobID, userID uuid.UUID) (domain.Application, error) {
	a, err := r.q.ApplicationOf(ctx, sqlc.ApplicationOfParams{JobID: jobID, UserID: userID})
	if err != nil {
		return domain.Application{}, notFound(err)
	}
	return appCols{a.ID, a.JobID, a.UserID, a.Status, a.CoverLetter, a.ResumeID, a.ResumeObjectKey, a.ResumeFileName,
		a.ResumeContentType, a.ResumeChecksumSha256, a.Answers, a.IdempotencyKey, a.IdempotencyRequestHash, a.AppliedAt, a.StatusUpdatedAt}.application()
}

// InsertApplication implements applications.Tx.
func (r *txRepo) InsertApplication(ctx context.Context, a domain.Application) error {
	var answers []byte
	if a.Answers != nil {
		b, err := toJSON(a.Answers)
		if err != nil {
			return err
		}
		answers = b
	}
	err := r.q.InsertApplication(ctx, sqlc.InsertApplicationParams{
		ID: a.ID, JobID: a.JobID, UserID: a.UserID, CoverLetter: a.CoverLetter, ResumeID: a.Resume.SourceID,
		ResumeObjectKey: a.Resume.ObjectKey, ResumeFileName: a.Resume.FileName, ResumeContentType: a.Resume.ContentType,
		ResumeChecksumSha256: a.Resume.Checksum, ResumeUrl: domain.ResumePath(a.ID), Answers: answers,
		IdempotencyKey: a.IdempotencyKey, IdempotencyRequestHash: a.RequestHash, AppliedAt: a.AppliedAt,
	})
	if uniqueIndex(err) == "idx_applications_job_user" {
		return domain.ErrAlreadyApplied
	}
	return err
}

// CountApplication implements applications.Tx.
func (r *txRepo) CountApplication(ctx context.Context, jobID uuid.UUID, today time.Time) error {
	n, err := r.q.CountApplication(ctx, sqlc.CountApplicationParams{ID: jobID, Today: today})
	if err != nil {
		return err
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func jobRef(id uuid.UUID, slug, title, status string, orgID uuid.UUID, orgName, orgSlug string, logo *string) applications.JobRef {
	return applications.JobRef{
		ID: id, Slug: slug, Title: title, Status: domain.JobStatus(status), OrgID: orgID, OrgName: orgName, OrgSlug: orgSlug, LogoKey: logo,
	}
}

// SeekerApplications implements applications.Tx.
func (r *txRepo) SeekerApplications(ctx context.Context, userID uuid.UUID, f applications.SeekerFilter) ([]applications.SeekerApplication, int64, error) {
	var status *string
	if f.Status != nil {
		s := string(*f.Status)
		status = &s
	}
	rows, err := r.q.SeekerApplications(ctx, sqlc.SeekerApplicationsParams{
		UserID: userID, Status: status, JobID: f.JobID, ByStatusUpdate: f.ByStatusUpdate, PageLimit: toInt32(f.Limit), PageOffset: toInt32(f.Offset),
	})
	if err != nil {
		return nil, 0, err
	}
	out := make([]applications.SeekerApplication, 0, len(rows))
	var total int64
	for _, a := range rows {
		app, err := appCols{a.ID, a.JobID, a.UserID, a.Status, a.CoverLetter, a.ResumeID, a.ResumeObjectKey, a.ResumeFileName,
			a.ResumeContentType, a.ResumeChecksumSha256, a.Answers, a.IdempotencyKey, a.IdempotencyRequestHash, a.AppliedAt, a.StatusUpdatedAt}.application()
		if err != nil {
			return nil, 0, err
		}
		total = a.Total
		out = append(out, applications.SeekerApplication{
			Application: app, Job: jobRef(a.JobID, a.JobSlug, a.JobTitle, a.JobStatus, a.OrgID, a.OrgName, a.OrgSlug, a.OrgLogoKey),
		})
	}
	if len(rows) == 0 && f.Offset > 0 {
		// A page past the end still reports the total.
		total, err = r.countSeekerApplications(ctx, userID, status, f.JobID)
		if err != nil {
			return nil, 0, err
		}
	}
	return out, total, nil
}

func (r *txRepo) countSeekerApplications(ctx context.Context, userID uuid.UUID, status *string, jobID *uuid.UUID) (int64, error) {
	rows, err := r.q.SeekerApplications(ctx, sqlc.SeekerApplicationsParams{UserID: userID, Status: status, JobID: jobID, PageLimit: 1})
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	return rows[0].Total, nil
}

// SeekerApplication implements applications.Tx.
func (r *txRepo) SeekerApplication(ctx context.Context, userID, id uuid.UUID) (applications.SeekerApplication, error) {
	a, err := r.q.SeekerApplication(ctx, sqlc.SeekerApplicationParams{ID: id, UserID: userID})
	if err != nil {
		return applications.SeekerApplication{}, notFound(err)
	}
	app, err := appCols{a.ID, a.JobID, a.UserID, a.Status, a.CoverLetter, a.ResumeID, a.ResumeObjectKey, a.ResumeFileName,
		a.ResumeContentType, a.ResumeChecksumSha256, a.Answers, a.IdempotencyKey, a.IdempotencyRequestHash, a.AppliedAt, a.StatusUpdatedAt}.application()
	if err != nil {
		return applications.SeekerApplication{}, err
	}
	return applications.SeekerApplication{
		Application: app, Job: jobRef(a.JobID, a.JobSlug, a.JobTitle, a.JobStatus, a.OrgID, a.OrgName, a.OrgSlug, a.OrgLogoKey),
	}, nil
}

// ResumeAccess implements applications.Tx.
func (r *txRepo) ResumeAccess(ctx context.Context, id uuid.UUID) (applications.ResumeAccess, error) {
	a, err := r.q.ApplicationResumeAccess(ctx, id)
	if err != nil {
		return applications.ResumeAccess{}, notFound(err)
	}
	app, err := appCols{a.ID, a.JobID, a.UserID, a.Status, a.CoverLetter, a.ResumeID, a.ResumeObjectKey, a.ResumeFileName,
		a.ResumeContentType, a.ResumeChecksumSha256, a.Answers, a.IdempotencyKey, a.IdempotencyRequestHash, a.AppliedAt, a.StatusUpdatedAt}.application()
	if err != nil {
		return applications.ResumeAccess{}, err
	}
	return applications.ResumeAccess{Application: app, OrganizationID: a.OrganizationID}, nil
}

// JobOfOrganization implements applications.Tx.
func (r *txRepo) JobOfOrganization(ctx context.Context, orgID, jobID uuid.UUID) error {
	_, err := r.q.JobOfOrganization(ctx, sqlc.JobOfOrganizationParams{ID: jobID, OrganizationID: orgID})
	return notFound(err)
}

// Applicants implements applications.Tx.
func (r *txRepo) Applicants(ctx context.Context, jobID uuid.UUID, f applications.ApplicantFilter) ([]applications.ApplicantRow, int64, error) {
	p := sqlc.ApplicantsParams{
		JobID: jobID, MinAtsScore: f.MinAtsScore, ByAtsScore: f.ByAtsScore, PageLimit: toInt32(f.Limit), PageOffset: toInt32(f.Offset),
	}
	if f.Status != nil {
		s := string(*f.Status)
		p.Status = &s
	}
	if f.SkillID != nil {
		s := f.SkillID.String()
		p.SkillID = &s
	}
	if f.BadgeSkillID != nil {
		s := f.BadgeSkillID.String()
		p.BadgeSkillID = &s
	}
	rows, err := r.q.Applicants(ctx, p)
	if err != nil {
		return nil, 0, err
	}
	out := make([]applications.ApplicantRow, 0, len(rows))
	var total int64
	for _, a := range rows {
		app, err := appCols{a.ID, a.JobID, a.UserID, a.Status, a.CoverLetter, a.ResumeID, a.ResumeObjectKey, a.ResumeFileName,
			a.ResumeContentType, a.ResumeChecksumSha256, a.Answers, a.IdempotencyKey, a.IdempotencyRequestHash, a.AppliedAt, a.StatusUpdatedAt}.application()
		if err != nil {
			return nil, 0, err
		}
		stored, err := fromJSON[[]storedBadge](a.SkillBadges)
		if err != nil {
			return nil, 0, err
		}
		badges := make([]applications.Badge, len(stored))
		for i, b := range stored {
			badges[i] = applications.Badge{ID: b.ID, SkillID: b.SkillID, Score: b.Score, IssuedAt: b.IssuedAt.UTC()}
		}
		row := applications.ApplicantRow{Application: app, Badges: badges}
		if a.AtsScore != nil {
			s := int32(*a.AtsScore)
			row.AtsScore = &s
		}
		total = a.Total
		out = append(out, row)
	}
	if len(rows) == 0 && f.Offset > 0 {
		p.PageLimit, p.PageOffset = 1, 0
		first, err := r.q.Applicants(ctx, p)
		if err != nil {
			return nil, 0, err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	return out, total, nil
}

// LockOrgApplications implements applications.Tx.
func (r *txRepo) LockOrgApplications(ctx context.Context, orgID uuid.UUID, ids []uuid.UUID) ([]applications.OrgApplication, error) {
	rows, err := r.q.LockOrgApplications(ctx, sqlc.LockOrgApplicationsParams{Ids: ids, OrganizationID: orgID})
	if err != nil {
		return nil, err
	}
	out := make([]applications.OrgApplication, 0, len(rows))
	for _, a := range rows {
		app, err := appCols{a.ID, a.JobID, a.UserID, a.Status, a.CoverLetter, a.ResumeID, a.ResumeObjectKey, a.ResumeFileName,
			a.ResumeContentType, a.ResumeChecksumSha256, a.Answers, a.IdempotencyKey, a.IdempotencyRequestHash, a.AppliedAt, a.StatusUpdatedAt}.application()
		if err != nil {
			return nil, err
		}
		out = append(out, applications.OrgApplication{Application: app, JobTitle: a.JobTitle, OrganizationName: a.OrgName})
	}
	return out, nil
}

// SetApplicationStatus implements applications.Tx.
func (r *txRepo) SetApplicationStatus(ctx context.Context, id uuid.UUID, status domain.ApplicationStatus, at time.Time) error {
	return r.q.SetApplicationStatus(ctx, sqlc.SetApplicationStatusParams{ID: id, Status: string(status), StatusUpdatedAt: at})
}

// ApplySkillProfile implements applications.Tx.
func (r *txRepo) ApplySkillProfile(ctx context.Context, p applications.SkillProfile, eventID uuid.UUID, at time.Time) (bool, error) {
	skills, err := toJSON(nonNil(p.SkillIDs))
	if err != nil {
		return false, err
	}
	verified, err := toJSON(nonNil(p.VerifiedSkills))
	if err != nil {
		return false, err
	}
	n, err := r.q.ApplySkillProfile(ctx, sqlc.ApplySkillProfileParams{
		UserID: p.UserID, SkillIds: skills, VerifiedSkillIds: verified, ProfileVersion: p.Version,
		ProfileSourceEventID: &eventID, UpdatedAt: at,
	})
	return n > 0, err
}

// storedBadge is one entry of applicant_search_projection.skill_badges
// (ERD §6.6).
type storedBadge struct {
	ID       uuid.UUID `json:"id"`
	SkillID  uuid.UUID `json:"skill_id"`
	Score    int32     `json:"score"`
	IssuedAt time.Time `json:"issued_at"`
}

// ApplyResumeAnalysis implements applications.Tx.
func (r *txRepo) ApplyResumeAnalysis(ctx context.Context, a applications.ResumeAnalysis, eventID uuid.UUID, at time.Time) (bool, error) {
	score := toScore(a.AtsScore)
	n, err := r.q.ApplyResumeAnalysis(ctx, sqlc.ApplyResumeAnalysisParams{
		UserID: a.UserID, LatestResumeID: &a.ResumeID, AtsScore: &score, AtsAnalyzedAt: &a.AnalyzedAt,
		AnalysisSourceEventID: &eventID, UpdatedAt: at,
	})
	return n > 0, err
}

// toScore narrows a 0-100 score to the smallint column.
func toScore(n int32) int16 {
	switch {
	case n < 0:
		return 0
	case n > 100:
		return 100
	}
	return int16(n)
}

// ApplySkillBadge implements applications.Tx.
func (r *txRepo) ApplySkillBadge(ctx context.Context, b applications.IssuedBadge, eventID uuid.UUID, at time.Time) error {
	entry, err := toJSON(storedBadge{ID: b.BadgeID, SkillID: b.SkillID, Score: b.Score, IssuedAt: b.IssuedAt})
	if err != nil {
		return err
	}
	_, err = r.q.ApplySkillBadge(ctx, sqlc.ApplySkillBadgeParams{UserID: b.UserID, Badge: entry, BadgeSourceEventID: &eventID, UpdatedAt: at})
	return err
}

// nonNil turns a nil slice into an empty one, so it is stored as a JSON
// array, not null.
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func meanDays(offers int64, days float64) *float64 {
	if offers == 0 {
		return nil
	}
	m := days / float64(offers)
	return &m
}

// ListingStats implements applications.Tx.
func (r *txRepo) ListingStats(ctx context.Context, orgID uuid.UUID, jobID *uuid.UUID, rg applications.Range) ([]applications.ListingStat, error) {
	rows, err := r.q.ListingStats(ctx, sqlc.ListingStatsParams{OrganizationID: orgID, JobID: jobID, FromDate: rg.From, ToDate: rg.To})
	if err != nil {
		return nil, err
	}
	out := make([]applications.ListingStat, len(rows))
	for i, s := range rows {
		out[i] = applications.ListingStat{
			JobID: s.ID, JobTitle: s.Title, Views: int64(s.ViewCount), Applications: s.Applications, HireDays: meanDays(s.Offers, s.OfferDays),
		}
	}
	return out, nil
}

// Funnel implements applications.Tx.
func (r *txRepo) Funnel(ctx context.Context, orgID uuid.UUID, rg applications.Range) (applications.Funnel, error) {
	rows, err := r.q.FunnelByStatus(ctx, sqlc.FunnelByStatusParams{OrganizationID: orgID, FromDate: rg.From, ToDate: rg.To})
	if err != nil {
		return applications.Funnel{}, err
	}
	f := applications.Funnel{ByStatus: map[domain.ApplicationStatus]int64{}}
	for _, s := range domain.ApplicationStatuses {
		f.ByStatus[s] = 0
	}
	for _, row := range rows {
		f.ByStatus[domain.ApplicationStatus(row.Status)] = row.N
	}
	o, err := r.q.FunnelOffers(ctx, sqlc.FunnelOffersParams{OrganizationID: orgID, FromDate: rg.From, ToDate: rg.To})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return applications.Funnel{}, err
	}
	f.HireDays = meanDays(o.Offers, o.OfferDays)
	return f, nil
}

// OrgTotals implements applications.Tx.
func (r *txRepo) OrgTotals(ctx context.Context, orgID uuid.UUID) (applications.OrgTotals, error) {
	t, err := r.q.OrganizationTotals(ctx, orgID)
	if err != nil {
		return applications.OrgTotals{}, err
	}
	return applications.OrgTotals{TotalJobs: t.TotalJobs, ActiveJobs: t.ActiveJobs, TotalApplications: t.TotalApplications}, nil
}

// SeekerApplicationRefs implements jobs.Tx (GetApplications, FR-601).
func (r *txRepo) SeekerApplicationRefs(ctx context.Context, userID uuid.UUID) ([]jobs.Application, error) {
	rows, err := r.q.SeekerApplicationRefs(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]jobs.Application, len(rows))
	for i, a := range rows {
		out[i] = jobs.Application{ID: a.ID, JobID: a.JobID, Status: a.Status, AppliedAt: a.AppliedAt}
	}
	return out, nil
}

// JobSummaries implements jobs.Tx (GetJobSummaries, S11).
func (r *txRepo) JobSummaries(ctx context.Context, ids []uuid.UUID) ([]jobs.JobSummary, error) {
	rows, err := r.q.JobSummaries(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]jobs.JobSummary, len(rows))
	for i, j := range rows {
		req, err := fromJSON[[]uuid.UUID](j.RequiredSkills)
		if err != nil {
			return nil, err
		}
		nice, err := fromJSON[[]uuid.UUID](j.NiceToHaveSkills)
		if err != nil {
			return nil, err
		}
		out[i] = jobs.JobSummary{
			ID: j.ID, OrganizationID: j.OrganizationID, Title: j.Title, Slug: j.Slug, Status: j.Status,
			RequiredSkills: req, NiceSkills: nice,
			Visibility: domain.Visibility(j.Visibility), AudienceOrgID: j.AudienceOrganizationID, Listed: j.Listed,
		}
	}
	return out, nil
}

// ReferencedSnapshots implements applications.Tx.
func (r *txRepo) ReferencedSnapshots(ctx context.Context, keys []string) (map[string]bool, error) {
	rows, err := r.q.ReferencedSnapshotKeys(ctx, keys)
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(rows))
	for _, k := range rows {
		out[k] = true
	}
	return out, nil
}
