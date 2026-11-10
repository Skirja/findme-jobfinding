package eventstransport

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectSubscriptionExpired tells the billing contact that a subscription
// ended and its premium features stopped (API.md §14, FR-514).
const SubjectSubscriptionExpired = "findme.subscription.expired.v1"

type subscriptionExpiredData struct {
	SubscriptionID       uuid.UUID `json:"subscription_id"`
	OrganizationID       uuid.UUID `json:"organization_id"`
	BillingContactUserID uuid.UUID `json:"billing_contact_user_id"`
	PlanName             string    `json:"plan_name"`
	Trial                bool      `json:"trial"`
	Reason               string    `json:"reason"`
	ExpiredAt            time.Time `json:"expired_at"`
}

// errSkip marks an event that notifies nobody.
var errSkip = errors.New("no notification")

func subscriptionExpired(raw []byte) (notify.Request, error) {
	var d subscriptionExpiredData
	if err := json.Unmarshal(raw, &d); err != nil || d.SubscriptionID == uuid.Nil || d.BillingContactUserID == uuid.Nil ||
		d.PlanName == "" || d.ExpiredAt.IsZero() || (d.Reason != "expired" && d.Reason != "cancelled" && d.Reason != "replaced") {
		return notify.Request{}, malformed(SubjectSubscriptionExpired)
	}
	if d.Reason == "replaced" {
		// A newly paid plan took over; payment.completed already tells the
		// billing contact.
		return notify.Request{}, errSkip
	}
	body := "Fitur premium paket " + d.PlanName + " kini nonaktif."
	return notify.Request{
		UserID: d.BillingContactUserID, Type: domain.TypePayment,
		Title: "Langganan kamu sudah berakhir", Body: &body,
		Data: map[string]any{
			"kind": "subscription_expired", "subscription_id": d.SubscriptionID.String(),
			"organization_id": d.OrganizationID.String(), "plan_name": d.PlanName, "trial": d.Trial,
		},
		Email: &notify.EmailRequest{Template: mail.TemplateSubscriptionExpired, Data: map[string]string{"plan_name": d.PlanName}},
	}, nil
}
