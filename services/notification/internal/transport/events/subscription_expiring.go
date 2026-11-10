package eventstransport

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectSubscriptionExpiring reminds the billing contact 7 days before a
// subscription ends (API.md §14, FR-515).
const SubjectSubscriptionExpiring = "findme.subscription.expiring.v1"

type subscriptionExpiringData struct {
	SubscriptionID       uuid.UUID `json:"subscription_id"`
	OrganizationID       uuid.UUID `json:"organization_id"`
	BillingContactUserID uuid.UUID `json:"billing_contact_user_id"`
	PlanName             string    `json:"plan_name"`
	Trial                bool      `json:"trial"`
	EndDate              string    `json:"end_date"`
}

func subscriptionExpiring(raw []byte) (notify.Request, error) {
	var d subscriptionExpiringData
	if err := json.Unmarshal(raw, &d); err != nil || d.SubscriptionID == uuid.Nil || d.BillingContactUserID == uuid.Nil || d.PlanName == "" {
		return notify.Request{}, malformed(SubjectSubscriptionExpiring)
	}
	end, err := time.Parse(time.DateOnly, d.EndDate)
	if err != nil {
		return notify.Request{}, malformed(SubjectSubscriptionExpiring)
	}
	// end_date is exclusive: the last valid day is the day before.
	shown := end.AddDate(0, 0, -1).Format("02-01-2006")
	body := "Paket " + d.PlanName + " berlaku sampai " + shown + "."
	return notify.Request{
		UserID: d.BillingContactUserID, Type: domain.TypePayment,
		Title: "Langganan kamu segera berakhir", Body: &body,
		Data: map[string]any{
			"kind": "subscription_expiring", "subscription_id": d.SubscriptionID.String(),
			"organization_id": d.OrganizationID.String(), "plan_name": d.PlanName, "trial": d.Trial, "end_date": d.EndDate,
		},
		Email: &notify.EmailRequest{Template: mail.TemplateSubscriptionExpiring, Data: map[string]string{
			"plan_name": d.PlanName, "end_date": shown,
		}},
	}, nil
}
