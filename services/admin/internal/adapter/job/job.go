// Package job is the client of the Job admin RPCs (API.md §13.2):
// OrganizationService ListOrganizationsForAdmin and ReviewOrganization
// (FR-708–FR-710) and JobModerationService GetAllJobs, ModerateJob and
// GetDailyStats (FR-701, FR-711–FR-713), and CompanyReviewModerationService
// ListCompanyReviewsForModeration and ModerateCompanyReview (FR-1104,
// ADR-0032), and the batch reads JobService GetJobSummaries and
// OrganizationService GetOrganizationSummaries that label report targets
// (U6, H-11). Admin passes the acting admin as actor {user_id, role: admin}
// where the RPC takes one.
package job

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/common/v1"
	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/adapter/rpcerr"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/app/moderation"
	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// deadline is the gRPC deadline of one call (TDD §4.2).
const deadline = 2 * time.Second

// pendingStatus is the verification queue filter (ADR-0029 §4).
const pendingStatus = "pending"

// Client implements moderation.Organizations, moderation.Jobs,
// moderation.CompanyReviews and moderation.JobTargets.
type Client struct {
	Orgs    jobv1.OrganizationServiceClient
	Jobs    jobv1.JobModerationServiceClient
	Reviews jobv1.CompanyReviewModerationServiceClient
	// Summaries is JobService, for GetJobSummaries (U6).
	Summaries jobv1.JobServiceClient
}

// MaxRecvMsgSize is the largest Job answer Admin accepts. A GetAllJobs page carries the
// moderation preview of every row (U6, H-12): at per_page 100 and the Job limits in runes
// (title 255, description 20000, requirements 10000) written in 4-byte UTF-8 that is about
// 12 MB, over gRPC's default 4 MB (API.md §13.2).
const MaxRecvMsgSize = 16 << 20

// Dial connects to the Job gRPC server at addr with the Admin service token, accepting
// answers up to MaxRecvMsgSize.
func Dial(addr, token string) (*grpc.ClientConn, error) {
	return grpcx.Dial(addr, token, grpc.WithDefaultCallOptions(grpc.MaxCallRecvMsgSize(MaxRecvMsgSize)))
}

var (
	_ moderation.Organizations = Client{}
	_ moderation.Jobs          = Client{}
	_ moderation.JobTargets    = Client{}
)

func actor(adminID uuid.UUID) *commonv1.ActorContext {
	return commonv1.ActorContext_builder{UserId: proto.String(adminID.String()), Role: proto.String(domain.RoleAdmin)}.Build()
}

func page(offset int64, limit int32) *commonv1.PageRequest {
	return commonv1.PageRequest_builder{PageSize: proto.Int32(limit), PageToken: proto.String(strconv.FormatInt(offset, 10))}.Build()
}

// ListPending implements moderation.Organizations.
func (c Client) ListPending(ctx context.Context, adminID uuid.UUID, orgType string, offset int64, limit int32) ([]domain.Organization, int64, error) {
	req := jobv1.ListOrganizationsForAdminRequest_builder{
		Actor: actor(adminID), VerificationStatus: proto.String(pendingStatus), Type: opt(orgType), Page: page(offset, limit),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Orgs.ListOrganizationsForAdmin(cctx, req)
	if err != nil {
		return nil, 0, rpcerr.Map(err)
	}
	out := make([]domain.Organization, 0, len(res.GetOrganizations()))
	for _, o := range res.GetOrganizations() {
		d, err := organization(o)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, res.GetTotal(), nil
}

// Review implements moderation.Organizations.
func (c Client) Review(ctx context.Context, adminID, orgID uuid.UUID, d domain.ReviewDecision, note string) (domain.Organization, error) {
	decision := jobv1.ReviewDecision_REVIEW_DECISION_VERIFY
	if d == domain.ReviewReject {
		decision = jobv1.ReviewDecision_REVIEW_DECISION_REJECT
	}
	req := jobv1.ReviewOrganizationRequest_builder{
		Actor: actor(adminID), OrganizationId: proto.String(orgID.String()), Decision: decision.Enum(), Note: opt(note),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Orgs.ReviewOrganization(cctx, req)
	if err != nil {
		return domain.Organization{}, rpcerr.Map(err)
	}
	return organization(res.GetOrganization())
}

// List implements moderation.Jobs.
func (c Client) List(ctx context.Context, adminID uuid.UUID, status string, orgID *uuid.UUID, offset int64, limit int32) ([]domain.Job, int64, error) {
	b := jobv1.GetAllJobsRequest_builder{Actor: actor(adminID), ModerationStatus: opt(status), Page: page(offset, limit)}
	if orgID != nil {
		b.OrganizationId = proto.String(orgID.String())
	}
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Jobs.GetAllJobs(cctx, b.Build())
	if err != nil {
		return nil, 0, rpcerr.Map(err)
	}
	out := make([]domain.Job, 0, len(res.GetJobs()))
	for _, j := range res.GetJobs() {
		d, err := job(j)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, d)
	}
	return out, res.GetTotal(), nil
}

// Moderate implements moderation.Jobs.
func (c Client) Moderate(ctx context.Context, adminID, jobID uuid.UUID, a domain.JobAction, reason string, notify bool) (domain.Job, string, error) {
	var action jobv1.ModerationAction
	switch a {
	case domain.JobApprove:
		action = jobv1.ModerationAction_MODERATION_ACTION_APPROVE
	case domain.JobFlag:
		action = jobv1.ModerationAction_MODERATION_ACTION_FLAG
	case domain.JobRemove:
		action = jobv1.ModerationAction_MODERATION_ACTION_REMOVE
	default:
		return domain.Job{}, "", fmt.Errorf("%w: job action %q", domain.ErrInvalidArgument, a)
	}
	req := jobv1.ModerateJobRequest_builder{
		Actor: actor(adminID), JobId: proto.String(jobID.String()), Action: action.Enum(), Reason: opt(reason),
		NotifyEmployer: proto.Bool(notify),
	}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Jobs.ModerateJob(cctx, req)
	if err != nil {
		return domain.Job{}, "", rpcerr.Map(err)
	}
	j, err := job(res.GetJob())
	if err != nil {
		return domain.Job{}, "", err
	}
	return j, res.GetPreviousModerationStatus(), nil
}

// Stats implements moderation.Jobs.
func (c Client) Stats(ctx context.Context, adminID uuid.UUID, date string) (domain.JobStats, error) {
	req := jobv1.GetDailyStatsRequest_builder{Actor: actor(adminID), Date: proto.String(date)}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Jobs.GetDailyStats(cctx, req)
	if err != nil {
		return domain.JobStats{}, rpcerr.Map(err)
	}
	return domain.JobStats{
		TotalJobs: res.GetTotalJobs(), ActiveJobs: res.GetActiveJobs(), TotalApplications: res.GetTotalApplications(),
		TotalOrganizations: res.GetTotalOrganizations(), PendingVerifications: res.GetPendingVerifications(),
		JobsPosted: res.GetJobsPosted(), ApplicationsSubmitted: res.GetApplicationsSubmitted(),
		OrganizationsCreated: res.GetOrganizationsCreated(),
	}, nil
}

// JobSummaries implements moderation.JobTargets.
func (c Client) JobSummaries(ctx context.Context, ids []uuid.UUID) ([]domain.JobSummary, error) {
	req := jobv1.GetJobSummariesRequest_builder{JobIds: idStrings(ids)}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Summaries.GetJobSummaries(cctx, req)
	if err != nil {
		return nil, rpcerr.Map(err)
	}
	out := make([]domain.JobSummary, 0, len(res.GetJobs()))
	for _, j := range res.GetJobs() {
		id, err := uuid.Parse(j.GetJobId())
		if err != nil {
			return nil, rpcerr.BadResponse("job id")
		}
		out = append(out, domain.JobSummary{
			ID: id, Title: j.GetTitle(), Slug: j.GetSlug(), Listed: j.GetListed(), Visibility: j.GetVisibility(),
		})
	}
	return out, nil
}

// OrganizationSummaries implements moderation.JobTargets.
func (c Client) OrganizationSummaries(ctx context.Context, ids []uuid.UUID) ([]domain.OrganizationSummary, error) {
	req := jobv1.GetOrganizationSummariesRequest_builder{OrganizationIds: idStrings(ids)}.Build()
	cctx, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	res, err := c.Orgs.GetOrganizationSummaries(cctx, req)
	if err != nil {
		return nil, rpcerr.Map(err)
	}
	out := make([]domain.OrganizationSummary, 0, len(res.GetOrganizations()))
	for _, o := range res.GetOrganizations() {
		id, err := uuid.Parse(o.GetOrganizationId())
		if err != nil {
			return nil, rpcerr.BadResponse("organization id")
		}
		out = append(out, domain.OrganizationSummary{ID: id, Name: o.GetName(), Slug: o.GetSlug()})
	}
	return out, nil
}

func idStrings(ids []uuid.UUID) []string {
	out := make([]string, len(ids))
	for i, id := range ids {
		out[i] = id.String()
	}
	return out
}

func organization(o *jobv1.AdminOrganization) (domain.Organization, error) {
	id, err := uuid.Parse(o.GetOrganizationId())
	if err != nil {
		return domain.Organization{}, rpcerr.BadResponse("organization id")
	}
	owner, err := uuid.Parse(o.GetOwnerUserId())
	if err != nil {
		return domain.Organization{}, rpcerr.BadResponse("owner id")
	}
	out := domain.Organization{
		ID: id, Name: o.GetName(), Slug: o.GetSlug(), Type: o.GetType(), OwnerUserID: owner,
		VerificationStatus: o.GetVerificationStatus(), VerificationNote: opt(o.GetVerificationNote()),
		VerifiedAt: ts(o.GetVerifiedAt()), Description: opt(o.GetDescription()), Industry: opt(o.GetIndustry()),
		Website: opt(o.GetWebsite()), LocationCity: opt(o.GetLocationCity()), LocationProvince: opt(o.GetLocationProvince()),
		LogoURL: opt(o.GetLogoUrl()), PhotoURLs: o.GetPhotoUrls(),
	}
	if t := ts(o.GetCreatedAt()); t != nil {
		out.CreatedAt = *t
	}
	if t := ts(o.GetUpdatedAt()); t != nil {
		out.UpdatedAt = *t
	}
	if n := o.GetEmployeeCount(); n > 0 {
		out.EmployeeCount = &n
	}
	if raw := o.GetAcademicMetadataJson(); raw != "" {
		var m domain.AcademicMetadata
		if err := json.Unmarshal([]byte(raw), &m); err != nil {
			return domain.Organization{}, rpcerr.BadResponse("academic metadata")
		}
		out.AcademicMetadata = &m
	}
	return out, nil
}

func job(j *jobv1.AdminJob) (domain.Job, error) {
	id, err := uuid.Parse(j.GetJobId())
	if err != nil {
		return domain.Job{}, rpcerr.BadResponse("job id")
	}
	org, err := uuid.Parse(j.GetOrganizationId())
	if err != nil {
		return domain.Job{}, rpcerr.BadResponse("organization id")
	}
	out := domain.Job{
		ID: id, OrganizationID: org, OrganizationName: j.GetOrganizationName(), OrganizationSlug: j.GetOrganizationSlug(),
		Title: j.GetTitle(), Slug: j.GetSlug(), Description: j.GetDescription(), Requirements: opt(j.GetRequirements()),
		Status: j.GetStatus(), ModerationStatus: j.GetModerationStatus(), ModerationReason: opt(j.GetModerationReason()),
		EmploymentType: j.GetEmploymentType(), LocationCity: opt(j.GetLocationCity()),
		PostedAt: ts(j.GetPostedAt()), ModeratedAt: ts(j.GetModeratedAt()),
	}
	if t := ts(j.GetCreatedAt()); t != nil {
		out.CreatedAt = *t
	}
	return out, nil
}

// opt maps the proto "empty means unset" convention to a nil pointer, in
// both directions.
func opt(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func ts(t *timestamppb.Timestamp) *time.Time {
	if t == nil {
		return nil
	}
	v := t.AsTime().UTC()
	return &v
}
