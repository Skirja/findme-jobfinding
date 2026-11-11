package user

// Campus audience reads through the User gRPC API
// (CheckCampusAudienceAccess, ListCampusStudentIDs; TDD §4.2, S10,
// ADR-0022).

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/campus"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// campusTimeout is the default deadline of an internal call (TDD §4.2).
const campusTimeout = 2 * time.Second

// studentPage is the page size asked of ListCampusStudentIDs; maxStudentPages
// bounds the paging (a million students) so a provider that repeats a token
// cannot loop forever.
const (
	studentPage     = 1000
	maxStudentPages = 1000
)

// CampusAudience implements jobs.CampusAudience, the applications and
// saved CampusAccess ports and campus.Students.
type CampusAudience struct {
	Client userv1.ProfileServiceClient
}

var (
	_ jobs.CampusAudience = CampusAudience{}
	_ campus.Students     = CampusAudience{}
)

func (c CampusAudience) check(ctx context.Context, userID uuid.UUID, audience string) (*userv1.CheckCampusAudienceAccessResponse, error) {
	req := &userv1.CheckCampusAudienceAccessRequest{}
	req.SetUserId(userID.String())
	req.SetAudienceOrganizationId(audience)
	cctx, cancel := context.WithTimeout(ctx, campusTimeout)
	defer cancel()
	res, err := c.Client.CheckCampusAudienceAccess(cctx, req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return res, nil
}

// VerifiedCampuses implements jobs.CampusAudience.
func (c CampusAudience) VerifiedCampuses(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	res, err := c.check(ctx, userID, "")
	if err != nil {
		return nil, err
	}
	return parseIDs(res.GetVerifiedOrganizationIds())
}

// CampusAccess implements jobs.CampusAudience.
func (c CampusAudience) CampusAccess(ctx context.Context, userID, audience uuid.UUID) (bool, error) {
	res, err := c.check(ctx, userID, audience.String())
	if err != nil {
		return false, err
	}
	return res.GetAllowed(), nil
}

// CampusStudentIDs implements campus.Students: every page of the campus's
// verified students.
func (c CampusAudience) CampusStudentIDs(ctx context.Context, id uuid.UUID) ([]uuid.UUID, error) {
	var out []uuid.UUID
	token := ""
	for range maxStudentPages {
		req := &userv1.ListCampusStudentIDsRequest{}
		req.SetCampusOrganizationId(id.String())
		page := &commonv1.PageRequest{}
		page.SetPageSize(studentPage)
		page.SetPageToken(token)
		req.SetPage(page)
		cctx, cancel := context.WithTimeout(ctx, campusTimeout)
		res, err := c.Client.ListCampusStudentIDs(cctx, req)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
		ids, err := parseIDs(res.GetUserIds())
		if err != nil {
			return nil, err
		}
		out = append(out, ids...)
		next := res.GetPage().GetNextPageToken()
		if next == "" {
			return out, nil
		}
		if next == token {
			return nil, fmt.Errorf("%w: page token repeated", domain.ErrUnavailable)
		}
		token = next
	}
	return nil, fmt.Errorf("%w: too many student pages", domain.ErrUnavailable)
}

func parseIDs(strs []string) ([]uuid.UUID, error) {
	out := make([]uuid.UUID, len(strs))
	for i, s := range strs {
		id, err := uuid.Parse(s)
		if err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
		out[i] = id
	}
	return out, nil
}
