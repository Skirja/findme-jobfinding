package httptransport

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Application error codes (API.md §15).
const (
	codeAlreadyApplied       = "ALREADY_APPLIED"
	codeIdempotencyKeyReused = "IDEMPOTENCY_KEY_REUSED"

	msgAlreadyApplied       = "you already applied to this job"
	msgIdempotencyKeyReused = "the Idempotency-Key was used with a different request"
	msgInvalidTransition    = "the application cannot move to that status"
	msgResumeRequired       = "upload a resume first"
	msgResumeNotFound       = "the resume does not exist"
	msgSubmitted            = "Application submitted successfully"
	msgStatusUpdated        = "Application status updated"
)

func appActor(ctx context.Context) (applications.Actor, error) {
	a, err := actor(ctx)
	if err != nil {
		return applications.Actor{}, err
	}
	return applications.Actor{UserID: a.UserID, Role: a.Role}, nil
}

// mapAppErr maps the application errors, then the shared ones.
func mapAppErr(err error) error {
	var te *applications.TransitionError
	switch {
	case errors.As(err, &te):
		fields := make([]httpx.FieldError, len(te.Indexes))
		for i, idx := range te.Indexes {
			fields[i] = httpx.FieldError{Field: fmt.Sprintf("application_ids[%d]", idx), Code: "invalid_transition", Message: msgInvalidTransition}
		}
		return httpx.NewError(http.StatusConflict, codeInvalidState, msgInvalidTransition, fields...)
	case errors.Is(err, domain.ErrAlreadyApplied):
		return httpx.NewError(http.StatusConflict, codeAlreadyApplied, msgAlreadyApplied)
	case errors.Is(err, domain.ErrIdempotencyKeyReused):
		return httpx.NewError(http.StatusConflict, codeIdempotencyKeyReused, msgIdempotencyKeyReused)
	case errors.Is(err, domain.ErrResumeRequired):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, msgValidationFailed,
			httpx.FieldError{Field: "resume_id", Code: domain.CodeRequired, Message: msgResumeRequired})
	case errors.Is(err, domain.ErrResumeNotFound):
		return httpx.NewError(http.StatusUnprocessableEntity, httpx.CodeValidationFailed, msgValidationFailed,
			httpx.FieldError{Field: "resume_id", Code: "not_found", Message: msgResumeNotFound})
	}
	return mapErr(err)
}

func created(app domain.Application) gen.ApplicationCreatedEnvelope {
	msg := msgSubmitted
	return gen.ApplicationCreatedEnvelope{
		Success: true, Message: &msg,
		Data: gen.ApplicationCreated{
			Id: app.ID, JobId: app.JobID, Status: gen.ApplicationStatus(app.Status),
			ResumeUrl: domain.ResumePath(app.ID), AppliedAt: app.AppliedAt,
		},
	}
}

// ApplyToJob implements gen.StrictServerInterface.
func (s *Server) ApplyToJob(ctx context.Context, req gen.ApplyToJobRequestObject) (gen.ApplyToJobResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	in := applications.ApplyInput{
		ResumeID: req.Body.ResumeId, CoverLetter: optional(req.Body.CoverLetter), Answers: deref(optional(req.Body.Answers)),
		IdempotencyKey: req.Params.IdempotencyKey,
	}
	app, err := s.apps.Apply(ctx, a, req.JobId, in)
	if err != nil {
		return nil, mapAppErr(err)
	}
	return gen.ApplyToJob201JSONResponse(created(app)), nil
}

// QuickApplyToJob implements gen.StrictServerInterface.
func (s *Server) QuickApplyToJob(ctx context.Context, req gen.QuickApplyToJobRequestObject) (gen.QuickApplyToJobResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	app, err := s.apps.Apply(ctx, a, req.JobId, applications.ApplyInput{Quick: true, IdempotencyKey: req.Params.IdempotencyKey})
	if err != nil {
		return nil, mapAppErr(err)
	}
	return gen.QuickApplyToJob201JSONResponse(created(app)), nil
}

func deref[T any](p *T) T {
	var zero T
	if p == nil {
		return zero
	}
	return *p
}

func appJob(v applications.SeekerView) gen.ApplicationJob {
	return gen.ApplicationJob{
		Id: v.Job.ID, Slug: v.Job.Slug, Title: v.Job.Title, Status: gen.ApplicationJobStatus(v.Job.Status),
		Organization: gen.ApplicationOrganization{Id: v.Job.OrgID, Name: v.Job.OrgName, Slug: v.Job.OrgSlug, LogoUrl: nval(v.LogoURL)},
	}
}

func resumeOf(app domain.Application) gen.ResumeSnapshot {
	return gen.ResumeSnapshot{Url: domain.ResumePath(app.ID), FileName: app.Resume.FileName, ContentType: app.Resume.ContentType}
}

// ListMyApplications implements gen.StrictServerInterface.
func (s *Server) ListMyApplications(ctx context.Context, req gen.ListMyApplicationsRequestObject) (gen.ListMyApplicationsResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := orDefault(req.Params.Page, 1), orDefault(req.Params.PerPage, 20)
	f := applications.SeekerFilter{
		ByStatusUpdate: req.Params.Sort != nil && *req.Params.Sort == gen.ListMyApplicationsParamsSortStatusUpdatedAtDesc,
		JobID:          req.Params.JobId,
		Limit:          int(perPage), Offset: (int(page) - 1) * int(perPage),
	}
	if req.Params.Status != nil {
		st := domain.ApplicationStatus(*req.Params.Status)
		f.Status = &st
	}
	res, err := s.apps.MyApplications(ctx, a, f)
	if err != nil {
		return nil, mapAppErr(err)
	}
	items := make([]gen.MyApplication, len(res.Items))
	for i, v := range res.Items {
		items[i] = gen.MyApplication{
			Id: v.ID, Job: appJob(v), Status: gen.ApplicationStatus(v.Status), AppliedAt: v.AppliedAt, StatusUpdatedAt: v.StatusUpdatedAt,
		}
	}
	return gen.ListMyApplications200JSONResponse(gen.MyApplicationListEnvelope{
		Success: true, Data: items,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage)},
	}), nil
}

// GetMyApplication implements gen.StrictServerInterface.
func (s *Server) GetMyApplication(ctx context.Context, req gen.GetMyApplicationRequestObject) (gen.GetMyApplicationResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.apps.MyApplication(ctx, a, req.ApplicationId)
	if err != nil {
		return nil, mapAppErr(err)
	}
	answers := nullable.NewNullNullable[map[string]string]()
	if v.Answers != nil {
		answers = nullable.NewNullableWithValue(v.Answers)
	}
	return gen.GetMyApplication200JSONResponse(gen.MyApplicationEnvelope{
		Success: true,
		Data: gen.MyApplicationDetail{
			Id: v.ID, Job: appJob(v), Status: gen.ApplicationStatus(v.Status), CoverLetter: nval(v.CoverLetter),
			Resume: resumeOf(v.Application), Answers: answers, AppliedAt: v.AppliedAt, StatusUpdatedAt: v.StatusUpdatedAt,
		},
	}), nil
}

// GetApplicationResume implements gen.StrictServerInterface.
func (s *Server) GetApplicationResume(ctx context.Context, req gen.GetApplicationResumeRequestObject) (gen.GetApplicationResumeResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	url, exp, err := s.apps.ResumeDownload(ctx, a, req.ApplicationId)
	if err != nil {
		return nil, mapAppErr(err)
	}
	return gen.GetApplicationResume200JSONResponse(gen.ResumeDownloadEnvelope{
		Success: true, Data: gen.ResumeDownload{Url: url, ExpiresAt: exp.UTC()},
	}), nil
}

// ListApplicants implements gen.StrictServerInterface.
func (s *Server) ListApplicants(ctx context.Context, req gen.ListApplicantsRequestObject) (gen.ListApplicantsResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := orDefault(req.Params.Page, 1), orDefault(req.Params.PerPage, 20)
	f := applications.ApplicantFilter{
		ByAtsScore: req.Params.Sort != nil && *req.Params.Sort == gen.ListApplicantsParamsSortAtsScoreDesc,
		SkillID:    req.Params.SkillId, MinAtsScore: req.Params.MinAtsScore, BadgeSkillID: req.Params.BadgeSkillId,
		Limit: int(perPage), Offset: (int(page) - 1) * int(perPage),
	}
	if req.Params.Status != nil {
		st := domain.ApplicationStatus(*req.Params.Status)
		f.Status = &st
	}
	res, err := s.apps.Applicants(ctx, a, req.JobId, f)
	if err != nil {
		return nil, mapAppErr(err)
	}
	items := make([]gen.Applicant, len(res.Items))
	for i, v := range res.Items {
		u := gen.ApplicantUser{
			Id: v.UserID, FullName: nullable.NewNullNullable[string](), AvatarUrl: nval(v.AvatarURL),
			Headline: nullable.NewNullNullable[string](), LocationCity: nullable.NewNullNullable[string](),
			ProfileCompleteness: nullable.NewNullNullable[int32](),
		}
		if p := v.Profile; p != nil {
			u.FullName = nullable.NewNullableWithValue(p.FullName)
			u.Headline, u.LocationCity = nval(p.Headline), nval(p.City)
			u.ProfileCompleteness = nullable.NewNullableWithValue(p.Completeness)
		}
		badges := make([]gen.SkillBadge, len(v.SkillBadges))
		for j, b := range v.SkillBadges {
			badges[j] = gen.SkillBadge{
				Id: b.ID, Score: b.Score, IssuedAt: b.IssuedAt,
				Skill: gen.BadgeSkill{Id: b.SkillID, Name: b.Skill.Name, Category: b.Skill.Category},
			}
		}
		items[i] = gen.Applicant{
			Id: v.ID, User: u, Status: gen.ApplicationStatus(v.Status), CoverLetter: nval(v.CoverLetter), Resume: resumeOf(v.Application),
			AtsScore: nval(v.AtsScore), SkillBadges: badges, AppliedAt: v.AppliedAt, StatusUpdatedAt: v.StatusUpdatedAt,
		}
	}
	return gen.ListApplicants200JSONResponse(gen.ApplicantListEnvelope{
		Success: true, Data: items,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage)},
	}), nil
}

func statusChange(app domain.Application) gen.ApplicationStatusChange {
	return gen.ApplicationStatusChange{Id: app.ID, Status: gen.ApplicationStatus(app.Status), StatusUpdatedAt: app.StatusUpdatedAt}
}

// UpdateApplicationStatus implements gen.StrictServerInterface.
func (s *Server) UpdateApplicationStatus(ctx context.Context, req gen.UpdateApplicationStatusRequestObject) (gen.UpdateApplicationStatusResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	app, err := s.apps.UpdateStatus(ctx, a, req.ApplicationId, domain.ApplicationStatus(req.Body.Status))
	if err != nil {
		return nil, mapAppErr(err)
	}
	msg := msgStatusUpdated
	return gen.UpdateApplicationStatus200JSONResponse(gen.ApplicationStatusEnvelope{Success: true, Message: &msg, Data: statusChange(app)}), nil
}

// BulkUpdateApplicationStatus implements gen.StrictServerInterface.
func (s *Server) BulkUpdateApplicationStatus(ctx context.Context, req gen.BulkUpdateApplicationStatusRequestObject) (gen.BulkUpdateApplicationStatusResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	apps, err := s.apps.BulkUpdateStatus(ctx, a, req.Body.ApplicationIds, domain.ApplicationStatus(req.Body.Status))
	if err != nil {
		return nil, mapAppErr(err)
	}
	out := make([]gen.ApplicationStatusChange, len(apps))
	for i, app := range apps {
		out[i] = statusChange(app)
	}
	msg := msgStatusUpdated
	return gen.BulkUpdateApplicationStatus200JSONResponse(gen.ApplicationStatusListEnvelope{Success: true, Message: &msg, Data: out}), nil
}

func dateRange(from, to *openapi_types.Date) applications.Range {
	var r applications.Range
	if from != nil {
		t := from.Time
		r.From = &t
	}
	if to != nil {
		t := to.Time
		r.To = &t
	}
	return r
}

// GetListingAnalytics implements gen.StrictServerInterface.
func (s *Server) GetListingAnalytics(ctx context.Context, req gen.GetListingAnalyticsRequestObject) (gen.GetListingAnalyticsResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	var jobID *uuid.UUID
	if req.Params.JobId != nil {
		id := *req.Params.JobId
		jobID = &id
	}
	rows, err := s.apps.ListingAnalytics(ctx, a, jobID, dateRange(req.Params.StartDate, req.Params.EndDate))
	if err != nil {
		return nil, mapAppErr(err)
	}
	out := make([]gen.ListingAnalytics, len(rows))
	for i, r := range rows {
		out[i] = gen.ListingAnalytics{
			JobId: r.JobID, JobTitle: r.JobTitle, Views: r.Views, Clicks: nullable.NewNullNullable[int64](),
			Applications: r.Applications, ConversionRate: nval(r.ConversionRate()), TimeToHireDays: nval(r.HireDays),
		}
	}
	return gen.GetListingAnalytics200JSONResponse(gen.ListingAnalyticsEnvelope{Success: true, Data: out}), nil
}

// GetFunnelAnalytics implements gen.StrictServerInterface.
func (s *Server) GetFunnelAnalytics(ctx context.Context, req gen.GetFunnelAnalyticsRequestObject) (gen.GetFunnelAnalyticsResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	f, err := s.apps.FunnelAnalytics(ctx, a, dateRange(req.Params.StartDate, req.Params.EndDate))
	if err != nil {
		return nil, mapAppErr(err)
	}
	var total int64
	for _, n := range f.ByStatus {
		total += n
	}
	return gen.GetFunnelAnalytics200JSONResponse(gen.FunnelAnalyticsEnvelope{
		Success: true,
		Data: gen.FunnelAnalytics{
			TotalApplications: total,
			ByStatus: gen.StatusCounts{
				Submitted: f.ByStatus[domain.AppSubmitted], Reviewed: f.ByStatus[domain.AppReviewed],
				Shortlisted: f.ByStatus[domain.AppShortlisted], Interview: f.ByStatus[domain.AppInterview],
				Offered: f.ByStatus[domain.AppOffered], Rejected: f.ByStatus[domain.AppRejected],
			},
			AvgTimeToHireDays: nval(f.HireDays),
			SourceBreakdown:   nullable.NewNullNullable[gen.SourceBreakdown](),
		},
	}), nil
}

// GetOrganizationAnalytics implements gen.StrictServerInterface.
func (s *Server) GetOrganizationAnalytics(ctx context.Context, _ gen.GetOrganizationAnalyticsRequestObject) (gen.GetOrganizationAnalyticsResponseObject, error) {
	a, err := appActor(ctx)
	if err != nil {
		return nil, err
	}
	t, err := s.apps.OrganizationAnalytics(ctx, a)
	if err != nil {
		return nil, mapAppErr(err)
	}
	return gen.GetOrganizationAnalytics200JSONResponse(gen.OrganizationAnalyticsEnvelope{
		Success: true,
		Data: gen.OrganizationAnalytics{
			TotalJobs: t.TotalJobs, ActiveJobs: t.ActiveJobs, TotalApplications: t.TotalApplications,
			ProfileViews: nullable.NewNullNullable[int64](), Followers: nullable.NewNullNullable[int64](),
		},
	}), nil
}
