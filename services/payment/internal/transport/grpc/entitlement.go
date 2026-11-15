// Package grpctransport is the gRPC transport of Payment. EntitlementService
// serves the job-publish entitlements and plan features Job asks for
// (API.md §13.2, TDD §4.2, §6.2); PaymentAdminService serves the billing
// administration of the Admin service (S18, ADR-0030 §7).
package grpctransport

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/grpcx"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Allowlist maps each implemented RPC to its allowed callers (TDD §4.2).
var Allowlist = grpcx.Allowlist{
	paymentv1.EntitlementService_ReserveJobPublishEntitlement_FullMethodName: {"job"},
	paymentv1.EntitlementService_CommitJobPublishEntitlement_FullMethodName:  {"job"},
	paymentv1.EntitlementService_ReleaseJobPublishEntitlement_FullMethodName: {"job"},
	paymentv1.EntitlementService_GetOrganizationEntitlements_FullMethodName:  {"job"},

	paymentv1.PaymentAdminService_GetAllSubscriptions_FullMethodName: {"admin"},
	paymentv1.PaymentAdminService_GetAllTransactions_FullMethodName:  {"admin"},
	paymentv1.PaymentAdminService_GetAllPlans_FullMethodName:         {"admin"},
	paymentv1.PaymentAdminService_CreatePlan_FullMethodName:          {"admin"},
	paymentv1.PaymentAdminService_UpdatePlan_FullMethodName:          {"admin"},
	paymentv1.PaymentAdminService_DeletePlan_FullMethodName:          {"admin"},
	paymentv1.PaymentAdminService_GetDailyStats_FullMethodName:       {"admin"},
}

// EntitlementServer implements paymentv1.EntitlementServiceServer.
type EntitlementServer struct {
	paymentv1.UnimplementedEntitlementServiceServer
	svc *billing.Service
}

// NewEntitlementServer builds the EntitlementService server.
func NewEntitlementServer(svc *billing.Service) *EntitlementServer {
	return &EntitlementServer{svc: svc}
}

// toStatus maps the use-case errors to gRPC statuses.
func toStatus(err error) error {
	switch {
	case errors.Is(err, domain.ErrInvalidArgument):
		return grpcx.ToStatus(grpcx.ErrInvalidArgument)
	case errors.Is(err, domain.ErrNotFound):
		return grpcx.ToStatus(grpcx.ErrNotFound)
	case errors.Is(err, domain.ErrNoEntitlement):
		return status.Error(codes.ResourceExhausted, "no job-post entitlement left")
	case errors.Is(err, domain.ErrStaleGeneration):
		return status.Error(codes.FailedPrecondition, "reservation generation or state does not allow this action")
	case errors.Is(err, domain.ErrRequestKeyReused):
		return status.Error(codes.AlreadyExists, "request key reused with another request")
	}
	return grpcx.ToStatus(err)
}

func parseID(s string) (uuid.UUID, error) {
	id, err := uuid.Parse(s)
	if err != nil {
		return uuid.Nil, domain.ErrInvalidArgument
	}
	return id, nil
}

func request(org, job string, generation int32, key string) (billing.EntitlementRequest, error) {
	o, err := parseID(org)
	if err != nil {
		return billing.EntitlementRequest{}, err
	}
	j, err := parseID(job)
	if err != nil {
		return billing.EntitlementRequest{}, err
	}
	return billing.EntitlementRequest{OrganizationID: o, JobID: j, Generation: generation, Key: key}, nil
}

var sources = map[domain.Source]paymentv1.EntitlementSource{
	domain.SourceSubscription: paymentv1.EntitlementSource_ENTITLEMENT_SOURCE_SUBSCRIPTION,
	domain.SourcePostCredit:   paymentv1.EntitlementSource_ENTITLEMENT_SOURCE_POST_CREDIT,
}

var statuses = map[domain.ReservationStatus]paymentv1.ReservationStatus{
	domain.ResReserved:  paymentv1.ReservationStatus_RESERVATION_STATUS_RESERVED,
	domain.ResCommitted: paymentv1.ReservationStatus_RESERVATION_STATUS_COMMITTED,
	domain.ResReleased:  paymentv1.ReservationStatus_RESERVATION_STATUS_RELEASED,
	domain.ResExpired:   paymentv1.ReservationStatus_RESERVATION_STATUS_EXPIRED,
}

func toReservation(r domain.Reservation) *paymentv1.Reservation {
	m := &paymentv1.Reservation{}
	m.SetReservationId(r.ID.String())
	m.SetOrganizationId(r.OrganizationID.String())
	m.SetJobId(r.JobID.String())
	m.SetGeneration(r.Generation)
	m.SetSource(sources[r.Source()])
	m.SetStatus(statuses[r.Status])
	m.SetExpiresAt(timestamppb.New(r.ExpiresAt))
	return m
}

// ReserveJobPublishEntitlement implements FR-522.
func (s *EntitlementServer) ReserveJobPublishEntitlement(ctx context.Context, req *paymentv1.ReserveJobPublishEntitlementRequest) (*paymentv1.ReserveJobPublishEntitlementResponse, error) {
	in, err := request(req.GetOrganizationId(), req.GetJobId(), 0, req.GetRequestKey())
	if err != nil {
		return nil, toStatus(err)
	}
	r, err := s.svc.Reserve(ctx, in)
	if err != nil {
		return nil, toStatus(err)
	}
	res := &paymentv1.ReserveJobPublishEntitlementResponse{}
	res.SetReservation(toReservation(r))
	return res, nil
}

// CommitJobPublishEntitlement implements FR-522.
func (s *EntitlementServer) CommitJobPublishEntitlement(ctx context.Context, req *paymentv1.CommitJobPublishEntitlementRequest) (*paymentv1.CommitJobPublishEntitlementResponse, error) {
	in, err := request(req.GetOrganizationId(), req.GetJobId(), req.GetGeneration(), req.GetRequestKey())
	if err != nil {
		return nil, toStatus(err)
	}
	r, err := s.svc.Commit(ctx, in)
	if err != nil {
		return nil, toStatus(err)
	}
	res := &paymentv1.CommitJobPublishEntitlementResponse{}
	res.SetReservation(toReservation(r))
	return res, nil
}

// ReleaseJobPublishEntitlement implements FR-522.
func (s *EntitlementServer) ReleaseJobPublishEntitlement(ctx context.Context, req *paymentv1.ReleaseJobPublishEntitlementRequest) (*paymentv1.ReleaseJobPublishEntitlementResponse, error) {
	in, err := request(req.GetOrganizationId(), req.GetJobId(), req.GetGeneration(), req.GetRequestKey())
	if err != nil {
		return nil, toStatus(err)
	}
	r, err := s.svc.Release(ctx, in)
	if err != nil {
		return nil, toStatus(err)
	}
	res := &paymentv1.ReleaseJobPublishEntitlementResponse{}
	res.SetReservation(toReservation(r))
	return res, nil
}

// GetOrganizationEntitlements implements FR-514 (with FR-307, FR-308,
// FR-363 gates evaluated by Job).
func (s *EntitlementServer) GetOrganizationEntitlements(ctx context.Context, req *paymentv1.GetOrganizationEntitlementsRequest) (*paymentv1.GetOrganizationEntitlementsResponse, error) {
	org, err := parseID(req.GetOrganizationId())
	if err != nil {
		return nil, toStatus(err)
	}
	e, err := s.svc.Entitlements(ctx, org)
	if err != nil {
		return nil, toStatus(err)
	}
	res := &paymentv1.GetOrganizationEntitlementsResponse{}
	res.SetOrganizationId(org.String())
	res.SetPostCreditsRemaining(e.PostCreditsRemaining)
	if p := e.Plan; p != nil {
		res.SetPlanId(p.ID.String())
		res.SetPlanSlug(p.Slug)
		res.SetPlanName(p.Name)
		res.SetTrial(e.Trial)
		res.SetFeatured(p.FeaturedAllowed)
		res.SetSponsored(p.SponsoredAllowed)
		res.SetTalentPool(p.HasTalentPool)
		res.SetAnalytics(p.HasAnalytics)
		res.SetUnlimitedPosts(p.Unlimited())
		res.SetSubscriptionPostsRemaining(e.SubscriptionPostsRemaining)
		if e.ValidUntil != nil {
			res.SetValidUntil(timestamppb.New(*e.ValidUntil))
		}
	}
	return res, nil
}
