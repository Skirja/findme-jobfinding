// Package user is the client of the User service (TDD §4.2): owner-checked
// resumes for the analyzer (GetResumeForAnalysis, FR-611), profile skills
// for the analyzer, the career guide and the assessments (GetUserProfile),
// and skill verification after a passed assessment (MarkUserSkillVerified,
// FR-635).
package user

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/career"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/app/resume"
	"github.com/Skirja/findme-jobfinding/services/ai/internal/domain"
)

// deadline is the gRPC deadline of one call (TDD §4.2).
const deadline = 2 * time.Second

// Client implements resume.Resumes and resume.Profiles.
type Client struct {
	Profile userv1.ProfileServiceClient
}

var (
	_ resume.Resumes  = Client{}
	_ resume.Profiles = Client{}
)

// ResumeForAnalysis implements resume.Resumes. Another user's or a missing
// resume (PermissionDenied, NotFound) is domain.ErrNotFound.
func (c Client) ResumeForAnalysis(ctx context.Context, userID, resumeID uuid.UUID) (resume.File, error) {
	req := &userv1.GetResumeForAnalysisRequest{}
	req.SetUserId(userID.String())
	req.SetResumeId(resumeID.String())
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := c.Profile.GetResumeForAnalysis(cctx, req)
	cancel()
	switch status.Code(err) {
	case codes.OK:
	case codes.PermissionDenied, codes.NotFound:
		return resume.File{}, domain.ErrNotFound
	default:
		return resume.File{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	f := res.GetResume()
	id, err := uuid.Parse(f.GetResumeId())
	if err != nil {
		return resume.File{}, fmt.Errorf("%w: bad resume id", domain.ErrUnavailable)
	}
	return resume.File{
		ID: id, FileName: f.GetFileName(), ContentType: f.GetContentType(),
		Checksum: f.GetChecksumSha256(), DownloadURL: f.GetDownloadUrl(),
	}, nil
}

type skill struct{ name, level string }

func (c Client) skills(ctx context.Context, userID uuid.UUID) ([]skill, error) {
	req := &userv1.GetUserProfileRequest{}
	req.SetUserId(userID.String())
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := c.Profile.GetUserProfile(cctx, req)
	cancel()
	switch status.Code(err) {
	case codes.OK:
	case codes.NotFound:
		// The profile is created asynchronously after registration.
		return nil, nil
	default:
		return nil, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	out := make([]skill, 0, len(res.GetSkills()))
	for _, s := range res.GetSkills() {
		out = append(out, skill{name: s.GetName(), level: s.GetLevel()})
	}
	return out, nil
}

// Skills implements resume.Profiles.
func (c Client) Skills(ctx context.Context, userID uuid.UUID) ([]resume.ProfileSkill, error) {
	s, err := c.skills(ctx, userID)
	out := make([]resume.ProfileSkill, len(s))
	for i, v := range s {
		out[i] = resume.ProfileSkill{Name: v.name, Level: v.level}
	}
	return out, err
}

// CareerProfiles implements career.Profiles over the same client.
type CareerProfiles struct{ Client Client }

var _ career.Profiles = CareerProfiles{}

// Skills implements career.Profiles.
func (c CareerProfiles) Skills(ctx context.Context, userID uuid.UUID) ([]career.ProfileSkill, error) {
	s, err := c.Client.skills(ctx, userID)
	out := make([]career.ProfileSkill, len(s))
	for i, v := range s {
		out[i] = career.ProfileSkill{Name: v.name, Level: v.level}
	}
	return out, err
}
