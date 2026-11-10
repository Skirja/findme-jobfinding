package billing

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// EntitlementRequest identifies one reserve, commit or release call.
type EntitlementRequest struct {
	OrganizationID uuid.UUID
	JobID          uuid.UUID
	// Generation is echoed by commit and release; zero for reserve.
	Generation int32
	Key        string
}

func (r EntitlementRequest) validate(withGeneration bool) error {
	if r.OrganizationID == uuid.Nil || r.JobID == uuid.Nil || r.Key == "" || len(r.Key) > domain.MaxRequestKey {
		return domain.ErrInvalidArgument
	}
	if withGeneration && r.Generation < 1 {
		return domain.ErrInvalidArgument
	}
	return nil
}

func (r EntitlementRequest) hash(action string) string {
	return domain.RequestHash(action, r.OrganizationID.String(), r.JobID.String(), strconv.Itoa(int(r.Generation)))
}

// ledgerReplay answers a request whose key is already in the ledger: the
// stored response for the same request, domain.ErrRequestKeyReused for
// another one. found is false when the key is new.
func ledgerReplay(ctx context.Context, tx Tx, key, hash string) (r domain.Reservation, found bool, err error) {
	h, body, err := tx.LedgerEntry(ctx, key)
	if isNotFound(err) {
		return domain.Reservation{}, false, nil
	}
	if err != nil {
		return domain.Reservation{}, false, err
	}
	if h != hash {
		return domain.Reservation{}, true, domain.ErrRequestKeyReused
	}
	err = json.Unmarshal(body, &r)
	return r, true, err
}

// Reserve holds one post for a job (FR-522, TDD §6.2): the live
// subscription's quota first (a campus partnership is unlimited, FR-517),
// then the oldest active purchased credit. Retries of the same job return
// the held reservation; a released or expired one starts a new generation.
func (s *Service) Reserve(ctx context.Context, req EntitlementRequest) (domain.Reservation, error) {
	req.Generation = 0
	if err := req.validate(false); err != nil {
		return domain.Reservation{}, err
	}
	r, err := s.reserve(ctx, req)
	if !errors.Is(err, domain.ErrNoEntitlement) {
		return r, err
	}
	// Nothing to hold: a campus seen for the first time gets its plan.
	provisioned, perr := s.provisionCampus(ctx, req.OrganizationID)
	if perr != nil {
		// Job could not say whether this is a campus: a retryable failure,
		// not "no entitlement".
		return domain.Reservation{}, perr
	}
	if !provisioned {
		return r, err
	}
	return s.reserve(ctx, req)
}

func (s *Service) reserve(ctx context.Context, req EntitlementRequest) (domain.Reservation, error) {
	hash := req.hash(domain.ActionReserve)
	var out domain.Reservation
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		if r, found, err := ledgerReplay(ctx, tx, req.Key, hash); found || err != nil {
			out = r
			return err
		}
		// Serialize every request of the organization, so concurrent
		// publishes pick their source one after the other.
		if err := tx.LockOrganization(ctx, req.OrganizationID); err != nil {
			return err
		}
		now := s.now()
		cur, err := tx.LockReservation(ctx, req.OrganizationID, req.JobID)
		switch {
		case err == nil && cur.Holds():
			// One lifecycle per job: a retry with another key gets the held
			// reservation.
			out = cur
			return nil
		case err != nil && !isNotFound(err):
			return err
		}
		held, err := s.hold(ctx, tx, req.OrganizationID, now)
		if err != nil {
			return err
		}
		held.OrganizationID, held.JobID = req.OrganizationID, req.JobID
		held.Status, held.ExpiresAt = domain.ResReserved, now.Add(domain.ReservationTTL)
		if cur.ID == uuid.Nil {
			held.Generation = 1
			out, err = tx.InsertReservation(ctx, held, req.Key, now)
		} else {
			held.ID, held.Generation = cur.ID, cur.Generation+1
			out, err = tx.RenewReservation(ctx, held, now)
		}
		if err != nil {
			return err
		}
		return s.record(ctx, tx, out, domain.ActionReserve, req.Key, hash)
	})
	return out, err
}

// hold takes one post from the subscription quota, else from a credit.
func (s *Service) hold(ctx context.Context, tx Tx, orgID uuid.UUID, now time.Time) (domain.Reservation, error) {
	sub, err := tx.LockLiveSubscription(ctx, orgID, domain.Date(now))
	switch {
	case err == nil && sub.HasQuota():
		if err := tx.AddSubscriptionPosts(ctx, sub.ID, 1); err != nil {
			return domain.Reservation{}, err
		}
		return domain.Reservation{SubscriptionID: &sub.ID}, nil
	case err != nil && !isNotFound(err):
		return domain.Reservation{}, err
	}
	credit, err := tx.LockUsableCredit(ctx, orgID)
	if isNotFound(err) {
		return domain.Reservation{}, domain.ErrNoEntitlement
	}
	if err != nil {
		return domain.Reservation{}, err
	}
	if err := tx.AddPurchasePosts(ctx, credit.ID, 1, now); err != nil {
		return domain.Reservation{}, err
	}
	return domain.Reservation{PostPurchaseID: &credit.ID}, nil
}

// restore gives a held post back to its source.
func (s *Service) restore(ctx context.Context, tx Tx, r domain.Reservation, now time.Time) error {
	if r.PostPurchaseID != nil {
		return tx.AddPurchasePosts(ctx, *r.PostPurchaseID, -1, now)
	}
	return tx.AddSubscriptionPosts(ctx, *r.SubscriptionID, -1)
}

// record appends the request to the ledger. A second request of the same
// generation and action (another key) keeps the first entry.
func (s *Service) record(ctx context.Context, tx Tx, r domain.Reservation, action, key, hash string) error {
	body, err := json.Marshal(r)
	if err != nil {
		return err
	}
	_, err = tx.AddLedgerEntry(ctx, r.ID, r.Generation, action, key, hash, body)
	return err
}

// Commit finalizes the reservation of the given generation after Job stored
// the publish. A stale generation, or a released or expired reservation, is
// domain.ErrStaleGeneration; a committed one is returned as is.
func (s *Service) Commit(ctx context.Context, req EntitlementRequest) (domain.Reservation, error) {
	return s.settle(ctx, req, domain.ActionCommit)
}

// Release gives the held post back when the publish failed. A committed
// reservation or a stale generation is domain.ErrStaleGeneration; a
// released or expired one is returned as is.
func (s *Service) Release(ctx context.Context, req EntitlementRequest) (domain.Reservation, error) {
	return s.settle(ctx, req, domain.ActionRelease)
}

func (s *Service) settle(ctx context.Context, req EntitlementRequest, action string) (domain.Reservation, error) {
	if err := req.validate(true); err != nil {
		return domain.Reservation{}, err
	}
	hash := req.hash(action)
	var out domain.Reservation
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		if r, found, err := ledgerReplay(ctx, tx, req.Key, hash); found || err != nil {
			out = r
			return err
		}
		if err := tx.LockOrganization(ctx, req.OrganizationID); err != nil {
			return err
		}
		cur, err := tx.LockReservation(ctx, req.OrganizationID, req.JobID)
		if err != nil {
			return err
		}
		if cur.Generation != req.Generation {
			return domain.ErrStaleGeneration
		}
		now := s.now()
		switch {
		case cur.Status == domain.ResReserved && action == domain.ActionCommit:
			out, err = tx.SetReservationStatus(ctx, cur.ID, domain.ResCommitted, now)
		case cur.Status == domain.ResReserved && action == domain.ActionRelease:
			if err := s.restore(ctx, tx, cur, now); err != nil {
				return err
			}
			out, err = tx.SetReservationStatus(ctx, cur.ID, domain.ResReleased, now)
		case cur.Status == domain.ResCommitted && action == domain.ActionCommit,
			(cur.Status == domain.ResReleased || cur.Status == domain.ResExpired) && action == domain.ActionRelease:
			out = cur
		default:
			return domain.ErrStaleGeneration
		}
		if err != nil {
			return err
		}
		return s.record(ctx, tx, out, action, req.Key, hash)
	})
	return out, err
}

// ExpireReservations expires held reservations past their deadline and
// restores their quota (orphans of a publish that never finished). It
// returns how many it expired.
func (s *Service) ExpireReservations(ctx context.Context) (int, error) {
	n := 0
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		now := s.now()
		list, err := tx.LockExpiredReservations(ctx, now, 100)
		if err != nil {
			return err
		}
		for _, r := range list {
			if err := s.restore(ctx, tx, r, now); err != nil {
				return err
			}
			if _, err := tx.SetReservationStatus(ctx, r.ID, domain.ResExpired, now); err != nil {
				return err
			}
		}
		n = len(list)
		return nil
	})
	return n, err
}

// provisionCampus gives a campus organization its campus partnership plan
// the first time Payment finds it without a live subscription (FR-517). It
// reports whether the organization is a campus; a company is left alone.
func (s *Service) provisionCampus(ctx context.Context, orgID uuid.UUID) (bool, error) {
	info, err := s.d.Organizations.BillingInfo(ctx, orgID)
	if err != nil || info.Type != domain.OrgCampus {
		return false, err
	}
	return true, s.tx(ctx, func(ctx context.Context, tx Tx) error {
		plan, err := tx.PlanBySlug(ctx, domain.CampusPlanSlug)
		if err != nil {
			return err
		}
		return tx.ProvisionCampusPlan(ctx, orgID, plan.ID, s.today(), s.now())
	})
}

// Entitlements returns the organization's plan features (FR-514): none
// without a live subscription or trial.
func (s *Service) Entitlements(ctx context.Context, orgID uuid.UUID) (domain.Entitlements, error) {
	if orgID == uuid.Nil {
		return domain.Entitlements{}, domain.ErrInvalidArgument
	}
	out, err := s.entitlements(ctx, orgID)
	if err != nil || out.Plan != nil {
		return out, err
	}
	provisioned, err := s.provisionCampus(ctx, orgID)
	if err != nil || !provisioned {
		return out, err
	}
	return s.entitlements(ctx, orgID)
}

func (s *Service) entitlements(ctx context.Context, orgID uuid.UUID) (domain.Entitlements, error) {
	out := domain.Entitlements{OrganizationID: orgID}
	err := s.tx(ctx, func(ctx context.Context, tx Tx) error {
		credits, err := tx.CreditsRemaining(ctx, orgID)
		if err != nil {
			return err
		}
		switch {
		case credits > math.MaxInt32:
			out.PostCreditsRemaining = math.MaxInt32
		case credits > 0:
			out.PostCreditsRemaining = int32(credits)
		}
		sub, err := tx.CurrentSubscription(ctx, orgID, s.today())
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !sub.LiveOn(s.today()) {
			return nil
		}
		plan := sub.Plan
		out.Plan, out.Trial = &plan, sub.Trial
		if sub.EndDate != nil {
			// The end date is exclusive: access ends at its first instant.
			until := sub.EndDate.Add(-time.Nanosecond)
			out.ValidUntil = &until
		}
		if !plan.Unlimited() {
			out.SubscriptionPostsRemaining = sub.PostsRemaining()
		}
		return nil
	})
	return out, err
}
