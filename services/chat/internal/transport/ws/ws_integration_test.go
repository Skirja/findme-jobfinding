//go:build integration

package ws_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/postgres"
	redisadapter "github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat/chattest"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/config"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/transport/ws"
	"github.com/Skirja/findme-jobfinding/services/chat/migrations"
)

const origin = "http://findme.test"

type env struct {
	svc     *chat.Service
	dir     *chattest.Directory
	rdb     *redis.Client
	control redisadapter.Control
	url     string
}

func newEnv(t *testing.T) *env {
	t.Helper()
	ctx := context.Background()
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	opts, err := redis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })
	e := &env{dir: chattest.NewDirectory(), rdb: rdb, control: redisadapter.Control{Client: rdb}}
	cfg := chat.DefaultConfig()
	cfg.AllowedOrigins = []string{origin}
	e.svc = chat.New(cfg, chat.Deps{
		Store: postgres.NewStore(pool), Directory: e.dir, Objects: chattest.NewObjects(),
		Uploads:     uploadticket.NewMemory[chat.UploadTicket](domain.ErrUploadNotFound),
		Tickets:     redisadapter.Tickets{Client: rdb},
		Revocations: authjwt.RedisRevocations{Client: rdb},
		Presence:    redisadapter.Presence{Client: rdb},
		Bus:         redisadapter.Bus{Client: rdb},
		Limiter:     chattest.NewLimiter(),
		Clock:       time.Now,
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	gw := ws.New(e.svc, rdb, logger, ws.Config{MaxAge: time.Minute, PingTimeout: time.Minute})
	runCtx, cancel := context.WithCancel(ctx)
	t.Cleanup(cancel)
	go func() { _ = gw.Run(runCtx) }()
	srv := httptest.NewServer(gw)
	t.Cleanup(srv.Close)
	e.url = "ws" + strings.TrimPrefix(srv.URL, "http")
	return e
}

func (e *env) pair(t *testing.T) (chat.Actor, chat.Actor, uuid.UUID) {
	t.Helper()
	emp, _ := e.dir.AddEmployer("HR", "PT")
	sk := e.dir.AddUser(domain.RoleSeeker, "Sari")
	a := chat.Actor{UserID: emp, Role: domain.RoleEmployer, SessionID: uuid.NewString()}
	b := chat.Actor{UserID: sk, Role: domain.RoleSeeker, SessionID: uuid.NewString()}
	c, _, err := e.svc.CreateConversation(context.Background(), a, chat.CreateInput{RecipientID: sk})
	if err != nil {
		t.Fatal(err)
	}
	return a, b, c.ID
}

func (e *env) dial(t *testing.T, a chat.Actor, hdrOrigin string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	tk, err := e.svc.IssueTicket(context.Background(), a, origin)
	if err != nil {
		t.Fatal(err)
	}
	return e.dialTicket(t, tk, hdrOrigin)
}

func (e *env) dialTicket(t *testing.T, ticket, hdrOrigin string) (*websocket.Conn, *http.Response, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	c, resp, err := websocket.Dial(ctx, e.url+"/ws?ticket="+ticket, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {hdrOrigin}}})
	if err == nil {
		t.Cleanup(func() { _ = c.CloseNow() })
	}
	return c, resp, err
}

type frame struct {
	Type      string          `json:"type"`
	RequestID string          `json:"request_id"`
	Data      json.RawMessage `json:"data"`
}

// next reads frames until one of typ arrives.
func next(t *testing.T, c *websocket.Conn, typ string) frame {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		var f frame
		if err := wsjson.Read(ctx, c, &f); err != nil {
			t.Fatalf("waiting for %s: %v", typ, err)
		}
		if f.Type == typ {
			return f
		}
	}
}

func send(t *testing.T, c *websocket.Conn, v any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, c, v); err != nil {
		t.Fatal(err)
	}
}

func status(resp *http.Response) int {
	if resp == nil {
		return 0
	}
	return resp.StatusCode
}

func TestTC_CHAT_415_HandshakeRejects(t *testing.T) {
	e := newEnv(t)
	_, sk, _ := e.pair(t)
	if _, resp, err := e.dialTicket(t, "", origin); err == nil || status(resp) != http.StatusBadRequest && status(resp) != http.StatusUnauthorized {
		t.Fatalf("no ticket: %v %d", err, status(resp))
	}
	if _, resp, err := e.dialTicket(t, "nope", origin); err == nil || status(resp) != http.StatusUnauthorized {
		t.Fatalf("unknown ticket: %v %d", err, status(resp))
	}
	if _, resp, err := e.dial(t, sk, "http://evil.test"); err == nil || status(resp) != http.StatusForbidden {
		t.Fatalf("wrong origin: %v %d", err, status(resp))
	}
	tk, _ := e.svc.IssueTicket(context.Background(), sk, origin)
	c, _, err := e.dialTicket(t, tk, origin)
	if err != nil {
		t.Fatal(err)
	}
	conn := next(t, c, "connection")
	if !strings.Contains(string(conn.Data), sk.UserID.String()) {
		t.Fatalf("connection frame = %s", conn.Data)
	}
	if _, resp, err := e.dialTicket(t, tk, origin); err == nil || status(resp) != http.StatusUnauthorized {
		t.Fatalf("reused ticket: %v %d", err, status(resp))
	}
}

func TestTC_CHAT_401_MessageDeliveredBothWays(t *testing.T) {
	e := newEnv(t)
	emp, sk, conv := e.pair(t)
	a, _, err := e.dial(t, emp, origin)
	if err != nil {
		t.Fatal(err)
	}
	b, _, err := e.dial(t, sk, origin)
	if err != nil {
		t.Fatal(err)
	}
	next(t, a, "connection")
	next(t, b, "connection")
	send(t, a, map[string]any{"type": "message", "request_id": "r-1", "data": map[string]any{"conversation_id": conv, "content": "Halo", "type": "text"}})
	echo := next(t, a, "message")
	got := next(t, b, "message")
	if echo.RequestID != "r-1" || got.RequestID != "" {
		t.Fatalf("request ids: echo=%q got=%q", echo.RequestID, got.RequestID)
	}
	var m struct {
		Content  string    `json:"content"`
		SenderID uuid.UUID `json:"sender_id"`
	}
	_ = json.Unmarshal(got.Data, &m)
	if m.Content != "Halo" || m.SenderID != emp.UserID {
		t.Fatalf("message = %s", got.Data)
	}
	// Typing reaches the other side; read gives a receipt.
	send(t, b, map[string]any{"type": "typing", "data": map[string]any{"conversation_id": conv, "is_typing": true}})
	next(t, a, "typing")
	var full struct {
		ID uuid.UUID `json:"id"`
	}
	_ = json.Unmarshal(got.Data, &full)
	send(t, b, map[string]any{"type": "read", "data": map[string]any{"conversation_id": conv, "message_id": full.ID}})
	next(t, a, "read_receipt")
	send(t, b, map[string]any{"type": "ping", "data": map[string]any{}})
	next(t, b, "pong")
}

func TestTC_CHAT_405_RestEqualsWebSocket(t *testing.T) {
	e := newEnv(t)
	emp, sk, conv := e.pair(t)
	b, _, err := e.dial(t, sk, origin)
	if err != nil {
		t.Fatal(err)
	}
	next(t, b, "connection")
	content := "via REST"
	sent, err := e.svc.SendMessage(context.Background(), emp, conv, chat.SendInput{Type: domain.TypeText, Content: &content})
	if err != nil {
		t.Fatal(err)
	}
	got := next(t, b, "message")
	var m struct {
		ID      uuid.UUID `json:"id"`
		Content string    `json:"content"`
	}
	_ = json.Unmarshal(got.Data, &m)
	if m.ID != sent.ID || m.Content != content {
		t.Fatalf("frame = %s", got.Data)
	}
}

func TestTC_CHAT_415_FramesAuthorized(t *testing.T) {
	e := newEnv(t)
	_, _, conv := e.pair(t)
	strangerID := e.dir.AddUser(domain.RoleSeeker, "X")
	stranger := chat.Actor{UserID: strangerID, Role: domain.RoleSeeker, SessionID: uuid.NewString()}
	c, _, err := e.dial(t, stranger, origin)
	if err != nil {
		t.Fatal(err)
	}
	next(t, c, "connection")
	send(t, c, map[string]any{"type": "message", "request_id": "x", "data": map[string]any{"conversation_id": conv, "content": "spam", "type": "text"}})
	f := next(t, c, "error")
	if f.RequestID != "x" || !strings.Contains(string(f.Data), "NOT_FOUND") {
		t.Fatalf("non-member error = %s", f.Data)
	}
	send(t, c, map[string]any{"type": "nonsense", "data": map[string]any{}})
	if f := next(t, c, "error"); !strings.Contains(string(f.Data), "INVALID_REQUEST") {
		t.Fatalf("bad frame error = %s", f.Data)
	}
}

func TestTC_CHAT_412_BlockedFrameRejected(t *testing.T) {
	e := newEnv(t)
	emp, _, conv := e.pair(t)
	if _, err := e.svc.Block(context.Background(), emp, conv); err != nil {
		t.Fatal(err)
	}
	c, _, err := e.dial(t, emp, origin)
	if err != nil {
		t.Fatal(err)
	}
	next(t, c, "connection")
	send(t, c, map[string]any{"type": "message", "data": map[string]any{"conversation_id": conv, "content": "x", "type": "text"}})
	if f := next(t, c, "error"); !strings.Contains(string(f.Data), "INVALID_STATE") {
		t.Fatalf("blocked error = %s", f.Data)
	}
}

func TestTC_CHAT_415_SessionRevokeClosesSocket(t *testing.T) {
	e := newEnv(t)
	_, sk, _ := e.pair(t)
	c, _, err := e.dial(t, sk, origin)
	if err != nil {
		t.Fatal(err)
	}
	next(t, c, "connection")
	if err := (authjwt.RedisRevocations{Client: e.rdb}).Revoke(context.Background(), time.Minute, sk.SessionID); err != nil {
		t.Fatal(err)
	}
	if err := e.control.CloseSession(context.Background(), sk.SessionID); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for {
		var f frame
		err := wsjson.Read(ctx, c, &f)
		if err == nil {
			continue
		}
		var ce websocket.CloseError
		if !errors.As(err, &ce) || ce.Code != ws.CloseSessionEnded {
			t.Fatalf("close = %v", err)
		}
		return
	}
}
