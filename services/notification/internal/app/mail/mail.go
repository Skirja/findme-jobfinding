// Package mail defines the email port of the Notification service and the
// templates of event emails (FR-906). Adapters deliver through Brevo
// (POST /v3/smtp/email) in production and SMTP (Mailpit) in development.
package mail

import (
	"context"
	"errors"
	"regexp"

	kitlog "github.com/Skirja/findme-jobfinding/packages/go-kit/log"
)

// Message is one rendered email.
type Message struct {
	From    string
	To      string
	Subject string
	Text    string
	HTML    string
}

// Sender delivers a message and returns the provider message ID ("" when
// the provider gives none).
type Sender interface {
	Send(ctx context.Context, m Message) (string, error)
}

// ErrPermanent marks a delivery failure that a retry cannot fix (for
// example a rejected recipient); other errors are retried.
var ErrPermanent = errors.New("mail: permanent failure")

// addressRe finds email addresses inside free text such as an SMTP reply
// ("550 5.1.1 <budi@example.com>: Recipient address rejected").
var addressRe = regexp.MustCompile(`[^\s<>()"',;:@]+@[^\s<>()"',;:@]+`)

// MaskAddresses masks every email address in s ("b***@example.com") so a
// provider error can be logged without the full address.
func MaskAddresses(s string) string {
	return addressRe.ReplaceAllStringFunc(s, kitlog.MaskEmail)
}
