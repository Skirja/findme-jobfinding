package brevo_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/brevo"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/app/mail"
)

var msg = mail.Message{
	From: "FINDME <no-reply@findme.test>", To: "budi@example.com",
	Subject: "Halo", Text: "teks", HTML: "<p>html</p>",
}

// TC-NOTIF-906: the Brevo adapter posts to /v3/smtp/email with the API key
// and returns the provider message ID.
func TestTC_NOTIF_906_BrevoSend(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v3/smtp/email" || r.Header.Get("api-key") != "key-123" ||
			r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("request = %s %s api-key=%q ct=%q", r.Method, r.URL.Path, r.Header.Get("api-key"), r.Header.Get("Content-Type"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"messageId":"<202611100800.1@smtp-relay.mailin.fr>"}`))
	}))
	defer srv.Close()

	id, err := brevo.Sender{BaseURL: srv.URL, APIKey: "key-123", Client: srv.Client()}.Send(t.Context(), msg)
	if err != nil || id != "<202611100800.1@smtp-relay.mailin.fr>" {
		t.Fatalf("send = %q, %v", id, err)
	}
	sender, _ := got["sender"].(map[string]any)
	to, _ := got["to"].([]any)
	first, _ := to[0].(map[string]any)
	if sender["email"] != "no-reply@findme.test" || sender["name"] != "FINDME" || first["email"] != "budi@example.com" ||
		got["subject"] != "Halo" || got["htmlContent"] != "<p>html</p>" || got["textContent"] != "teks" {
		t.Fatalf("body = %v", got)
	}
}

// TC-NOTIF-906: a 4xx answer (other than 429) is permanent; 429, 5xx and
// network errors are transient and retried by the worker.
func TestTC_NOTIF_906_BrevoErrors(t *testing.T) {
	for status, permanent := range map[int]bool{400: true, 401: true, 429: false, 500: false, 503: false} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"code":"x","message":"secret details"}`))
		}))
		_, err := brevo.Sender{BaseURL: srv.URL, APIKey: "k", Client: srv.Client()}.Send(t.Context(), msg)
		srv.Close()
		if err == nil || errors.Is(err, mail.ErrPermanent) != permanent {
			t.Fatalf("status %d: err = %v, permanent = %v", status, err, permanent)
		}
	}
	_, err := brevo.Sender{BaseURL: "http://127.0.0.1:1", APIKey: "k"}.Send(t.Context(), msg)
	if err == nil || errors.Is(err, mail.ErrPermanent) {
		t.Fatalf("network error = %v, want transient", err)
	}
}
