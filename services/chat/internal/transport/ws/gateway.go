// Package ws is the WebSocket gateway of Chat (API.md §12, ADR-0013,
// ADR-0023): the ticket handshake on /ws, frame dispatch to the chat use
// cases, and fan-out of frames from Valkey Pub/Sub to local sockets.
package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/httpx"
	redisadapter "github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// CloseSessionEnded closes a socket whose session was revoked or whose
// 15-minute lifetime ended; the client reconnects with a new ticket.
const CloseSessionEnded websocket.StatusCode = 4001

// Config tunes the gateway.
type Config struct {
	// MaxAge is the socket lifetime (the access-token lifetime).
	MaxAge time.Duration
	// PingTimeout closes a socket that sent no frame for this long.
	PingTimeout time.Duration
	// SendBuffer is the per-socket queue; a full queue drops the slow socket.
	SendBuffer int
	// PersistEvery writes the presence of local users to Postgres.
	PersistEvery time.Duration
}

// DefaultConfig is ADR-0023 §11/§13.
func DefaultConfig() Config {
	// PingTimeout is well above the 15 s ping: browsers run timers of a hidden
	// tab only once a minute, and a late ping must not drop the socket.
	return Config{MaxAge: 15 * time.Minute, PingTimeout: 3 * time.Minute, SendBuffer: 64, PersistEvery: time.Minute}
}

const readLimit = 16 << 10

// Gateway serves /ws and fans frames out to local sockets.
type Gateway struct {
	svc    *chat.Service
	ps     *goredis.PubSub
	logger *slog.Logger
	cfg    Config

	mu    sync.Mutex
	users map[uuid.UUID]map[*conn]struct{}
}

// New builds a Gateway over the Valkey client that carries the fan-out.
func New(svc *chat.Service, rdb *goredis.Client, logger *slog.Logger, cfg Config) *Gateway {
	def := DefaultConfig()
	if cfg.SendBuffer <= 0 {
		cfg.SendBuffer = def.SendBuffer
	}
	if cfg.PersistEvery <= 0 {
		cfg.PersistEvery = def.PersistEvery
	}
	if cfg.MaxAge <= 0 {
		cfg.MaxAge = def.MaxAge
	}
	if cfg.PingTimeout <= 0 {
		cfg.PingTimeout = def.PingTimeout
	}
	return &Gateway{
		svc: svc, ps: rdb.Subscribe(context.Background(), redisadapter.ControlChannel),
		logger: logger, cfg: cfg, users: map[uuid.UUID]map[*conn]struct{}{},
	}
}

// Run delivers Pub/Sub messages to local sockets and persists presence
// until ctx ends.
func (g *Gateway) Run(ctx context.Context) error {
	defer func() { _ = g.ps.Close() }()
	ch := g.ps.Channel()
	persist := time.NewTicker(g.cfg.PersistEvery)
	defer persist.Stop()
	for {
		select {
		case <-ctx.Done():
			g.closeAll()
			return nil
		case <-persist.C:
			if users := g.localUsers(); len(users) > 0 {
				if err := g.svc.PersistPresence(ctx, users); err != nil {
					g.logger.WarnContext(ctx, "chat: persist presence", "error", err)
				}
			}
		case m, ok := <-ch:
			if !ok {
				return nil
			}
			if m.Channel == redisadapter.ControlChannel {
				g.closeSession(m.Payload)
				continue
			}
			id, err := uuid.Parse(strings.TrimPrefix(m.Channel, redisadapter.UserChannelPrefix))
			if err == nil {
				g.deliver(id, []byte(m.Payload))
			}
		}
	}
}

func (g *Gateway) localUsers() []uuid.UUID {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := make([]uuid.UUID, 0, len(g.users))
	for u := range g.users {
		out = append(out, u)
	}
	return out
}

func (g *Gateway) deliver(user uuid.UUID, payload []byte) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for c := range g.users[user] {
		c.enqueue(payload)
	}
}

func (g *Gateway) closeSession(sid string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, conns := range g.users {
		for c := range conns {
			if c.sess.SessionID == sid {
				c.close(CloseSessionEnded, "session ended")
			}
		}
	}
}

func (g *Gateway) closeAll() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, conns := range g.users {
		for c := range conns {
			c.close(websocket.StatusGoingAway, "server shutting down")
		}
	}
}

// register adds c; the first socket of a user subscribes its channel.
func (g *Gateway) register(ctx context.Context, c *conn) error {
	g.mu.Lock()
	conns := g.users[c.sess.UserID]
	first := conns == nil
	if first {
		conns = map[*conn]struct{}{}
		g.users[c.sess.UserID] = conns
	}
	conns[c] = struct{}{}
	g.mu.Unlock()
	if !first {
		return nil
	}
	if err := g.ps.Subscribe(ctx, redisadapter.UserChannel(c.sess.UserID)); err != nil {
		// Leave no socket of this user behind (another may have joined while
		// subscribing): the next socket must be "first" again and subscribe.
		g.mu.Lock()
		for other := range g.users[c.sess.UserID] {
			if other != c {
				other.close(websocket.StatusTryAgainLater, "unavailable")
			}
		}
		delete(g.users, c.sess.UserID)
		g.mu.Unlock()
		return err
	}
	return nil
}

// presenceOf aggregates the reported status of the user's local sockets:
// online when any visible tab is open, else away (ADR-0023 §13).
func (g *Gateway) presenceOf(user uuid.UUID) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	status := domain.PresenceAway
	for c := range g.users[user] {
		if c.status != domain.PresenceAway {
			return domain.PresenceOnline
		}
	}
	return status
}

func (g *Gateway) setStatus(c *conn, status string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	c.status = status
}

// unregister removes c and reports whether it was the user's last socket.
func (g *Gateway) unregister(c *conn) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	conns := g.users[c.sess.UserID]
	delete(conns, c)
	if len(conns) > 0 {
		return false
	}
	delete(g.users, c.sess.UserID)
	if err := g.ps.Unsubscribe(context.Background(), redisadapter.UserChannel(c.sess.UserID)); err != nil {
		g.logger.Warn("chat: unsubscribe", "error", err)
	}
	return true
}

// ServeHTTP implements the /ws handshake (FR-415): the ticket is consumed
// before the upgrade, so a rejected handshake answers a JSON error.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	sess, err := g.svc.ConsumeTicket(r.Context(), r.URL.Query().Get("ticket"), origin)
	switch {
	case errors.Is(err, domain.ErrForbiddenOrigin):
		httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden, "origin not allowed")
		return
	case errors.Is(err, domain.ErrTicketInvalid):
		httpx.WriteError(w, http.StatusUnauthorized, httpx.CodeUnauthorized, "invalid or expired ticket")
		return
	case err != nil:
		g.logger.ErrorContext(r.Context(), "chat: consume ticket", "error", err)
		httpx.WriteError(w, http.StatusInternalServerError, httpx.CodeInternal, "internal server error")
		return
	}
	u, err := url.Parse(origin)
	if err != nil {
		httpx.WriteError(w, http.StatusForbidden, httpx.CodeForbidden, "origin not allowed")
		return
	}
	ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: []string{u.Host}})
	if err != nil {
		return
	}
	ws.SetReadLimit(readLimit)
	// The socket outlives the request context. At MaxAge it is closed with
	// 4001 (a context deadline would drop the connection without a close
	// frame), so the client reconnects at once with a new ticket.
	ctx, cancel := context.WithCancel(context.WithoutCancel(r.Context()))
	defer cancel()
	c := &conn{
		ws: ws, sess: sess, send: make(chan []byte, g.cfg.SendBuffer), done: make(chan struct{}),
		actor: chat.Actor{UserID: sess.UserID, Role: sess.Role, SessionID: sess.SessionID},
	}
	if err := g.register(ctx, c); err != nil {
		g.logger.ErrorContext(ctx, "chat: subscribe", "error", err)
		_ = ws.Close(websocket.StatusInternalError, "unavailable")
		return
	}
	defer func() {
		if g.unregister(c) {
			if err := g.svc.Disconnected(context.WithoutCancel(ctx), c.actor); err != nil {
				g.logger.WarnContext(ctx, "chat: presence offline", "error", err)
			}
		}
	}()
	expire := time.AfterFunc(g.cfg.MaxAge, func() { c.close(CloseSessionEnded, "session expired") })
	defer expire.Stop()
	go c.writeLoop(ctx, g.logger)
	if err := g.svc.Connected(ctx, c.actor); err != nil {
		g.logger.WarnContext(ctx, "chat: presence online", "error", err)
	}
	c.reply(chat.Frame{Type: chat.FrameConnection, Data: chat.ConnectionData{Status: "connected", UserID: sess.UserID}})
	g.readLoop(ctx, c)
	c.close(websocket.StatusNormalClosure, "")
}

// clientFrame is a client-to-server frame (contracts/websocket/v1).
type clientFrame struct {
	Type      string          `json:"type"`
	RequestID string          `json:"request_id,omitempty"`
	Data      json.RawMessage `json:"data"`
}

type messageData struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	Content        *string   `json:"content"`
	Type           string    `json:"type"`
	AttachmentKey  *string   `json:"attachment_key"`
}

type readData struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	MessageID      uuid.UUID `json:"message_id"`
}

type typingData struct {
	ConversationID uuid.UUID `json:"conversation_id"`
	IsTyping       *bool     `json:"is_typing"`
}

type pingData struct {
	Status string `json:"status"`
}

// strict decodes raw into v, rejecting unknown fields.
func strict(raw json.RawMessage, v any) bool {
	if len(raw) == 0 {
		return false
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	return d.Decode(v) == nil
}

func (g *Gateway) readLoop(ctx context.Context, c *conn) {
	for {
		rctx, cancel := context.WithTimeout(ctx, g.cfg.PingTimeout)
		typ, b, err := c.ws.Read(rctx)
		cancel()
		if err != nil {
			return
		}
		// A frame is not standing authorization: the session must still live.
		if err := g.svc.CheckSession(ctx, c.sess.SessionID); err != nil {
			c.close(CloseSessionEnded, "session ended")
			return
		}
		var f clientFrame
		if typ != websocket.MessageText || !strict(b, &f) || len(f.RequestID) > 128 {
			c.fail("", "INVALID_REQUEST", "malformed frame")
			continue
		}
		g.dispatch(ctx, c, f)
	}
}

func (g *Gateway) dispatch(ctx context.Context, c *conn, f clientFrame) {
	var err error
	switch f.Type {
	case "message":
		var d messageData
		if !strict(f.Data, &d) || d.ConversationID == uuid.Nil {
			c.fail(f.RequestID, "INVALID_REQUEST", "malformed message frame")
			return
		}
		if err = g.svc.AllowSocketSend(ctx, c.actor); err == nil {
			_, err = g.svc.SendMessage(ctx, c.actor, d.ConversationID, chat.SendInput{
				Type: d.Type, Content: d.Content, AttachmentKey: d.AttachmentKey, RequestID: f.RequestID,
			})
		}
	case "read":
		var d readData
		if !strict(f.Data, &d) || d.ConversationID == uuid.Nil || d.MessageID == uuid.Nil {
			c.fail(f.RequestID, "INVALID_REQUEST", "malformed read frame")
			return
		}
		_, err = g.svc.MarkRead(ctx, c.actor, d.ConversationID, &d.MessageID)
	case "typing":
		var d typingData
		if !strict(f.Data, &d) || d.ConversationID == uuid.Nil || d.IsTyping == nil {
			c.fail(f.RequestID, "INVALID_REQUEST", "malformed typing frame")
			return
		}
		err = g.svc.Typing(ctx, c.actor, d.ConversationID, *d.IsTyping)
	case "ping":
		var d pingData
		if !strict(f.Data, &d) {
			c.fail(f.RequestID, "INVALID_REQUEST", "malformed ping frame")
			return
		}
		if d.Status != "" && !domain.ValidPresence(d.Status) {
			c.fail(f.RequestID, "VALIDATION_FAILED", "invalid status")
			return
		}
		g.setStatus(c, d.Status)
		if err = g.svc.Heartbeat(ctx, c.actor, g.presenceOf(c.sess.UserID)); err == nil {
			c.reply(chat.Frame{Type: chat.FramePong, RequestID: f.RequestID, Data: chat.Empty{}})
		}
	default:
		c.fail(f.RequestID, "INVALID_REQUEST", "unknown frame type")
		return
	}
	if err != nil {
		code, msg := errorCode(err)
		if code == "INTERNAL_ERROR" {
			g.logger.ErrorContext(ctx, "chat: frame", "type", f.Type, "error", err)
		}
		c.fail(f.RequestID, code, msg)
	}
}

// errorCode maps a use-case error to an API.md §15 code.
func errorCode(err error) (string, string) {
	var fe *domain.FieldError
	switch {
	case errors.As(err, &fe):
		return "VALIDATION_FAILED", "invalid " + fe.Field + " (" + fe.Code + ")"
	case errors.Is(err, domain.ErrNotFound):
		return "NOT_FOUND", "conversation not found"
	case errors.Is(err, domain.ErrBlocked):
		return "INVALID_STATE", "conversation is blocked"
	case errors.Is(err, domain.ErrUploadNotFound):
		return "UPLOAD_NOT_FOUND", "upload not found"
	case errors.Is(err, domain.ErrInvalidFile):
		return "INVALID_FILE", "invalid file"
	case errors.Is(err, domain.ErrRateLimited):
		return "RATE_LIMITED", "too many messages"
	case errors.Is(err, domain.ErrRoleNotAllowed):
		return "ROLE_NOT_ALLOWED", "role not allowed"
	}
	return "INTERNAL_ERROR", "internal server error"
}

// conn is one socket: one reader (ServeHTTP) and one writer goroutine
// with a bounded queue (ADR-0013).
type conn struct {
	ws    *websocket.Conn
	sess  chat.Session
	actor chat.Actor
	send  chan []byte
	done  chan struct{}
	once  sync.Once
	// status is the last presence the socket reported (guarded by the
	// gateway mutex); "" counts as online.
	status string
}

func (c *conn) enqueue(b []byte) {
	select {
	case <-c.done:
	case c.send <- b:
	default:
		c.close(websocket.StatusPolicyViolation, "slow consumer")
	}
}

func (c *conn) reply(f chat.Frame) {
	b, err := json.Marshal(f)
	if err == nil {
		c.enqueue(b)
	}
}

func (c *conn) fail(requestID, code, msg string) {
	c.reply(chat.Frame{Type: chat.FrameError, RequestID: requestID, Data: chat.ErrorData{Code: code, Message: msg}})
}

func (c *conn) close(code websocket.StatusCode, reason string) {
	c.once.Do(func() {
		close(c.done)
		go func() { _ = c.ws.Close(code, reason) }()
	})
}

func (c *conn) writeLoop(ctx context.Context, logger *slog.Logger) {
	for {
		select {
		case <-c.done:
			return
		case <-ctx.Done():
			return
		case b := <-c.send:
			wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
			err := c.ws.Write(wctx, websocket.MessageText, b)
			cancel()
			if err != nil {
				logger.DebugContext(ctx, "chat: write frame", "error", err)
				c.close(websocket.StatusAbnormalClosure, "")
				return
			}
		}
	}
}
