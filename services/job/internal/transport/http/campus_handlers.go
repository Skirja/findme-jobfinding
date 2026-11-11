package httptransport

// Campus directory and statistics (API.md §6.1, FR-801, FR-805, S10,
// ADR-0022).

import (
	"context"
	"net/http"
	"time"

	"github.com/oapi-codegen/nullable"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/campus"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/internal/transport/http/gen"
)

var errCampusNotWired = httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, "campus features are not available")

// ListCampuses implements GET /organizations/campuses.
func (s *Server) ListCampuses(ctx context.Context, req gen.ListCampusesRequestObject) (gen.ListCampusesResponseObject, error) {
	if s.campus == nil {
		return nil, errCampusNotWired
	}
	p := req.Params
	page, perPage := orDefault(p.Page, 1), orDefault(p.PerPage, int32(campus.DefaultPerPage))
	q := ""
	if p.Q != nil {
		q = *p.Q
	}
	res, err := s.campus.Campuses(ctx, q, int(page), int(perPage))
	if err != nil {
		return nil, mapErr(err)
	}
	perPage = min(perPage, campus.MaxPerPage)
	items := make([]gen.CampusSummary, len(res.Items))
	for i, c := range res.Items {
		items[i] = gen.CampusSummary{
			Id: c.ID, Name: c.Name, Slug: c.Slug, LogoUrl: nval(c.LogoURL),
			VerificationStatus: gen.VerificationStatus(c.Verification),
		}
	}
	return gen.ListCampuses200JSONResponse{
		Success: true, Data: items,
		Meta: gen.PageMeta{Page: page, PerPage: perPage, Total: res.Total, TotalPages: totalPages(res.Total, perPage)},
	}, nil
}

// GetCampusStats implements GET /organizations/me/campus-stats.
func (s *Server) GetCampusStats(ctx context.Context, req gen.GetCampusStatsRequestObject) (gen.GetCampusStatsResponseObject, error) {
	if s.campus == nil {
		return nil, errCampusNotWired
	}
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	var start, end *time.Time
	if p.StartDate != nil {
		start = &p.StartDate.Time
	}
	if p.EndDate != nil {
		end = &p.EndDate.Time
	}
	st, err := s.campus.Stats(ctx, campus.Actor{UserID: a.UserID, Role: a.Role}, start, end)
	if err != nil {
		return nil, mapErr(err)
	}
	out := gen.GetCampusStats200JSONResponse{Success: true}
	d := &out.Data
	d.VerifiedStudents = st.VerifiedStudents
	d.StudentsWithApplications = st.Counts.Applying
	d.CampusOnlyJobsActive = st.CampusOnlyJobsActive
	by := st.Counts.ByStatus
	d.ApplicationsByStatus.Submitted = by[domain.AppSubmitted]
	d.ApplicationsByStatus.Reviewed = by[domain.AppReviewed]
	d.ApplicationsByStatus.Shortlisted = by[domain.AppShortlisted]
	d.ApplicationsByStatus.Interview = by[domain.AppInterview]
	d.ApplicationsByStatus.Offered = by[domain.AppOffered]
	d.ApplicationsByStatus.Rejected = by[domain.AppRejected]
	d.Internship.Total = st.Counts.InternshipTotal
	d.Internship.Active = st.Counts.InternshipActive
	// Not tracked: FINDME has no internship record after the offer.
	d.Internship.Completed = nullable.NewNullNullable[int64]()
	d.Internship.DroppedOut = nullable.NewNullNullable[int64]()
	return out, nil
}
