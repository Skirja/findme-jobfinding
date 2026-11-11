package httptransport

// Student affiliations and the campus dashboard (API.md §5.11, FR-801,
// FR-803, FR-804, ADR-0022).

import (
	"context"
	"errors"
	"net/http"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/user/internal/transport/http/gen"
)

// Affiliation error codes (API.md §15).
const (
	codeInvalidState         = "INVALID_STATE"
	codeOrganizationNotFound = "ORGANIZATION_NOT_FOUND"
	msgInvalidState          = "the affiliation was already decided"
	msgOrganizationNotFound  = "you do not belong to a campus organization"
	msgJobUnavailable        = "the campus directory is unavailable; try again"
)

// mapAffiliationErr maps the affiliation errors, then the shared ones.
func mapAffiliationErr(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidState):
		return httpx.NewError(http.StatusConflict, codeInvalidState, msgInvalidState)
	case errors.Is(err, domain.ErrOrganizationNotFound):
		return httpx.NewError(http.StatusNotFound, codeOrganizationNotFound, msgOrganizationNotFound)
	case errors.Is(err, domain.ErrUnavailable):
		return httpx.NewError(http.StatusServiceUnavailable, httpx.CodeUnavailable, msgJobUnavailable)
	}
	return mapErr(err)
}

func hasEvidence(a domain.Affiliation) bool { return a.EvidenceKey != nil }

func toAffiliation(v profile.AffiliationView) gen.StudentAffiliation {
	return gen.StudentAffiliation{
		Id: v.ID, CampusOrganizationId: v.CampusOrgID, CampusName: nstr(v.CampusName), StudentNumber: v.StudentNumber,
		AcademicEmail: nstr(v.AcademicEmail), HasEvidence: hasEvidence(v.Affiliation), Status: gen.AffiliationStatus(v.Status),
		RejectionReason: nstr(v.RejectionReason), VerifiedAt: ntime(v.VerifiedAt), CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

func toCampusStudent(v profile.CampusStudentView) gen.CampusStudent {
	return gen.CampusStudent{
		Id: v.ID, UserId: v.UserID, FullName: v.FullName, AvatarUrl: nstr(v.AvatarURL), StudentNumber: v.StudentNumber,
		AcademicEmail: nstr(v.AcademicEmail), HasEvidence: hasEvidence(v.Affiliation), Status: gen.AffiliationStatus(v.Status),
		RejectionReason: nstr(v.RejectionReason), VerifiedAt: ntime(v.VerifiedAt), CreatedAt: v.CreatedAt,
	}
}

// toVerifiedCampuses is the badge list; never null.
func toVerifiedCampuses(list []profile.VerifiedCampus) []gen.VerifiedCampus {
	out := make([]gen.VerifiedCampus, len(list))
	for i, c := range list {
		out[i] = gen.VerifiedCampus{
			OrganizationId: c.CampusID, Name: nstr(c.Name), CampusVerified: c.CampusVerified, VerifiedAt: c.VerifiedAt,
		}
	}
	return out
}

// CreateAffiliationEvidenceUpload implements POST /users/student-affiliations/evidence/uploads.
func (s *Server) CreateAffiliationEvidenceUpload(ctx context.Context, req gen.CreateAffiliationEvidenceUploadRequestObject) (gen.CreateAffiliationEvidenceUploadResponseObject, error) {
	t, err := s.presign(ctx, profile.UploadEvidence, *req.Body)
	if err != nil {
		return nil, err
	}
	return gen.CreateAffiliationEvidenceUpload201JSONResponse(t), nil
}

// ListMyAffiliations implements GET /users/student-affiliations.
func (s *Server) ListMyAffiliations(ctx context.Context, _ gen.ListMyAffiliationsRequestObject) (gen.ListMyAffiliationsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := s.svc.ListAffiliations(ctx, a)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	return gen.ListMyAffiliations200JSONResponse{Success: true, Data: mapSlice(list, toAffiliation)}, nil
}

// CreateAffiliation implements POST /users/student-affiliations.
func (s *Server) CreateAffiliation(ctx context.Context, req gen.CreateAffiliationRequestObject) (gen.CreateAffiliationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	b := req.Body
	in := domain.AffiliationInput{CampusOrgID: b.CampusOrganizationId, StudentNumber: b.StudentNumber}
	if b.AcademicEmail.IsSpecified() && !b.AcademicEmail.IsNull() {
		e := string(b.AcademicEmail.MustGet())
		in.AcademicEmail = &e
	}
	v, err := s.svc.CreateAffiliation(ctx, a, in, b.EvidenceObjectKey)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	return gen.CreateAffiliation201JSONResponse{Success: true, Data: toAffiliation(v)}, nil
}

// GetCampusDashboard implements GET /campus/dashboard.
func (s *Server) GetCampusDashboard(ctx context.Context, _ gen.GetCampusDashboardRequestObject) (gen.GetCampusDashboardResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	d, err := s.svc.CampusDashboard(ctx, a)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	out := gen.GetCampusDashboard200JSONResponse{Success: true}
	out.Data.CampusOrganizationId, out.Data.CampusName = d.Campus.ID, d.Campus.Name
	out.Data.Affiliations.Pending = d.Counts[domain.AffiliationPending]
	out.Data.Affiliations.Verified = d.Counts[domain.AffiliationVerified]
	out.Data.Affiliations.Rejected = d.Counts[domain.AffiliationRejected]
	return out, nil
}

// ListCampusStudents implements GET /campus/students.
func (s *Server) ListCampusStudents(ctx context.Context, req gen.ListCampusStudentsRequestObject) (gen.ListCampusStudentsResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	p := req.Params
	var status *domain.AffiliationStatus
	if p.Status != nil {
		st := domain.AffiliationStatus(*p.Status)
		status = &st
	}
	q := ""
	if p.Q != nil {
		q = *p.Q
	}
	page, perPage := 1, profile.DefaultCampusPerPage
	if p.Page != nil {
		page = int(*p.Page)
	}
	if p.PerPage != nil {
		perPage = int(*p.PerPage)
	}
	res, err := s.svc.ListCampusStudents(ctx, a, status, q, page, perPage)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	page, perPage = max(page, 1), min(max(perPage, 1), profile.MaxCampusPerPage)
	pages := (res.Total + int64(perPage) - 1) / int64(perPage)
	return gen.ListCampusStudents200JSONResponse{
		Success: true, Data: mapSlice(res.Items, toCampusStudent),
		Meta: gen.PageMeta{Page: domain.Int32(page), PerPage: domain.Int32(perPage), Total: res.Total, TotalPages: domain.Int32(int(pages))},
	}, nil
}

// GetAffiliationEvidence implements GET /campus/student-affiliations/{affiliation_id}/evidence.
func (s *Server) GetAffiliationEvidence(ctx context.Context, req gen.GetAffiliationEvidenceRequestObject) (gen.GetAffiliationEvidenceResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	u, err := s.svc.AffiliationEvidence(ctx, a, req.AffiliationId)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	return gen.GetAffiliationEvidence200JSONResponse{Success: true, Data: gen.Download{Url: u.URL, ExpiresAt: u.Expires}}, nil
}

// VerifyAffiliation implements POST /campus/student-affiliations/{affiliation_id}/verify.
func (s *Server) VerifyAffiliation(ctx context.Context, req gen.VerifyAffiliationRequestObject) (gen.VerifyAffiliationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.VerifyAffiliation(ctx, a, req.AffiliationId)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	return gen.VerifyAffiliation200JSONResponse{Success: true, Data: toCampusStudent(v)}, nil
}

// RejectAffiliation implements POST /campus/student-affiliations/{affiliation_id}/reject.
func (s *Server) RejectAffiliation(ctx context.Context, req gen.RejectAffiliationRequestObject) (gen.RejectAffiliationResponseObject, error) {
	a, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	v, err := s.svc.RejectAffiliation(ctx, a, req.AffiliationId, req.Body.Reason)
	if err != nil {
		return nil, mapAffiliationErr(err)
	}
	return gen.RejectAffiliation200JSONResponse{Success: true, Data: toCampusStudent(v)}, nil
}
