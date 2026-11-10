package httptransport

import (
	"context"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Job endpoints (API.md §6.5–6.8, §6.12 categories, FR-301–FR-310).

func jobActor(ctx context.Context) (jobs.Actor, error) {
	a, err := actor(ctx)
	if err != nil {
		return jobs.Actor{}, err
	}
	return jobs.Actor{UserID: a.UserID, Role: a.Role}, nil
}

func toDate(t *time.Time) nullable.Nullable[openapi_types.Date] {
	if t == nil {
		return nullable.NewNullNullable[openapi_types.Date]()
	}
	return nullable.NewNullableWithValue(openapi_types.Date{Time: *t})
}

func fromDate(d openapi_types.Date) time.Time {
	y, m, day := d.Date()
	return time.Date(y, m, day, 0, 0, 0, 0, time.UTC)
}

func skillRefs(ids []uuid.UUID, names map[uuid.UUID]string) []gen.JobSkillRef {
	out := make([]gen.JobSkillRef, 0, len(ids))
	for _, id := range ids {
		ref := gen.JobSkillRef{Id: id, Name: nullable.NewNullNullable[string]()}
		if names != nil {
			n, ok := names[id]
			if !ok {
				// The skill left the master list; it is not shown.
				continue
			}
			ref.Name = nullable.NewNullableWithValue(n)
		}
		out = append(out, ref)
	}
	return out
}

func toJob(v jobs.View) gen.Job {
	j := v.Job
	cat := nullable.NewNullNullable[gen.JobCategoryRef]()
	if v.Category != nil {
		cat = nullable.NewNullableWithValue(gen.JobCategoryRef{Id: v.Category.ID, Name: v.Category.Name, Slug: v.Category.Slug})
	}
	return gen.Job{
		Id: j.ID, OrganizationId: j.OrganizationID, Slug: j.Slug, Title: j.Title, Description: j.Description,
		Requirements: nval(j.Requirements), EmploymentType: gen.JobEmploymentType(j.EmploymentType),
		ExperienceLevel: gen.JobExperienceLevel(j.ExperienceLevel), LocationCity: nval(j.City),
		LocationProvince: nval(j.Province), IsRemote: j.IsRemote, SalaryMin: nval(j.SalaryMin), SalaryMax: nval(j.SalaryMax),
		Currency: j.Currency, DurationMonths: nval(j.DurationMonths), StartDate: toDate(j.StartDate),
		ApplicationDeadline: toDate(j.Deadline), ExperienceYearsMin: j.ExperienceYearsMin,
		Visibility: gen.JobVisibility(j.Visibility), AudienceOrganizationId: nval(j.AudienceOrgID), Category: cat,
		RequiredSkills: skillRefs(j.RequiredSkills, v.SkillNames), NiceToHaveSkills: skillRefs(j.NiceSkills, v.SkillNames),
		IsFeatured: j.IsFeatured, IsSponsored: j.IsSponsored, Status: gen.JobStatus(j.Status),
		ModerationStatus: gen.ModerationStatus(j.Moderation), ViewCount: j.ViewCount, ApplicationCount: j.ApplicationCount,
		PostedAt: nval(j.PostedAt), ClosedAt: nval(j.ClosedAt), CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt,
	}
}

func jobEnvelope(v jobs.View, msg string) gen.JobEnvelope {
	e := gen.JobEnvelope{Success: true, Data: toJob(v)}
	if msg != "" {
		e.Message = &msg
	}
	return e
}

func optDate(v nullable.Nullable[openapi_types.Date]) jobs.Opt[time.Time] {
	o := opt(v)
	if !o.Set || o.Value == nil {
		return jobs.Opt[time.Time]{Set: o.Set}
	}
	t := fromDate(*o.Value)
	return jobs.Opt[time.Time]{Set: true, V: &t}
}

func jobsOpt[T any](v nullable.Nullable[T]) jobs.Opt[T] {
	o := opt(v)
	return jobs.Opt[T]{Set: o.Set, V: o.Value}
}

func dateOrNil(v nullable.Nullable[openapi_types.Date]) *time.Time {
	d := optional(v)
	if d == nil {
		return nil
	}
	t := fromDate(*d)
	return &t
}

func orDefault[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

func skillList(p *gen.JobSkillIds) []uuid.UUID {
	if p == nil {
		return nil
	}
	return *p
}

// CreateJob implements gen.StrictServerInterface.
func (s *Server) CreateJob(ctx context.Context, req gen.CreateJobRequestObject) (gen.CreateJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	v, err := s.jobs.Create(ctx, a, jobs.CreateInput{Job: domain.Job{
		Title: b.Title, Description: b.Description, Requirements: optional(b.Requirements),
		EmploymentType: domain.EmploymentType(b.EmploymentType), ExperienceLevel: domain.ExperienceLevel(b.ExperienceLevel),
		City: optional(b.LocationCity), Province: optional(b.LocationProvince), IsRemote: orDefault(b.IsRemote, false),
		SalaryMin: optional(b.SalaryMin), SalaryMax: optional(b.SalaryMax), Currency: orDefault(b.Currency, "IDR"),
		DurationMonths: optional(b.DurationMonths), StartDate: dateOrNil(b.StartDate), Deadline: dateOrNil(b.ApplicationDeadline),
		ExperienceYearsMin: orDefault(b.ExperienceYearsMin, 0),
		Visibility:         domain.Visibility(orDefault(b.Visibility, gen.Public)), AudienceOrgID: optional(b.AudienceOrganizationId),
		CategoryID: optional(b.CategoryId), RequiredSkills: skillList(b.RequiredSkills), NiceSkills: skillList(b.NiceToHaveSkills),
		IsFeatured: orDefault(b.IsFeatured, false), IsSponsored: orDefault(b.IsSponsored, false),
	}})
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CreateJob201JSONResponse(jobEnvelope(v, "Job created successfully")), nil
}

// UpdateJob implements gen.StrictServerInterface.
func (s *Server) UpdateJob(ctx context.Context, req gen.UpdateJobRequestObject) (gen.UpdateJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	p := jobs.Patch{
		Title: b.Title, Description: b.Description, Requirements: jobsOpt(b.Requirements),
		City: jobsOpt(b.LocationCity), Province: jobsOpt(b.LocationProvince), IsRemote: b.IsRemote,
		SalaryMin: jobsOpt(b.SalaryMin), SalaryMax: jobsOpt(b.SalaryMax), Currency: b.Currency,
		DurationMonths: jobsOpt(b.DurationMonths), StartDate: optDate(b.StartDate), Deadline: optDate(b.ApplicationDeadline),
		ExperienceYearsMin: b.ExperienceYearsMin, AudienceOrgID: jobsOpt(b.AudienceOrganizationId),
		CategoryID: jobsOpt(b.CategoryId), IsFeatured: b.IsFeatured, IsSponsored: b.IsSponsored,
	}
	if b.EmploymentType != nil {
		t := domain.EmploymentType(*b.EmploymentType)
		p.EmploymentType = &t
	}
	if b.ExperienceLevel != nil {
		l := domain.ExperienceLevel(*b.ExperienceLevel)
		p.ExperienceLevel = &l
	}
	if b.Visibility != nil {
		vis := domain.Visibility(*b.Visibility)
		p.Visibility = &vis
	}
	if b.RequiredSkills != nil {
		ids := skillList(b.RequiredSkills)
		p.RequiredSkills = &ids
	}
	if b.NiceToHaveSkills != nil {
		ids := skillList(b.NiceToHaveSkills)
		p.NiceSkills = &ids
	}
	v, err := s.jobs.Update(ctx, a, req.JobId, p)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.UpdateJob200JSONResponse(jobEnvelope(v, "")), nil
}

// GetJob implements gen.StrictServerInterface.
func (s *Server) GetJob(ctx context.Context, req gen.GetJobRequestObject) (gen.GetJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.jobs.Get(ctx, a, req.JobId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetJob200JSONResponse(jobEnvelope(v, "")), nil
}

// DeleteJob implements gen.StrictServerInterface.
func (s *Server) DeleteJob(ctx context.Context, req gen.DeleteJobRequestObject) (gen.DeleteJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.jobs.Delete(ctx, a, req.JobId); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteJob200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// PublishJob implements gen.StrictServerInterface.
func (s *Server) PublishJob(ctx context.Context, req gen.PublishJobRequestObject) (gen.PublishJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.jobs.Publish(ctx, a, req.JobId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.PublishJob200JSONResponse(jobEnvelope(v, "Job published successfully")), nil
}

// CloseJob implements gen.StrictServerInterface.
func (s *Server) CloseJob(ctx context.Context, req gen.CloseJobRequestObject) (gen.CloseJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.jobs.Close(ctx, a, req.JobId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.CloseJob200JSONResponse(jobEnvelope(v, "Job closed")), nil
}

// DuplicateJob implements gen.StrictServerInterface.
func (s *Server) DuplicateJob(ctx context.Context, req gen.DuplicateJobRequestObject) (gen.DuplicateJobResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.jobs.Duplicate(ctx, a, req.JobId)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.DuplicateJob201JSONResponse(jobEnvelope(v, "Job duplicated")), nil
}

// ListMyJobs implements gen.StrictServerInterface.
func (s *Server) ListMyJobs(ctx context.Context, req gen.ListMyJobsRequestObject) (gen.ListMyJobsResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := orDefault(req.Params.Page, 1), orDefault(req.Params.PerPage, 20)
	q := jobs.ListQuery{Page: int(page), PerPage: int(perPage), ByApplications: req.Params.Sort != nil && *req.Params.Sort == gen.ListMyJobsParamsSortApplicationCountDesc}
	if req.Params.Status != nil {
		st := domain.JobStatus(*req.Params.Status)
		q.Status = &st
	}
	res, err := s.jobs.ListMine(ctx, a, q)
	if err != nil {
		return nil, mapErr(err)
	}
	items := make([]gen.MyJob, len(res.Items))
	for i, j := range res.Items {
		items[i] = gen.MyJob{
			Id: j.ID, Slug: j.Slug, Title: j.Title, Status: gen.JobStatus(j.Status),
			ModerationStatus: gen.ModerationStatus(j.Moderation), Visibility: gen.JobVisibility(j.Visibility),
			EmploymentType: gen.JobEmploymentType(j.EmploymentType), ExperienceLevel: gen.JobExperienceLevel(j.ExperienceLevel),
			LocationCity: nval(j.City), IsRemote: j.IsRemote, IsFeatured: j.IsFeatured, IsSponsored: j.IsSponsored,
			ApplicationDeadline: toDate(j.Deadline), ViewCount: j.ViewCount, ApplicationCount: j.ApplicationCount,
			PostedAt: nval(j.PostedAt), ClosedAt: nval(j.ClosedAt), CreatedAt: j.CreatedAt, UpdatedAt: j.UpdatedAt,
		}
	}
	return gen.ListMyJobs200JSONResponse(gen.MyJobListEnvelope{
		Success: true, Data: items,
		Meta: gen.MyJobsMeta{
			Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage),
			StatusCounts: gen.JobStatusCounts{
				Draft: res.Counts[domain.JobDraft], Active: res.Counts[domain.JobActive],
				Closed: res.Counts[domain.JobClosed], Expired: res.Counts[domain.JobExpired],
			},
		},
	}), nil
}

// GetPublishEntitlements implements gen.StrictServerInterface.
func (s *Server) GetPublishEntitlements(ctx context.Context, _ gen.GetPublishEntitlementsRequestObject) (gen.GetPublishEntitlementsResponseObject, error) {
	a, err := jobActor(ctx)
	if err != nil {
		return nil, err
	}
	e, err := s.jobs.PublishEntitlements(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	return gen.GetPublishEntitlements200JSONResponse(gen.PublishEntitlementsEnvelope{Success: true, Data: gen.PublishEntitlements{
		PlanName: nval(e.PlanName), Trial: e.Trial, ValidUntil: nval(e.ValidUntil), UnlimitedPosts: e.Unlimited,
		SubscriptionPostsRemaining: e.SubscriptionPosts, PostCreditsRemaining: e.Credits,
		Featured: e.Featured, Sponsored: e.Sponsored,
	}}), nil
}

// ListCategories implements gen.StrictServerInterface.
func (s *Server) ListCategories(ctx context.Context, _ gen.ListCategoriesRequestObject) (gen.ListCategoriesResponseObject, error) {
	tree, err := s.jobs.Categories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]gen.JobCategory, len(tree))
	for i, n := range tree {
		ch := make([]gen.JobCategoryRef, len(n.Children))
		for k, c := range n.Children {
			ch[k] = gen.JobCategoryRef{Id: c.ID, Name: c.Name, Slug: c.Slug}
		}
		out[i] = gen.JobCategory{Id: n.ID, Name: n.Name, Slug: n.Slug, Children: ch}
	}
	return gen.ListCategories200JSONResponse(gen.CategoryListEnvelope{Success: true, Data: out}), nil
}

// totalPages is the page count of total items, per_page at a time.
func totalPages(total int64, perPage int32) int32 {
	n := (total + int64(perPage) - 1) / int64(perPage)
	switch {
	case n < 0:
		return 0
	case n > math.MaxInt32:
		return math.MaxInt32
	}
	return int32(n)
}
