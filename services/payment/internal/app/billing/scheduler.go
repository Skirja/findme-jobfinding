package billing

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/outbox"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// ReminderWindow is how long before its end a subscription is reminded
// (FR-515).
const ReminderWindow = 7 * 24 * time.Hour

// staleAttempt is how long an in-flight provider call may last before the
// attempt is presumed interrupted and quarantined.
const staleAttempt = 5 * time.Minute

// schedulerBatch bounds one pass over subscriptions.
const schedulerBatch = 100

// expiringData is the findme.subscription.expiring.v1 payload.
type expiringData struct {
	SubscriptionID       uuid.UUID `json:"subscription_id"`
	OrganizationID       uuid.UUID `json:"organization_id"`
	BillingContactUserID uuid.UUID `json:"billing_contact_user_id"`
	PlanName             string    `json:"plan_name"`
	Trial                bool      `json:"trial"`
	EndDate              string    `json:"end_date"`
}

// RunDaily is the daily scheduler pass (TDD §6.3 step 6), safe to run more
// often: it emits subscription.expiring once per subscription entering the
// 7-day window, expires subscriptions past their end date and emits
// subscription.expired (FR-514), quarantines interrupted provider attempts
// and purges expired idempotency records.
func (s *Service) RunDaily(ctx context.Context) error {
	if err := s.remind(ctx); err != nil {
		return err
	}
	if err := s.expire(ctx); err != nil {
		return err
	}
	if n, err := s.d.Store.MarkStaleAttempts(ctx, s.now().Add(-staleAttempt)); err != nil {
		return err
	} else if n > 0 {
		s.d.Logger.WarnContext(ctx, "interrupted provider attempts quarantined", "count", n)
	}
	_, err := s.d.Store.PurgeIdempotency(ctx, s.now())
	return err
}

func (s *Service) remind(ctx context.Context) error {
	today := s.today()
	var list []domain.Subscription
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		list, err = tx.ExpiringSubscriptions(ctx, today.AddDate(0, 0, 1), today.Add(ReminderWindow), schedulerBatch)
		return err
	})
	if err != nil {
		return err
	}
	for _, c := range list {
		info, gone, err := s.billingInfo(ctx, c)
		if err != nil {
			s.d.Logger.WarnContext(ctx, "expiry reminder deferred", "subscription_id", c.ID.String(), "error", err.Error())
			continue
		}
		err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
			sub, err := tx.LockSubscription(ctx, c.ID)
			if err != nil {
				return err
			}
			// Re-check under the lock: another pass may have sent it, or the
			// subscription changed meanwhile.
			if sub.Status != domain.SubActive || sub.EndDate == nil || !sub.EndDate.Equal(*c.EndDate) {
				return nil
			}
			if sub.ReminderSentAt != nil {
				return nil
			}
			if err := tx.MarkReminderSent(ctx, sub.ID, s.now()); err != nil {
				return err
			}
			if gone {
				return nil
			}
			return tx.AddEvent(ctx, outbox.Event{
				Subject: SubjectSubscriptionExpiring, AggregateType: "subscription", AggregateID: sub.ID,
				Data: expiringData{
					SubscriptionID: sub.ID, OrganizationID: sub.OrganizationID,
					BillingContactUserID: info.BillingContactUserID, PlanName: sub.Plan.Name,
					Trial: sub.Trial, EndDate: sub.EndDate.Format(time.DateOnly),
				},
			})
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// billingInfo reads the billing contact of a subscription's organization.
// gone reports an organization that no longer exists: its subscription is
// still settled, without an event, so it is not picked again on every pass.
func (s *Service) billingInfo(ctx context.Context, sub domain.Subscription) (info domain.BillingInfo, gone bool, err error) {
	info, err = s.d.Organizations.BillingInfo(ctx, sub.OrganizationID)
	if isNotFound(err) {
		return domain.BillingInfo{}, true, nil
	}
	return info, false, err
}

func (s *Service) expire(ctx context.Context) error {
	today := s.today()
	var list []domain.Subscription
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		var err error
		list, err = tx.EndedSubscriptions(ctx, today, schedulerBatch)
		return err
	})
	if err != nil {
		return err
	}
	for _, c := range list {
		info, gone, err := s.billingInfo(ctx, c)
		if err != nil {
			s.d.Logger.WarnContext(ctx, "subscription expiry deferred", "subscription_id", c.ID.String(), "error", err.Error())
			continue
		}
		err = s.tx(ctx, func(ctx context.Context, tx Tx) error {
			sub, err := tx.LockSubscription(ctx, c.ID)
			if err != nil {
				return err
			}
			if sub.Status != domain.SubActive || sub.LiveOn(today) {
				return nil
			}
			now := s.now()
			if err := tx.ExpireSubscription(ctx, sub.ID, now); err != nil {
				return err
			}
			if sub.Trial {
				if err := tx.EndTrial(ctx, sub.ID, now); err != nil {
					return err
				}
			}
			if gone {
				return nil
			}
			return s.emitExpired(ctx, tx, sub, info, EndExpired, now)
		})
		if err != nil {
			return err
		}
	}
	return nil
}
