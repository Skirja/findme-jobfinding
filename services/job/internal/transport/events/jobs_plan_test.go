package eventstransport_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	eventstransport "github.com/Skirja/findme-jobfinding/services/job/internal/transport/events"
)

type planChanges struct {
	orgs []uuid.UUID
	err  error
}

func (p *planChanges) ApplyPlanChange(_ context.Context, orgID uuid.UUID) error {
	p.orgs = append(p.orgs, orgID)
	return p.err
}

// TC-PAY-514: findme.subscription.expired.v1 re-applies the plan of the
// organization; malformed data is permanent and a Payment outage retries.
func TestTC_PAY_514_PlanHandler(t *testing.T) {
	org := uuid.Must(uuid.NewV7())
	p := &planChanges{}
	h := eventstransport.PlanHandler(p)
	data := []byte(`{"subscription_id":"` + uuid.NewString() + `","organization_id":"` + org.String() + `","billing_contact_user_id":"` + uuid.NewString() + `","plan_name":"Pro","trial":false,"reason":"expired","expired_at":"2026-11-10T00:00:00Z"}`)
	if err := h(context.Background(), nil, natsx.Event{Data: data}); err != nil || len(p.orgs) != 1 || p.orgs[0] != org {
		t.Fatalf("handled = %v %v", p.orgs, err)
	}
	for _, bad := range []string{`{`, `{"organization_id":"nope"}`, `{}`} {
		if err := h(context.Background(), nil, natsx.Event{Data: []byte(bad)}); !errors.Is(err, natsx.ErrPermanent) {
			t.Fatalf("%s = %v", bad, err)
		}
	}
	p.err = errors.New("payment down")
	if err := h(context.Background(), nil, natsx.Event{Data: data}); err == nil || errors.Is(err, natsx.ErrPermanent) {
		t.Fatalf("outage = %v", err)
	}
	if eventstransport.PlanConsumer.Stream != "FINDME_PAYMENT" || eventstransport.PlanConsumer.Subjects[0] != eventstransport.SubjectSubscriptionExpired {
		t.Fatalf("consumer = %+v", eventstransport.PlanConsumer)
	}
}
