//go:build integration

package httptransport_test

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/ratelimit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat/chattest"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/config"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
	httptransport "github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/http/gen"
	"github.com/Skirja/findme-jobfinding/services/chat/migrations"
)

const origin = "https://findme.test"

type memLimiter struct {
	mu sync.Mutex
	n  map[string]int
}

func (l *memLimiter) Allow(_ context.Context, rule ratelimit.Rule, key string) (ratelimit.Decision, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.n[rule.Name+key]++
	if l.n[rule.Name+key] > rule.Limit {
		return ratelimit.Decision{Allowed: false, RetryAfter: 42 * time.Second}, nil
	}
	return ratelimit.Decision{Allowed: true}, nil
}

type keySource struct{ key *rsa.PrivateKey }

func (k keySource) Key(context.Context, string) (any, error) { return &k.key.PublicKey, nil }

type env struct {
	h   http.Handler
	key *rsa.PrivateKey
	dir *chattest.Directory
}

func newEnv(t *testing.T) *env {
	t.Helper()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(context.Background(), dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	e := &env{key: testkit.RSAKey(t), dir: chattest.NewDirectory()}
	cfg := chat.DefaultConfig()
	cfg.AllowedOrigins = []string{origin}
	svc := chat.New(cfg, chat.Deps{
		Store: postgres.NewStore(pool), Directory: e.dir, Objects: chattest.NewObjects(),
		Uploads:     uploadticket.NewMemory[chat.UploadTicket](domain.ErrUploadNotFound),
		Tickets:     chattest.NewTickets(time.Now),
		Revocations: chattest.NewRevocations(), Presence: chattest.NewPresence(), Bus: chattest.NewBus(),
		Limiter: chattest.NewLimiter(), Clock: time.Now,
	})
	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))
	h, err := service.NewHTTPHandler(logger, gen.GetSpec, nil, func(api chi.Router) {
		if err := httptransport.Mount(api, httptransport.Options{
			Service: svc, Verifier: authjwt.NewVerifier(keySource{e.key}),
			Limiter: &memLimiter{n: map[string]int{}}, Logger: logger,
			WebSocket: http.NotFoundHandler(),
		}); err != nil {
			t.Fatal(err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	// Contract conformance (ADR-0033): every response is validated against the spec.
	h = testkit.ConformResponses(t, gen.GetSpec, h)
	e.h = h
	return e
}

func (e *env) token(t *testing.T, user uuid.UUID, role string) string {
	return testkit.MintJWT(t, e.key, testkit.TokenOptions{Subject: user.String(), Role: role})
}

type result struct {
	Code int
	Body map[string]any
}

func (e *env) do(t *testing.T, method, path, token string, body any, hdr ...string) result {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequestWithContext(t.Context(), method, path, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	out := result{Code: rec.Code}
	_ = json.Unmarshal(rec.Body.Bytes(), &out.Body)
	return out
}

func code(r result) string {
	if e, ok := r.Body["error"].(map[string]any); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

// TC-CHAT-401..TC-CHAT-415 over HTTP: authentication, roles, origins,
// participation (IDOR) and the error envelope.
func TestTC_CHAT_415_HTTPAccess(t *testing.T) {
	e := newEnv(t)
	emp, _ := e.dir.AddEmployer("HR", "PT Maju")
	sk := e.dir.AddUser(domain.RoleSeeker, "Sari")
	empTok, skTok := e.token(t, emp, "employer"), e.token(t, sk, "seeker")

	// 401 without a token, 403 for other roles.
	if r := e.do(t, http.MethodPost, "/api/v1/chat/ws-ticket", "", nil, "Origin", origin); r.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous ticket = %d", r.Code)
	}
	admin := e.token(t, uuid.Must(uuid.NewV7()), "admin")
	if r := e.do(t, http.MethodGet, "/api/v1/chat/conversations", admin, nil); r.Code != http.StatusForbidden || code(r) != "ROLE_NOT_ALLOWED" {
		t.Fatalf("admin list = %d %v", r.Code, r.Body)
	}
	// Ticket: allowed origin only.
	if r := e.do(t, http.MethodPost, "/api/v1/chat/ws-ticket", skTok, nil, "Origin", "https://evil.test"); r.Code != http.StatusForbidden {
		t.Fatalf("bad origin = %d", r.Code)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/ws-ticket", skTok, nil); r.Code != http.StatusForbidden {
		t.Fatalf("no origin = %d", r.Code)
	}
	r := e.do(t, http.MethodPost, "/api/v1/chat/ws-ticket", skTok, nil, "Origin", origin)
	data, _ := r.Body["data"].(map[string]any)
	if r.Code != http.StatusOK || data["ticket"] == "" || data["expires_in"] != float64(30) {
		t.Fatalf("ticket = %d %v", r.Code, r.Body)
	}

	// Create: 201 then 200; invalid recipient 422.
	r = e.do(t, http.MethodPost, "/api/v1/chat/conversations", empTok, map[string]any{"recipient_id": sk, "initial_message": "Halo"})
	if r.Code != http.StatusCreated {
		t.Fatalf("create = %d %v", r.Code, r.Body)
	}
	conv := r.Body["data"].(map[string]any)["id"].(string)
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations", empTok, map[string]any{"recipient_id": sk}); r.Code != http.StatusOK {
		t.Fatalf("existing = %d", r.Code)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations", skTok, map[string]any{"recipient_id": sk}); r.Code != http.StatusUnprocessableEntity {
		t.Fatalf("self = %d", r.Code)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations", empTok, map[string]any{"recipient_id": "x"}); r.Code != http.StatusUnprocessableEntity && r.Code != http.StatusBadRequest {
		t.Fatalf("bad uuid = %d", r.Code)
	}

	// Participants read and send; a stranger gets 404 everywhere (IDOR).
	if r := e.do(t, http.MethodGet, "/api/v1/chat/conversations/"+conv+"/messages", skTok, nil); r.Code != http.StatusOK || len(r.Body["data"].([]any)) != 1 {
		t.Fatalf("history = %d %v", r.Code, r.Body)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations/"+conv+"/messages", skTok, map[string]any{"type": "text", "content": "Hai"}); r.Code != http.StatusCreated {
		t.Fatalf("send = %d %v", r.Code, r.Body)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations/"+conv+"/messages", skTok, map[string]any{"type": "text", "content": ""}); r.Code != http.StatusUnprocessableEntity {
		t.Fatalf("empty = %d", r.Code)
	}
	stranger := e.token(t, e.dir.AddUser(domain.RoleSeeker, "X"), "seeker")
	for _, p := range []struct{ m, path string }{
		{http.MethodGet, "/api/v1/chat/conversations/" + conv},
		{http.MethodGet, "/api/v1/chat/conversations/" + conv + "/messages"},
		{http.MethodPost, "/api/v1/chat/conversations/" + conv + "/read"},
		{http.MethodPost, "/api/v1/chat/conversations/" + conv + "/archive"},
		{http.MethodPost, "/api/v1/chat/conversations/" + conv + "/block"},
		{http.MethodGet, "/api/v1/chat/presence/" + sk.String()},
	} {
		if r := e.do(t, p.m, p.path, stranger, nil); r.Code != http.StatusNotFound {
			t.Fatalf("stranger %s %s = %d", p.m, p.path, r.Code)
		}
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations/"+conv+"/read", empTok, map[string]any{}); r.Code != http.StatusOK {
		t.Fatalf("read = %d %v", r.Code, r.Body)
	}
	if r := e.do(t, http.MethodGet, "/api/v1/chat/presence/"+sk.String(), empTok, nil); r.Code != http.StatusOK {
		t.Fatalf("presence = %d", r.Code)
	}
	// Block: sends become 409 INVALID_STATE.
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations/"+conv+"/block", skTok, nil); r.Code != http.StatusOK {
		t.Fatalf("block = %d", r.Code)
	}
	if r := e.do(t, http.MethodPost, "/api/v1/chat/conversations/"+conv+"/messages", empTok, map[string]any{"type": "text", "content": "x"}); r.Code != http.StatusConflict || code(r) != "INVALID_STATE" {
		t.Fatalf("blocked send = %d %v", r.Code, r.Body)
	}
	// The twin /api/v1/ws route of the documented /ws is not served.
	if r := e.do(t, http.MethodGet, "/api/v1/ws?ticket=x", "", nil); r.Code != http.StatusNotFound {
		t.Fatalf("twin ws = %d", r.Code)
	}
}
