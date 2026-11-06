package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type result struct {
	status      int
	contentType string
	body        string
}

func doRequest(t *testing.T, method string) result {
	t.Helper()
	srv := httptest.NewServer(newHandler())
	t.Cleanup(srv.Close)

	req, err := http.NewRequestWithContext(t.Context(), method, srv.URL+"/healthz", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	res, err := srv.Client().Do(req)
	if err != nil {
		t.Fatalf("%s /healthz: %v", method, err)
	}
	defer func() { _ = res.Body.Close() }()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return result{status: res.StatusCode, contentType: res.Header.Get("Content-Type"), body: string(body)}
}

func TestHealthz(t *testing.T) {
	got := doRequest(t, http.MethodGet)

	if got.status != http.StatusOK {
		t.Fatalf("status = %d, want %d", got.status, http.StatusOK)
	}
	if got.contentType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got.contentType)
	}
	if got.body != `{"status":"ok"}` {
		t.Fatalf("body = %s, want {\"status\":\"ok\"}", got.body)
	}
}

func TestHealthzRejectsOtherMethods(t *testing.T) {
	got := doRequest(t, http.MethodPost)

	if got.status != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", got.status, http.StatusMethodNotAllowed)
	}
}
