// Package job reads campus organizations from the Job gRPC API
// (OrganizationService GetOrganizationSummaries and GetMemberOrganization,
// TDD §4.2) for the student affiliation use cases (S10, ADR-0022).
package job

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// batch is the most ids one GetOrganizationSummaries call takes.
const batch = 100

// timeout is the default deadline of an internal call (TDD §4.2).
const timeout = 2 * time.Second

const typeCampus = "campus"

// Campuses implements profile.CampusDirectory.
type Campuses struct {
	Client jobv1.OrganizationServiceClient
}

var _ profile.CampusDirectory = Campuses{}

func unavailable(err error) error { return fmt.Errorf("%w: %w", domain.ErrUnavailable, err) }

// Campuses implements profile.CampusDirectory.
func (c Campuses) Campuses(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]profile.CampusInfo, error) {
	out := make(map[uuid.UUID]profile.CampusInfo, len(ids))
	for start := 0; start < len(ids); start += batch {
		part := ids[start:min(start+batch, len(ids))]
		strs := make([]string, len(part))
		for i, id := range part {
			strs[i] = id.String()
		}
		req := &jobv1.GetOrganizationSummariesRequest{}
		req.SetOrganizationIds(strs)
		cctx, cancel := context.WithTimeout(ctx, timeout)
		res, err := c.Client.GetOrganizationSummaries(cctx, req)
		cancel()
		if err != nil {
			return nil, unavailable(err)
		}
		for _, o := range res.GetOrganizations() {
			if o.GetType() != typeCampus {
				continue
			}
			id, err := uuid.Parse(o.GetOrganizationId())
			if err != nil {
				return nil, unavailable(err)
			}
			out[id] = profile.CampusInfo{Name: o.GetName(), Verified: o.GetVerified()}
		}
	}
	return out, nil
}

// MemberCampus implements profile.CampusDirectory.
func (c Campuses) MemberCampus(ctx context.Context, userID uuid.UUID) (profile.Campus, error) {
	req := &jobv1.GetMemberOrganizationRequest{}
	req.SetUserId(userID.String())
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	res, err := c.Client.GetMemberOrganization(cctx, req)
	if status.Code(err) == codes.NotFound {
		return profile.Campus{}, domain.ErrOrganizationNotFound
	}
	if err != nil {
		return profile.Campus{}, unavailable(err)
	}
	if res.GetType() != typeCampus {
		return profile.Campus{}, domain.ErrOrganizationNotFound
	}
	id, err := uuid.Parse(res.GetOrganizationId())
	if err != nil {
		return profile.Campus{}, unavailable(err)
	}
	return profile.Campus{ID: id, Name: res.GetOrganizationName()}, nil
}
