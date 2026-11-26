// Package user is the client of User ProfileService GetUserSummaries
// (API.md §13.2, TDD §4.2), which labels a report's user target (U6,
// H-11).
package user

import (
	"context"
	"time"

	"github.com/google/uuid"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/rpcerr"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// deadline is the gRPC deadline of one call (TDD §4.2).
const deadline = 2 * time.Second

// Client implements moderation.UserTargets.
type Client struct {
	Profiles userv1.ProfileServiceClient
}

var _ moderation.UserTargets = Client{}

// UserSummaries implements moderation.UserTargets.
func (c Client) UserSummaries(ctx context.Context, ids []uuid.UUID) ([]domain.UserSummary, error) {
	raw := make([]string, len(ids))
	for i, id := range ids {
		raw[i] = id.String()
	}
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Profiles.GetUserSummaries(cctx, userv1.GetUserSummariesRequest_builder{UserIds: raw}.Build())
	if err != nil {
		return nil, rpcerr.Map(err)
	}
	out := make([]domain.UserSummary, 0, len(res.GetUsers()))
	for _, u := range res.GetUsers() {
		id, err := uuid.Parse(u.GetUserId())
		if err != nil {
			return nil, rpcerr.BadResponse("user id")
		}
		out = append(out, domain.UserSummary{ID: id, FullName: u.GetFullName()})
	}
	return out, nil
}
