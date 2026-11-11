package grpctransport

// Campus audience reads for Job (API.md §13.2, FR-801, FR-802, FR-805,
// ADR-0022).

import (
	"context"

	"github.com/google/uuid"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
)

// CheckCampusAudienceAccess reports whether the audience campus verified
// the user and lists every campus that did. An empty audience asks only for
// the list.
func (s *Server) CheckCampusAudienceAccess(ctx context.Context, req *userv1.CheckCampusAudienceAccessRequest) (*userv1.CheckCampusAudienceAccessResponse, error) {
	user, err := parseID(req.GetUserId())
	if err != nil {
		return nil, err
	}
	audience := uuid.Nil
	if req.GetAudienceOrganizationId() != "" {
		if audience, err = parseID(req.GetAudienceOrganizationId()); err != nil {
			return nil, err
		}
	}
	allowed, ids, err := s.svc.CampusAudience(ctx, user, audience)
	if err != nil {
		return nil, err
	}
	out := &userv1.CheckCampusAudienceAccessResponse{}
	out.SetAllowed(allowed)
	strs := make([]string, len(ids))
	for i, id := range ids {
		strs[i] = id.String()
	}
	out.SetVerifiedOrganizationIds(strs)
	return out, nil
}

// ListCampusStudentIDs pages the verified students of a campus. The page
// token is the last user id of the previous page.
func (s *Server) ListCampusStudentIDs(ctx context.Context, req *userv1.ListCampusStudentIDsRequest) (*userv1.ListCampusStudentIDsResponse, error) {
	campus, err := parseID(req.GetCampusOrganizationId())
	if err != nil {
		return nil, err
	}
	after := uuid.Nil
	if t := req.GetPage().GetPageToken(); t != "" {
		if after, err = parseID(t); err != nil {
			return nil, err
		}
	}
	ids, more, err := s.svc.CampusStudentIDs(ctx, campus, after, int(req.GetPage().GetPageSize()))
	if err != nil {
		return nil, err
	}
	out := &userv1.ListCampusStudentIDsResponse{}
	strs := make([]string, len(ids))
	for i, id := range ids {
		strs[i] = id.String()
	}
	out.SetUserIds(strs)
	page := &commonv1.PageResponse{}
	if more && len(ids) > 0 {
		page.SetNextPageToken(ids[len(ids)-1].String())
	}
	out.SetPage(page)
	return out, nil
}
