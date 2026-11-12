package user

import (
	"context"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// TalentProfiles implements talent.Profiles over User GetUserProfile (TDD
// §4.2, ADR-0028): one call per candidate, at most profileWorkers at a
// time. A NotFound user is left out.
type TalentProfiles struct {
	Client userv1.ProfileServiceClient
}

var _ talent.Profiles = TalentProfiles{}

// Candidates implements talent.Profiles.
func (t TalentProfiles) Candidates(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]talent.CandidateProfile, error) {
	var (
		mu       sync.Mutex
		out      = make(map[uuid.UUID]talent.CandidateProfile, len(ids))
		firstErr error
		wg       sync.WaitGroup
		slots    = make(chan struct{}, profileWorkers)
	)
	for _, id := range ids {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			req := &userv1.GetUserProfileRequest{}
			req.SetUserId(id.String())
			cctx, cancel := context.WithTimeout(ctx, deadline)
			res, err := t.Client.GetUserProfile(cctx, req)
			cancel()
			mu.Lock()
			defer mu.Unlock()
			switch status.Code(err) {
			case codes.OK:
				out[id] = candidateProfile(res)
			case codes.NotFound:
			default:
				if firstErr == nil {
					firstErr = fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
				}
			}
		})
	}
	wg.Wait()
	if firstErr != nil {
		return nil, firstErr
	}
	return out, nil
}

func candidateProfile(res *userv1.GetUserProfileResponse) talent.CandidateProfile {
	p := talent.CandidateProfile{
		FullName: res.GetFullName(), Headline: optString(res.GetHeadline()), City: optString(res.GetLocationCity()),
		AvatarKey: optString(res.GetAvatarObjectKey()), Completeness: res.GetProfileCompleteness(),
		Skills: make([]talent.Skill, 0, len(res.GetSkills())),
	}
	for _, s := range res.GetSkills() {
		id, err := uuid.Parse(s.GetSkillId())
		if err != nil {
			continue
		}
		p.Skills = append(p.Skills, talent.Skill{ID: id, Name: s.GetName(), Level: s.GetLevel(), Verified: s.GetVerified()})
	}
	return p
}
