package httptransport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"io"
	"net/http"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/payment/internal/transport/http/gen"
)

type webhookKey struct{}

// webhookAuth authenticates a provider delivery before anything else
// (FR-505, ADR-0015): the x-callback-token is compared in constant time and
// webhook-id must be present, else 401 with no side effect and no body read.
// It then reads the raw body once, so the payload hash covers the exact
// bytes received, and hands the hash to the handler.
func (s *Server) webhookAuth(next http.Handler) http.Handler {
	want := []byte(s.callbackToken)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("x-callback-token"))
		if subtle.ConstantTimeCompare(got, want) != 1 || r.Header.Get("webhook-id") == "" {
			httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized, "invalid webhook credentials")
			return
		}
		raw, err := io.ReadAll(r.Body)
		if err != nil {
			var mbe *http.MaxBytesError
			if errors.As(err, &mbe) {
				httpx.WriteError(w, http.StatusRequestEntityTooLarge, httpx.CodePayloadTooLarge, "request body too large")
				return
			}
			httpx.WriteError(w, http.StatusBadRequest, httpx.CodeInvalidRequest, "malformed request")
			return
		}
		sum := sha256.Sum256(raw)
		r.Body = io.NopCloser(bytes.NewReader(raw))
		ctx := context.WithValue(r.Context(), webhookKey{}, hex.EncodeToString(sum[:]))
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

var errWebhookRoute = httpx.NewError(http.StatusNotFound, httpx.CodeNotFound, "not found")

// ReceiveXenditWebhook implements FR-504–FR-507 (API.md §8.8).
func (s *Server) ReceiveXenditWebhook(ctx context.Context, req gen.ReceiveXenditWebhookRequestObject) (gen.ReceiveXenditWebhookResponseObject, error) {
	hash, ok := ctx.Value(webhookKey{}).(string)
	if !ok {
		// Only the authenticated absolute route sets the hash; the generated
		// /api/v1 twin of the path answers nothing.
		return nil, errWebhookRoute
	}
	if subtle.ConstantTimeCompare([]byte(req.Params.XCallbackToken), []byte(s.callbackToken)) != 1 {
		return nil, errUnauthenticated
	}
	b := req.Body
	d := b.Data
	wh := domain.Webhook{
		ID: req.Params.WebhookId, Hash: hash, Event: string(b.Event), PaymentRequestID: d.PaymentRequestId,
		ReferenceID: d.ReferenceId, RequestAmount: d.RequestAmount, Currency: d.Currency, Status: string(d.Status),
		Created: b.Created,
	}
	if d.PaymentId != nil {
		wh.PaymentID = *d.PaymentId
	}
	if d.FailureCode != nil {
		wh.FailureCode = *d.FailureCode
	}
	if d.ChannelCode != nil {
		wh.ChannelCode = *d.ChannelCode
	}
	if err := s.svc.HandleWebhook(ctx, wh); err != nil {
		if errors.Is(err, domain.ErrWebhookMismatch) || errors.Is(err, domain.ErrUnknownReference) {
			s.logger.WarnContext(ctx, "webhook rejected", "webhook_id", wh.ID, "event", wh.Event, "reason", err.Error())
		}
		return nil, mapErr(err)
	}
	return gen.ReceiveXenditWebhook200JSONResponse{Success: true, Message: "Webhook processed"}, nil
}
