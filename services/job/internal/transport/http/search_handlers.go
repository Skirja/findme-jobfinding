package httptransport

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Public job search and detail (API.md §6.3–6.4, FR-311–FR-318, S7).

type clientIPKey struct{}

// requestClientIP puts the client IP (behind the gateway, ADR-0010) in the
// context: the anonymous viewer of a job (FR-316).
func requestClientIP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientIPKey{}, ratelimit.ClientIP(r))))
	})
}

// viewer is the user of a verified token, else the client IP.
func viewer(ctx context.Context) jobs.Viewer {
	if c, ok := authjwt.FromContext(ctx); ok {
		if id, err := uuid.Parse(c.Subject); err == nil {
			return jobs.UserViewer(id)
		}
	}
	ip, _ := ctx.Value(clientIPKey{}).(string)
	return jobs.IPViewer(ip)
}

// caller is the signed-in user of an optional-auth request, nil when
// anonymous: campus_only jobs depend on it (S10).
func caller(ctx context.Context) *jobs.Actor {
	a, err := jobActor(ctx)
	if err != nil {
		return nil
	}
	return &a
}

func toOrgCard(o jobs.OrgCard, logo *string) gen.JobOrganization {
	return gen.JobOrganization{
		Id: o.ID, Type: gen.JobOrganizationType(o.Type), Name: o.Name, Slug: o.Slug, LogoUrl: nval(logo),
		VerificationStatus: gen.JobOrganizationVerificationStatus(o.Verification),
	}
}

// postedAt is the publish time of a public job; every public job has one
// (published jobs always carry posted_at).
func postedAt(j domain.Job) time.Time {
	if j.PostedAt != nil {
		return *j.PostedAt
	}
	return j.CreatedAt
}

// SearchJobs implements gen.StrictServerInterface.
func (s *Server) SearchJobs(ctx context.Context, req gen.SearchJobsRequestObject) (gen.SearchJobsResponseObject, error) {
	p := req.Params
	page, perPage := orDefault(p.Page, 1), orDefault(p.PerPage, jobs.DefaultPerPage)
	q := jobs.SearchQuery{
		City: p.LocationCity, Province: p.LocationProvince, IsRemote: p.IsRemote,
		SalaryMin: p.SalaryMin, SalaryMax: p.SalaryMax, CategoryID: p.CategoryId, OrganizationID: p.OrganizationId,
		ExperienceYearsMax: p.ExperienceYearsMin,
		Page:               int(page), PerPage: int(perPage),
	}
	if p.Q != nil {
		q.Q = *p.Q
	}
	if p.EmploymentType != nil {
		for _, t := range *p.EmploymentType {
			q.EmploymentTypes = append(q.EmploymentTypes, domain.EmploymentType(t))
		}
	}
	if p.ExperienceLevel != nil {
		for _, l := range *p.ExperienceLevel {
			q.ExperienceLevels = append(q.ExperienceLevels, domain.ExperienceLevel(l))
		}
	}
	if p.Sort != nil {
		q.Sort = jobs.SearchSort(*p.Sort)
	}
	res, err := s.jobs.Search(ctx, caller(ctx), q)
	if err != nil {
		return nil, mapErr(err)
	}
	ids := make([]uuid.UUID, len(res.Items))
	for i, h := range res.Items {
		ids[i] = h.Job.ID
	}
	flags := s.savedFlags(ctx, ids)
	items := make([]gen.JobListItem, len(res.Items))
	for i, h := range res.Items {
		j := h.Job
		items[i] = gen.JobListItem{
			Id: j.ID, Slug: j.Slug, Title: j.Title, Organization: toOrgCard(h.Org, h.LogoURL),
			EmploymentType: gen.JobEmploymentType(j.EmploymentType), ExperienceLevel: gen.JobExperienceLevel(j.ExperienceLevel),
			LocationCity: nval(j.City), LocationProvince: nval(j.Province), IsRemote: j.IsRemote,
			SalaryMin: nval(j.SalaryMin), SalaryMax: nval(j.SalaryMax), Currency: j.Currency,
			DurationMonths: nval(j.DurationMonths), ApplicationDeadline: toDate(j.Deadline),
			IsFeatured: j.IsFeatured, IsSponsored: j.IsSponsored,
			ViewCount: j.ViewCount, ApplicationCount: j.ApplicationCount, PostedAt: postedAt(j),
			IsSaved: flags[j.ID],
		}
	}
	return gen.SearchJobs200JSONResponse(gen.JobListEnvelope{
		Success: true, Data: items,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage)},
	}), nil
}

// GetPublicJob implements gen.StrictServerInterface.
func (s *Server) GetPublicJob(ctx context.Context, req gen.GetPublicJobRequestObject) (gen.GetPublicJobResponseObject, error) {
	v, err := s.jobs.PublicJob(ctx, req.Slug, viewer(ctx), caller(ctx))
	if err != nil {
		return nil, mapErr(err)
	}
	j := v.Job
	flags := s.savedFlags(ctx, []uuid.UUID{j.ID})
	cat := nullable.NewNullNullable[gen.JobCategoryRef]()
	if v.Category != nil {
		cat = nullable.NewNullableWithValue(gen.JobCategoryRef{Id: v.Category.ID, Name: v.Category.Name, Slug: v.Category.Slug})
	}
	similar := make([]gen.SimilarJob, len(v.Similar))
	for i, sj := range v.Similar {
		similar[i] = gen.SimilarJob{
			Id: sj.ID, Slug: sj.Slug, Title: sj.Title, OrganizationName: sj.OrgName,
			EmploymentType: gen.JobEmploymentType(sj.EmploymentType), LocationCity: nval(sj.City),
			IsRemote: sj.IsRemote, PostedAt: sj.PostedAt,
		}
	}
	d := gen.JobDetail{
		Id: j.ID, Slug: j.Slug, Title: j.Title, Organization: toOrgCard(v.Org, v.LogoURL),
		Description: j.Description, Requirements: nval(j.Requirements),
		EmploymentType: gen.JobEmploymentType(j.EmploymentType), ExperienceLevel: gen.JobExperienceLevel(j.ExperienceLevel),
		LocationCity: nval(j.City), LocationProvince: nval(j.Province), IsRemote: j.IsRemote,
		SalaryMin: nval(j.SalaryMin), SalaryMax: nval(j.SalaryMax), Currency: j.Currency,
		DurationMonths: nval(j.DurationMonths), StartDate: toDate(j.StartDate), ApplicationDeadline: toDate(j.Deadline),
		ExperienceYearsMin: j.ExperienceYearsMin, Visibility: gen.JobVisibility(j.Visibility),
		AudienceOrganizationId: nval(j.AudienceOrgID), Category: cat,
		RequiredSkills: skillRefs(j.RequiredSkills, v.SkillNames), NiceToHaveSkills: skillRefs(j.NiceSkills, v.SkillNames),
		IsFeatured: j.IsFeatured, IsSponsored: j.IsSponsored, Status: gen.JobDetailStatus(j.Status),
		ViewCount: j.ViewCount, ApplicationCount: j.ApplicationCount, PostedAt: postedAt(j),
		ClosedAt: nval(j.ClosedAt), UpdatedAt: j.UpdatedAt, SimilarJobs: similar, IsSaved: flags[j.ID],
	}
	return gen.GetPublicJob200JSONResponse(gen.JobDetailEnvelope{Success: true, Data: d}), nil
}
