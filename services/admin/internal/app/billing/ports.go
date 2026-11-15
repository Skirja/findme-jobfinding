// Package billing holds the billing administration use cases of S18:
// subscriptions (FR-717), transactions (FR-718) and plans (FR-719), per
// ADR-0030 §7. The data is Payment's; Admin reads and changes it through
// Payment PaymentAdminService and keeps nothing of it.
package billing

import (
	"context"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/admin/internal/domain"
)

// Payment is Payment PaymentAdminService. Errors are domain errors:
// ErrNotFound, ErrSlugTaken, ErrPlanInUse, ErrInvalidState,
// ErrInvalidArgument, ErrForbidden or ErrUnavailable.
type Payment interface {
	ListSubscriptions(ctx context.Context, adminID uuid.UUID, f domain.SubscriptionFilter, offset int64, limit int32) ([]domain.Subscription, int64, error)
	ListTransactions(ctx context.Context, adminID uuid.UUID, f domain.TransactionFilter, offset int64, limit int32) ([]domain.Transaction, int64, error)
	ListPlans(ctx context.Context, adminID uuid.UUID) ([]domain.Plan, error)
	// CreatePlan gets every field set (defaults resolved by the use case).
	CreatePlan(ctx context.Context, adminID uuid.UUID, in domain.PlanInput) (domain.Plan, error)
	// UpdatePlan changes the fields that are set.
	UpdatePlan(ctx context.Context, adminID, planID uuid.UUID, in domain.PlanInput) (domain.Plan, error)
	DeletePlan(ctx context.Context, adminID, planID uuid.UUID) (domain.PlanDeletion, error)
}
