package httptransport

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/oapi-codegen/nullable"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/saved"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

// Saved jobs, saved searches and job alerts (API.md §6.12, FR-351–FR-356,
// S9).

func savedActor(ctx context.Context) (saved.Actor, error) {
	a, err := actor(ctx)
	if err != nil {
		return saved.Actor{}, err
	}
	return saved.Actor{UserID: a.UserID, Role: a.Role}, nil
}

// savedFlags is the is_saved of jobs for the caller: all false without a
// token, for other roles, or when saved jobs are not wired. is_saved is not
// essential to a search or a job page, so a failed lookup is logged and
// shows the jobs as not saved instead of failing the request.
func (s *Server) savedFlags(ctx context.Context, ids []uuid.UUID) map[uuid.UUID]bool {
	a, ok := optionalActor(ctx)
	if !ok || s.saved == nil {
		return map[uuid.UUID]bool{}
	}
	flags, err := s.saved.SavedAmong(ctx, a, ids)
	if err != nil {
		s.log.WarnContext(ctx, "saved flags unavailable", "error", err.Error())
		return map[uuid.UUID]bool{}
	}
	return flags
}

// optionalActor is the caller of an operation that also serves anonymous
// callers.
func optionalActor(ctx context.Context) (saved.Actor, bool) {
	a, err := savedActor(ctx)
	return a, err == nil
}

const msgSavedSearchLimit = "you already have the maximum number of saved searches"

// mapSavedErr is mapErr with the saved-search cap message.
func mapSavedErr(err error) error {
	if errors.Is(err, domain.ErrLimitReached) {
		return httpx.NewError(http.StatusUnprocessableEntity, codeLimitReached, msgSavedSearchLimit)
	}
	return mapErr(err)
}

// SaveJob implements gen.StrictServerInterface.
func (s *Server) SaveJob(ctx context.Context, req gen.SaveJobRequestObject) (gen.SaveJobResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	at, created, err := s.saved.SaveJob(ctx, a, req.JobId)
	if err != nil {
		return nil, mapErr(err)
	}
	env := gen.SavedJobRefEnvelope{Success: true, Data: gen.SavedJobRef{JobId: req.JobId, SavedAt: at}}
	if created {
		return gen.SaveJob201JSONResponse(env), nil
	}
	return gen.SaveJob200JSONResponse(env), nil
}

// UnsaveJob implements gen.StrictServerInterface.
func (s *Server) UnsaveJob(ctx context.Context, req gen.UnsaveJobRequestObject) (gen.UnsaveJobResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.saved.UnsaveJob(ctx, a, req.JobId); err != nil {
		return nil, mapErr(err)
	}
	return gen.UnsaveJob200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}

// ListSavedJobs implements gen.StrictServerInterface.
func (s *Server) ListSavedJobs(ctx context.Context, req gen.ListSavedJobsRequestObject) (gen.ListSavedJobsResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	page, perPage := orDefault(req.Params.Page, 1), orDefault(req.Params.PerPage, 20)
	items, total, err := s.saved.SavedJobs(ctx, a, int(page), int(perPage))
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.SavedJobItem, len(items))
	for i, j := range items {
		data[i] = gen.SavedJobItem{
			Id: j.JobID, Slug: j.Slug, Title: j.Title,
			Organization:   toOrgCard(j.Org, j.LogoURL),
			EmploymentType: gen.JobEmploymentType(j.EmploymentType), ExperienceLevel: gen.JobExperienceLevel(j.ExperienceLevel),
			LocationCity: nval(j.City), LocationProvince: nval(j.Province), IsRemote: j.IsRemote,
			SalaryMin: nval(j.SalaryMin), SalaryMax: nval(j.SalaryMax), Currency: j.Currency,
			ApplicationDeadline: toDate(j.Deadline), Status: gen.SavedJobItemStatus(j.Status),
			PostedAt: j.PostedAt, SavedAt: j.SavedAt,
		}
	}
	return gen.ListSavedJobs200JSONResponse(gen.SavedJobListEnvelope{
		Success: true, Data: data,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: total, TotalPages: totalPages(total, perPage)},
	}), nil
}

func fromFilter(f gen.SavedSearchFilter) domain.SearchFilter {
	out := domain.SearchFilter{
		City: f.LocationCity, Province: f.LocationProvince, IsRemote: f.IsRemote,
		SalaryMin: f.SalaryMin, SalaryMax: f.SalaryMax, CategoryID: f.CategoryId, OrganizationID: f.OrganizationId,
		ExperienceYearsMin: f.ExperienceYearsMin,
	}
	if f.Q != nil {
		out.Q = *f.Q
	}
	if f.EmploymentType != nil {
		for _, t := range *f.EmploymentType {
			out.EmploymentTypes = append(out.EmploymentTypes, domain.EmploymentType(t))
		}
	}
	if f.ExperienceLevel != nil {
		for _, l := range *f.ExperienceLevel {
			out.ExperienceLevels = append(out.ExperienceLevels, domain.ExperienceLevel(l))
		}
	}
	return out
}

func toFilter(f domain.SearchFilter) gen.SavedSearchFilter {
	out := gen.SavedSearchFilter{
		LocationCity: f.City, LocationProvince: f.Province, IsRemote: f.IsRemote,
		SalaryMin: f.SalaryMin, SalaryMax: f.SalaryMax, CategoryId: f.CategoryID, OrganizationId: f.OrganizationID,
		ExperienceYearsMin: f.ExperienceYearsMin,
	}
	if f.Q != "" {
		q := f.Q
		out.Q = &q
	}
	if len(f.EmploymentTypes) > 0 {
		ts := make([]gen.JobEmploymentType, len(f.EmploymentTypes))
		for i, t := range f.EmploymentTypes {
			ts[i] = gen.JobEmploymentType(t)
		}
		out.EmploymentType = &ts
	}
	if len(f.ExperienceLevels) > 0 {
		ls := make([]gen.JobExperienceLevel, len(f.ExperienceLevels))
		for i, l := range f.ExperienceLevels {
			ls[i] = gen.JobExperienceLevel(l)
		}
		out.ExperienceLevel = &ls
	}
	return out
}

func toSavedSearch(ss domain.SavedSearch) gen.SavedSearch {
	last := nullable.NewNullNullable[time.Time]()
	if ss.LastAlertAt != nil {
		last = nullable.NewNullableWithValue(*ss.LastAlertAt)
	}
	return gen.SavedSearch{
		Id: ss.ID, Name: ss.Name, FilterParams: toFilter(ss.Filter), AlertFrequency: gen.AlertFrequency(ss.Frequency),
		LastAlertAt: last, CreatedAt: ss.CreatedAt, UpdatedAt: ss.UpdatedAt,
	}
}

// ListSavedSearches implements gen.StrictServerInterface.
func (s *Server) ListSavedSearches(ctx context.Context, _ gen.ListSavedSearchesRequestObject) (gen.ListSavedSearchesResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.saved.Searches(ctx, a)
	if err != nil {
		return nil, mapErr(err)
	}
	data := make([]gen.SavedSearch, len(list))
	for i, ss := range list {
		data[i] = toSavedSearch(ss)
	}
	return gen.ListSavedSearches200JSONResponse(gen.SavedSearchListEnvelope{Success: true, Data: data}), nil
}

// CreateSavedSearch implements gen.StrictServerInterface.
func (s *Server) CreateSavedSearch(ctx context.Context, req gen.CreateSavedSearchRequestObject) (gen.CreateSavedSearchResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	in := saved.SearchInput{Name: req.Body.Name, Filter: fromFilter(req.Body.FilterParams)}
	if req.Body.AlertFrequency != nil {
		in.Frequency = domain.AlertFrequency(*req.Body.AlertFrequency)
	}
	ss, err := s.saved.CreateSearch(ctx, a, in)
	if err != nil {
		return nil, mapSavedErr(err)
	}
	return gen.CreateSavedSearch201JSONResponse(gen.SavedSearchEnvelope{Success: true, Data: toSavedSearch(ss)}), nil
}

// UpdateSavedSearch implements gen.StrictServerInterface.
func (s *Server) UpdateSavedSearch(ctx context.Context, req gen.UpdateSavedSearchRequestObject) (gen.UpdateSavedSearchResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	p := saved.SearchPatch{Name: req.Body.Name}
	if req.Body.FilterParams != nil {
		f := fromFilter(*req.Body.FilterParams)
		p.Filter = &f
	}
	if req.Body.AlertFrequency != nil {
		f := domain.AlertFrequency(*req.Body.AlertFrequency)
		p.Frequency = &f
	}
	ss, err := s.saved.UpdateSearch(ctx, a, req.Id, p)
	if err != nil {
		return nil, mapSavedErr(err)
	}
	return gen.UpdateSavedSearch200JSONResponse(gen.SavedSearchEnvelope{Success: true, Data: toSavedSearch(ss)}), nil
}

// DeleteSavedSearch implements gen.StrictServerInterface.
func (s *Server) DeleteSavedSearch(ctx context.Context, req gen.DeleteSavedSearchRequestObject) (gen.DeleteSavedSearchResponseObject, error) {
	a, err := savedActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.saved.DeleteSearch(ctx, a, req.Id); err != nil {
		return nil, mapErr(err)
	}
	return gen.DeleteSavedSearch200JSONResponse{DeletedJSONResponse: deletedOK()}, nil
}
