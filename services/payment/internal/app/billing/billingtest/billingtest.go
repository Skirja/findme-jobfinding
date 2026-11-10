// Package billingtest holds test doubles of the billing ports: the Job
// organization reads and the payment provider.
package billingtest

import (
	"context"
	"sync"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/payment/internal/app/billing"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
)

// Orgs is an in-memory billing.Organizations.
type Orgs struct {
	mu      sync.Mutex
	members map[uuid.UUID]domain.Membership
	infos   map[uuid.UUID]domain.BillingInfo
	// Calls counts BillingInfo calls.
	Calls int
}

var _ billing.Organizations = (*Orgs)(nil)

// NewOrgs builds an empty Orgs.
func NewOrgs() *Orgs {
	return &Orgs{members: map[uuid.UUID]domain.Membership{}, infos: map[uuid.UUID]domain.BillingInfo{}}
}

// Org registers an organization owned by owner and returns its ID.
func (o *Orgs) Org(t domain.OrgType, owner uuid.UUID) uuid.UUID {
	o.mu.Lock()
	defer o.mu.Unlock()
	id := uuid.Must(uuid.NewV7())
	o.infos[id] = domain.BillingInfo{OrganizationID: id, Name: "Org " + id.String()[:8], Type: t, BillingContactUserID: owner}
	o.members[owner] = domain.Membership{OrganizationID: id, Type: t, CanManage: true}
	return id
}

// Remove forgets an organization, as if it were deleted in Job.
func (o *Orgs) Remove(org uuid.UUID) {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.infos, org)
}

// Join adds user to org with or without billing permission.
func (o *Orgs) Join(user, org uuid.UUID, canManage bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.members[user] = domain.Membership{OrganizationID: org, Type: o.infos[org].Type, CanManage: canManage}
}

// Member implements billing.Organizations.
func (o *Orgs) Member(_ context.Context, user uuid.UUID) (domain.Membership, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	m, ok := o.members[user]
	if !ok {
		return domain.Membership{}, domain.ErrOrganizationNotFound
	}
	return m, nil
}

// BillingInfo implements billing.Organizations.
func (o *Orgs) BillingInfo(_ context.Context, org uuid.UUID) (domain.BillingInfo, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.Calls++
	bi, ok := o.infos[org]
	if !ok {
		return domain.BillingInfo{}, domain.ErrNotFound
	}
	return bi, nil
}

// Provider is a programmable billing.Provider.
type Provider struct {
	mu sync.Mutex
	// Err, when set, is returned instead of a checkout.
	Err      error
	Requests []billing.PaymentRequest
}

var _ billing.Provider = (*Provider)(nil)

// CreatePaymentRequest implements billing.Provider.
func (p *Provider) CreatePaymentRequest(_ context.Context, r billing.PaymentRequest) (billing.PaymentRequestResult, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Requests = append(p.Requests, r)
	if p.Err != nil {
		return billing.PaymentRequestResult{}, p.Err
	}
	return billing.PaymentRequestResult{ProviderID: "pr-" + r.ReferenceID, CheckoutURL: "https://checkout.test/" + r.ReferenceID}, nil
}

// Calls returns how many Payment Requests were asked for.
func (p *Provider) Calls() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.Requests)
}

// SetErr changes the next answers.
func (p *Provider) SetErr(err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Err = err
}
