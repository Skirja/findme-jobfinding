// Package user resolves master-list skills through the User gRPC API
// (ProfileService GetSkills, TDD §4.2).
package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// batch is the most ids one GetSkills call takes.
const batch = 100

// Skills implements jobs.SkillDirectory and applications.SkillCatalog.
type Skills struct {
	Client userv1.ProfileServiceClient
}

var (
	_ jobs.SkillDirectory       = Skills{}
	_ applications.SkillCatalog = Skills{}
)

// Resolve implements jobs.SkillDirectory.
func (s Skills) Resolve(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	all, err := s.Catalog(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]string, len(all))
	for id, sk := range all {
		out[id] = sk.Name
	}
	return out, nil
}

// Catalog implements applications.SkillCatalog.
func (s Skills) Catalog(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]applications.Skill, error) {
	out := make(map[uuid.UUID]applications.Skill, len(ids))
	for start := 0; start < len(ids); start += batch {
		part := ids[start:min(start+batch, len(ids))]
		strs := make([]string, len(part))
		for i, id := range part {
			strs[i] = id.String()
		}
		req := &userv1.GetSkillsRequest{}
		req.SetSkillIds(strs)
		cctx, cancel := context.WithTimeout(ctx, 2*time.Second)
		res, err := s.Client.GetSkills(cctx, req)
		cancel()
		if err != nil {
			if status.Code(err) == codes.InvalidArgument {
				return nil, err
			}
			return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
		for _, sk := range res.GetSkills() {
			id, err := uuid.Parse(sk.GetSkillId())
			if err != nil {
				return nil, err
			}
			out[id] = applications.Skill{Name: sk.GetName(), Category: sk.GetCategory()}
		}
	}
	return out, nil
}
