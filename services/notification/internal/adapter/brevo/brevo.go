// Package brevo delivers email through the Brevo transactional API v3
// (POST /v3/smtp/email, TDD §10). It is used when
// FINDME_NOTIFICATION_BREVO_API_KEY is set.
package brevo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
	"time"

	appmail "github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

// DefaultBaseURL is the Brevo API origin.
const DefaultBaseURL = "https://api.brevo.com"

// Sender implements mail.Sender.
type Sender struct {
	// BaseURL is DefaultBaseURL in production.
	BaseURL string
	APIKey  string
	// Client defaults to a client with a 10 s timeout.
	Client *http.Client
}

var defaultClient = &http.Client{Timeout: 10 * time.Second}

type address struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

type request struct {
	Sender      address   `json:"sender"`
	To          []address `json:"to"`
	Subject     string    `json:"subject"`
	HTMLContent string    `json:"htmlContent"`
	TextContent string    `json:"textContent"`
}

// Send posts m and returns Brevo's messageId. A 4xx answer other than 429
// is permanent; 429, 5xx and transport errors are transient. The response
// body is never included in the error, so provider details do not reach
// the logs.
func (s Sender) Send(ctx context.Context, m appmail.Message) (string, error) {
	from, err := mail.ParseAddress(m.From)
	if err != nil {
		return "", fmt.Errorf("%w: brevo: sender address", appmail.ErrPermanent)
	}
	body, err := json.Marshal(request{
		Sender: address{Name: from.Name, Email: from.Address}, To: []address{{Email: m.To}},
		Subject: m.Subject, HTMLContent: m.HTML, TextContent: m.Text,
	})
	if err != nil {
		return "", fmt.Errorf("%w: brevo: encode", appmail.ErrPermanent)
	}
	base := s.BaseURL
	if base == "" {
		base = DefaultBaseURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(base, "/")+"/v3/smtp/email", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("%w: brevo: request", appmail.ErrPermanent)
	}
	req.Header.Set("api-key", s.APIKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	client := s.Client
	if client == nil {
		client = defaultClient
	}
	res, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("brevo: transport: %w", ctxErr(ctx, err))
	}
	defer func() { _ = res.Body.Close() }()
	raw, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	switch {
	case res.StatusCode >= 200 && res.StatusCode < 300:
		var out struct {
			MessageID string `json:"messageId"`
		}
		_ = json.Unmarshal(raw, &out)
		return out.MessageID, nil
	case res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500:
		return "", fmt.Errorf("brevo: status %d", res.StatusCode)
	default:
		return "", fmt.Errorf("%w: brevo: status %d", appmail.ErrPermanent, res.StatusCode)
	}
}

// ctxErr keeps the request URL out of the error.
func ctxErr(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if ue, ok := err.(interface{ Unwrap() error }); ok && ue.Unwrap() != nil {
		return ue.Unwrap()
	}
	return err
}
