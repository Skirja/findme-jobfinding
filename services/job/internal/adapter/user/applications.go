package user

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	userv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/user/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/applications"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// deadline is the gRPC deadline of one call (TDD §4.2).
const deadline = 2 * time.Second

// profileWorkers bounds the concurrent GetUserProfile calls of one page.
const profileWorkers = 10

// Applications implements applications.ResumeSource and
// applications.ProfileDirectory over User GetApplicationResume and
// GetUserProfile (TDD §4.2, ADR-0020).
type Applications struct {
	Client userv1.ProfileServiceClient
}

var (
	_ applications.ResumeSource     = Applications{}
	_ applications.ProfileDirectory = Applications{}
)

// ApplicationResume implements applications.ResumeSource.
func (a Applications) ApplicationResume(ctx context.Context, userID uuid.UUID, resumeID *uuid.UUID) (applications.ResumeFile, error) {
	req := &userv1.GetApplicationResumeRequest{}
	req.SetUserId(userID.String())
	if resumeID == nil {
		req.SetUsePrimary(true)
	} else {
		req.SetResumeId(resumeID.String())
	}
	cctx, cancel := context.WithTimeout(ctx, deadline)
	res, err := a.Client.GetApplicationResume(cctx, req)
	cancel()
	switch status.Code(err) {
	case codes.OK:
	case codes.PermissionDenied, codes.NotFound:
		return applications.ResumeFile{}, domain.ErrResumeNotFound
	case codes.FailedPrecondition:
		return applications.ResumeFile{}, domain.ErrResumeRequired
	default:
		return applications.ResumeFile{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	f := res.GetResume()
	id, err := uuid.Parse(f.GetResumeId())
	if err != nil {
		return applications.ResumeFile{}, fmt.Errorf("%w: bad resume id", domain.ErrUnavailable)
	}
	return applications.ResumeFile{
		ID: id, FileName: f.GetFileName(), ContentType: f.GetContentType(), Checksum: f.GetChecksumSha256(), DownloadURL: f.GetDownloadUrl(),
	}, nil
}

func optString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// Profiles implements applications.ProfileDirectory: one GetUserProfile per
// user, at most profileWorkers at a time. A NotFound user is left out.
func (a Applications) Profiles(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]applications.Profile, error) {
	var (
		mu       sync.Mutex
		out      = make(map[uuid.UUID]applications.Profile, len(ids))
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
			res, err := a.Client.GetUserProfile(cctx, req)
			cancel()
			mu.Lock()
			defer mu.Unlock()
			switch status.Code(err) {
			case codes.OK:
				out[id] = applications.Profile{
					FullName: res.GetFullName(), Headline: optString(res.GetHeadline()), City: optString(res.GetLocationCity()),
					AvatarKey: optString(res.GetAvatarObjectKey()), Completeness: res.GetProfileCompleteness(),
				}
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
