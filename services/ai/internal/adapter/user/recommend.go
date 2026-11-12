package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/recommend"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// skillBatch is the GetSkills id limit.
const skillBatch = 100

// RecommendProfiles implements recommend.Profiles and recommend.Skills
// over the same client (ADR-0025 §2, §9).
type RecommendProfiles struct{ Client Client }

var (
	_ recommend.Profiles = RecommendProfiles{}
	_ recommend.Skills   = RecommendProfiles{}
)

func date(s string) time.Time {
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

// Profile implements recommend.Profiles. A profile that does not exist yet
// (NotFound) is returned with Exists false.
func (r RecommendProfiles) Profile(ctx context.Context, userID uuid.UUID) (recommend.Profile, error) {
	// The verified campuses do not depend on the profile: read them at the
	// same time.
	type campusResult struct {
		ids []uuid.UUID
		err error
	}
	cc := make(chan campusResult, 1)
	go func() {
		ids, err := r.VerifiedCampuses(ctx, userID)
		cc <- campusResult{ids, err}
	}()
	req := &userv1.GetUserProfileRequest{}
	req.SetUserId(userID.String())
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := r.Client.Profile.GetUserProfile(cctx, req)
	cancel()
	camp := <-cc
	switch status.Code(err) {
	case codes.OK:
	case codes.NotFound:
		return recommend.Profile{}, nil
	default:
		return recommend.Profile{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	p := recommend.Profile{
		Exists: true, Headline: res.GetHeadline(), City: res.GetLocationCity(), Province: res.GetLocationProvince(),
	}
	for _, s := range res.GetSkills() {
		if id, err := uuid.Parse(s.GetSkillId()); err == nil {
			p.Skills = append(p.Skills, recommend.Skill{ID: id, Name: s.GetName()})
		}
	}
	for _, e := range res.GetEducations() {
		p.Educations = append(p.Educations, recommend.Education{Degree: e.GetDegree(), FieldOfStudy: e.GetFieldOfStudy()})
	}
	for _, e := range res.GetExperiences() {
		p.Experiences = append(p.Experiences, recommend.Experience{
			Position: e.GetPosition(), Start: date(e.GetStartDate()), End: date(e.GetEndDate()), Current: e.GetIsCurrent(),
		})
	}
	if camp.err != nil {
		return recommend.Profile{}, camp.err
	}
	p.Campuses = camp.ids
	if pr := res.GetPreferences(); pr != nil {
		p.Preferences = recommend.Preferences{
			EmploymentTypes: pr.GetEmploymentType(), ExperienceLevels: pr.GetExperienceLevel(),
			SalaryMin: pr.GetSalaryMin(), SalaryMax: pr.GetSalaryMax(), Industries: pr.GetIndustries(),
		}
		if pr.HasRemote() {
			remote := pr.GetRemote()
			p.Preferences.Remote = &remote
		}
	}
	return p, nil
}

// Names implements recommend.Skills with GetSkills, in batches of at most
// 100 ids.
func (r RecommendProfiles) Names(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]string, error) {
	out := make(map[uuid.UUID]string, len(ids))
	for start := 0; start < len(ids); start += skillBatch {
		batch := ids[start:min(start+skillBatch, len(ids))]
		raw := make([]string, len(batch))
		for i, id := range batch {
			raw[i] = id.String()
		}
		req := &userv1.GetSkillsRequest{}
		req.SetSkillIds(raw)
		cctx, cancel := context.WithTimeout(ctx, deadline)
		res, err := r.Client.Profile.GetSkills(cctx, req)
		cancel()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
		}
		for _, s := range res.GetSkills() {
			if id, err := uuid.Parse(s.GetSkillId()); err == nil {
				out[id] = s.GetName()
			}
		}
	}
	return out, nil
}

// VerifiedCampuses returns the campus organizations that verified the
// seeker (CheckCampusAudienceAccess without an audience, ADR-0025 §12); it
// also implements career.Campuses.
func (r RecommendProfiles) VerifiedCampuses(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	req := &userv1.CheckCampusAudienceAccessRequest{}
	req.SetUserId(userID.String())
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := r.Client.Profile.CheckCampusAudienceAccess(cctx, req)
	cancel()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	var out []uuid.UUID
	for _, s := range res.GetVerifiedOrganizationIds() {
		if id, err := uuid.Parse(s); err == nil {
			out = append(out, id)
		}
	}
	return out, nil
}
