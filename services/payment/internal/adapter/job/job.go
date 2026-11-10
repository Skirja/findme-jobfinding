// Package job reads organizations from the Job service over gRPC
// (OrganizationService GetMemberOrganization and GetOrganizationBillingInfo,
// TDD §4.2).
package job

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	jobv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/job/v1"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Organizations implements billing.Organizations.
type Organizations struct {
	Client jobv1.OrganizationServiceClient
}

var _ billing.Organizations = Organizations{}

// Member implements billing.Organizations.
func (o Organizations) Member(ctx context.Context, userID uuid.UUID) (domain.Membership, error) {
	req := &jobv1.GetMemberOrganizationRequest{}
	req.SetUserId(userID.String())
	res, err := o.Client.GetMemberOrganization(ctx, req)
	if status.Code(err) == codes.NotFound {
		return domain.Membership{}, domain.ErrOrganizationNotFound
	}
	if err != nil {
		return domain.Membership{}, err
	}
	id, err := uuid.Parse(res.GetOrganizationId())
	if err != nil {
		return domain.Membership{}, err
	}
	return domain.Membership{OrganizationID: id, Type: domain.OrgType(res.GetType()), CanManage: res.GetCanManage()}, nil
}

// BillingInfo implements billing.Organizations.
func (o Organizations) BillingInfo(ctx context.Context, orgID uuid.UUID) (domain.BillingInfo, error) {
	req := &jobv1.GetOrganizationBillingInfoRequest{}
	req.SetOrganizationId(orgID.String())
	res, err := o.Client.GetOrganizationBillingInfo(ctx, req)
	if status.Code(err) == codes.NotFound {
		return domain.BillingInfo{}, domain.ErrNotFound
	}
	if err != nil {
		return domain.BillingInfo{}, err
	}
	contact, err := uuid.Parse(res.GetBillingContactUserId())
	if err != nil {
		return domain.BillingInfo{}, err
	}
	return domain.BillingInfo{
		OrganizationID: orgID, Name: res.GetOrganizationName(), Type: domain.OrgType(res.GetType()),
		BillingContactUserID: contact,
	}, nil
}
