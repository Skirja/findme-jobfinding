// Package payment holds and commits job-publish entitlements and reads
// plan features through the Payment gRPC API (EntitlementService, TDD
// §4.2, §6.2).
package payment

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// callTimeout bounds one Payment call (the TDD §4.2 default); a publish
// holds the job row lock across the reservation.
const callTimeout = 2 * time.Second

// Entitlements implements jobs.EntitlementService.
type Entitlements struct {
	Client paymentv1.EntitlementServiceClient
}

var _ jobs.EntitlementService = Entitlements{}

// mapErr turns a gRPC status into the job domain errors: no post left,
// a refused state change, or Payment being unreachable.
func mapErr(err error) error {
	switch status.Code(err) {
	case codes.OK:
		return nil
	case codes.ResourceExhausted:
		return domain.ErrEntitlementRequired
	case codes.FailedPrecondition, codes.AlreadyExists:
		return fmt.Errorf("%w: %w", domain.ErrConflict, err)
	case codes.Unavailable, codes.DeadlineExceeded, codes.Canceled, codes.Aborted, codes.Internal, codes.Unknown:
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}
	return err
}

// Reserve implements jobs.EntitlementService.
func (e Entitlements) Reserve(ctx context.Context, orgID, jobID uuid.UUID, key string) (int32, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req := &paymentv1.ReserveJobPublishEntitlementRequest{}
	req.SetOrganizationId(orgID.String())
	req.SetJobId(jobID.String())
	req.SetRequestKey(key)
	res, err := e.Client.ReserveJobPublishEntitlement(ctx, req)
	if err != nil {
		return 0, mapErr(err)
	}
	return res.GetReservation().GetGeneration(), nil
}

// Commit implements jobs.EntitlementService.
func (e Entitlements) Commit(ctx context.Context, orgID, jobID uuid.UUID, generation int32, key string) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req := &paymentv1.CommitJobPublishEntitlementRequest{}
	req.SetOrganizationId(orgID.String())
	req.SetJobId(jobID.String())
	req.SetGeneration(generation)
	req.SetRequestKey(key)
	_, err := e.Client.CommitJobPublishEntitlement(ctx, req)
	return mapErr(err)
}

// Release implements jobs.EntitlementService.
func (e Entitlements) Release(ctx context.Context, orgID, jobID uuid.UUID, generation int32, key string) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req := &paymentv1.ReleaseJobPublishEntitlementRequest{}
	req.SetOrganizationId(orgID.String())
	req.SetJobId(jobID.String())
	req.SetGeneration(generation)
	req.SetRequestKey(key)
	_, err := e.Client.ReleaseJobPublishEntitlement(ctx, req)
	return mapErr(err)
}

// Get implements jobs.EntitlementService.
func (e Entitlements) Get(ctx context.Context, orgID uuid.UUID) (jobs.Entitlements, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req := &paymentv1.GetOrganizationEntitlementsRequest{}
	req.SetOrganizationId(orgID.String())
	res, err := e.Client.GetOrganizationEntitlements(ctx, req)
	if err != nil {
		return jobs.Entitlements{}, mapErr(err)
	}
	out := jobs.Entitlements{
		Trial: res.GetTrial(), Unlimited: res.GetUnlimitedPosts(),
		SubscriptionPosts: res.GetSubscriptionPostsRemaining(), Credits: res.GetPostCreditsRemaining(),
		Featured: res.GetFeatured(), Sponsored: res.GetSponsored(), Analytics: res.GetAnalytics(),
	}
	if n := res.GetPlanName(); n != "" {
		out.PlanName = &n
	}
	if res.HasValidUntil() {
		t := res.GetValidUntil().AsTime()
		out.ValidUntil = &t
	}
	return out, nil
}
