package eventstransport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/natsx"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/notify"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/domain"
)

// SubjectPaymentCompleted tells the billing contact a payment succeeded
// (API.md §14, FR-516).
const SubjectPaymentCompleted = "findme.payment.completed.v1"

// PaymentConsumer reads Payment's stream with one durable: payment
// completions and the subscription reminders and expiries (FR-514–FR-516).
var PaymentConsumer = natsx.ConsumerConfig{
	Stream:   "FINDME_PAYMENT",
	Durable:  "notification-payment",
	Subjects: []string{SubjectPaymentCompleted, SubjectSubscriptionExpiring, SubjectSubscriptionExpired},
}

// PaymentHandler routes Payment's events by subject and dispatches them in
// the consumer's transaction. Malformed data is permanent (DLQ).
func PaymentHandler(svc *notify.Service, store Binder) natsx.Handler {
	return func(ctx context.Context, tx pgx.Tx, ev natsx.Event) error {
		var (
			r   notify.Request
			err error
		)
		switch ev.Type {
		case SubjectPaymentCompleted:
			r, err = paymentCompleted(ev.Data)
		case SubjectSubscriptionExpiring:
			r, err = subscriptionExpiring(ev.Data)
		case SubjectSubscriptionExpired:
			r, err = subscriptionExpired(ev.Data)
		default:
			return fmt.Errorf("%w: unexpected subject %q", natsx.ErrPermanent, ev.Type)
		}
		if errors.Is(err, errSkip) {
			return nil
		}
		if err != nil {
			return err
		}
		return svc.Dispatch(ctx, store.Bind(tx), r)
	}
}

type paymentCompletedData struct {
	InvoiceID            uuid.UUID `json:"invoice_id"`
	InvoiceNumber        string    `json:"invoice_number"`
	OrganizationID       uuid.UUID `json:"organization_id"`
	BillingContactUserID uuid.UUID `json:"billing_contact_user_id"`
	AmountIDR            int64     `json:"amount_idr"`
	Purpose              string    `json:"purpose"`
	PlanName             *string   `json:"plan_name"`
	Quantity             *int      `json:"quantity"`
	PaidAt               time.Time `json:"paid_at"`
}

// rupiah formats an IDR amount the Indonesian way: Rp 999.000.
func rupiah(n int64) string {
	s := strconv.FormatInt(n, 10)
	var b strings.Builder
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(c)
	}
	return "Rp " + b.String()
}

func paymentCompleted(raw []byte) (notify.Request, error) {
	var d paymentCompletedData
	if err := json.Unmarshal(raw, &d); err != nil || d.InvoiceID == uuid.Nil || d.BillingContactUserID == uuid.Nil ||
		d.InvoiceNumber == "" || d.AmountIDR < 0 || (d.Purpose != "subscription" && d.Purpose != "post_purchase") ||
		(d.Purpose == "subscription" && d.PlanName == nil) || (d.Purpose == "post_purchase" && d.Quantity == nil) {
		return notify.Request{}, malformed(SubjectPaymentCompleted)
	}
	amount := rupiah(d.AmountIDR)
	data := map[string]any{
		"kind": "payment_completed", "invoice_id": d.InvoiceID.String(), "invoice_number": d.InvoiceNumber,
		"organization_id": d.OrganizationID.String(), "amount_idr": d.AmountIDR, "purpose": d.Purpose,
	}
	email := map[string]string{"invoice_number": d.InvoiceNumber, "amount": amount}
	var body string
	if d.Purpose == "subscription" {
		data["plan_name"] = *d.PlanName
		body = "Paket " + *d.PlanName + " kini aktif."
		email["item_id"] = "Paket " + *d.PlanName + " organisasi kamu kini aktif."
		email["item_en"] = "Your organization's " + *d.PlanName + " plan is now active."
	} else {
		n := strconv.Itoa(*d.Quantity)
		data["quantity"] = *d.Quantity
		body = n + " kredit lowongan siap dipakai."
		email["item_id"] = n + " kredit lowongan kini siap dipakai."
		email["item_en"] = n + " job post credit(s) are ready to use."
	}
	return notify.Request{
		UserID: d.BillingContactUserID, Type: domain.TypePayment,
		Title: "Pembayaran " + amount + " berhasil", Body: &body, Data: data,
		Email: &notify.EmailRequest{Template: mail.TemplatePaymentCompleted, Data: email},
	}, nil
}
