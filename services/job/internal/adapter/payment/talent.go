package payment

import (
	"context"

	"github.com/google/uuid"

	paymentv1 "github.com/Skirja/findme-jobfinding/packages/contracts-go/findme/payment/v1"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/talent"
)

// TalentPlans implements talent.Plans over Payment
// GetOrganizationEntitlements (FR-363, ADR-0028).
type TalentPlans struct {
	Client paymentv1.EntitlementServiceClient
}

var _ talent.Plans = TalentPlans{}

// TalentPool implements talent.Plans.
func (t TalentPlans) TalentPool(ctx context.Context, orgID uuid.UUID) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	req := &paymentv1.GetOrganizationEntitlementsRequest{}
	req.SetOrganizationId(orgID.String())
	res, err := t.Client.GetOrganizationEntitlements(ctx, req)
	if err != nil {
		return false, mapErr(err)
	}
	return res.GetTalentPool(), nil
}
