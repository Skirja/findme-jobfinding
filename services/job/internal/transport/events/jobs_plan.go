// Package eventstransport holds the NATS consumers of the Job service.
package eventstransport

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
)

// SubjectSubscriptionExpired ends a plan's premium features (API.md §14,
// FR-514).
const SubjectSubscriptionExpired = "findme.subscription.expired.v1"

// PlanConsumer reads subscription expiries from Payment's stream.
var PlanConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_PAYMENT",
	Durable:  "job-plan-changes",
	Subjects: []string{SubjectSubscriptionExpired},
}

// PlanChanges applies a plan change to an organization's listings.
type PlanChanges interface {
	ApplyPlanChange(ctx context.Context, orgID uuid.UUID) error
}

// PlanHandler unfeatures the listings a plan no longer allows. The change
// re-reads the organization's current entitlements, so a plan that replaced
// the expired one keeps its features, and running it twice changes
// nothing. Malformed data is permanent (DLQ); a Payment outage is retried.
func PlanHandler(svc PlanChanges) natsx.Handler {
	return func(ctx context.Context, _ pgx.Tx, ev natsx.Event) error {
		var d struct {
			OrganizationID uuid.UUID `json:"organization_id"`
		}
		if err := json.Unmarshal(ev.Data, &d); err != nil || d.OrganizationID == uuid.Nil {
			return fmt.Errorf("%w: malformed %s", natsx.ErrPermanent, SubjectSubscriptionExpired)
		}
		return svc.ApplyPlanChange(ctx, d.OrganizationID)
	}
}
