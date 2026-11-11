//go:build integration

package chat_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/eventschema"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat/chattest"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/config"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/chat/migrations"
)

const origin = "https://findme.test"

type env struct {
	pool     *pgxpool.Pool
	svc      *chat.Service
	dir      *chattest.Directory
	objects  *chattest.Objects
	bus      *chattest.Bus
	presence *chattest.Presence
	revoked  *chattest.Revocations
	mu       sync.Mutex
	now      time.Time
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
	e := &env{pool: pool, dir: chattest.NewDirectory(), objects: chattest.NewObjects(), bus: chattest.NewBus(),
		presence: chattest.NewPresence(), revoked: chattest.NewRevocations(), now: time.Now().UTC().Truncate(time.Microsecond)}
	cfg := chat.DefaultConfig()
	cfg.AllowedOrigins = []string{origin}
	e.svc = chat.New(cfg, chat.Deps{
		Store: postgres.NewStore(pool), Directory: e.dir, Objects: e.objects,
		Uploads: uploadticket.NewMemory[chat.UploadTicket](domain.ErrUploadNotFound),
		Tickets: chattest.NewTickets(e.clock), Revocations: e.revoked, Presence: e.presence,
		Bus: e.bus, Limiter: chattest.NewLimiter(), Clock: e.clock,
	})
	return e
}

func (e *env) clock() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.now
}

func (e *env) advance(d time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.now = e.now.Add(d)
}

func seeker(id uuid.UUID) chat.Actor {
	return chat.Actor{UserID: id, Role: domain.RoleSeeker, SessionID: uuid.NewString()}
}

func employer(id uuid.UUID) chat.Actor {
	return chat.Actor{UserID: id, Role: domain.RoleEmployer, SessionID: uuid.NewString()}
}

func ptr[T any](v T) *T { return &v }

// pair creates an employer with a company, a seeker and their conversation.
func (e *env) pair(t *testing.T) (chat.Actor, chat.Actor, chat.ConversationView) {
	t.Helper()
	emp, _ := e.dir.AddEmployer("HR Budi", "PT Maju")
	sk := e.dir.AddUser(domain.RoleSeeker, "Sari")
	c, created, err := e.svc.CreateConversation(context.Background(), employer(emp), chat.CreateInput{RecipientID: sk})
	if err != nil || !created {
		t.Fatalf("create: %v created=%v", err, created)
	}
	return employer(emp), seeker(sk), c
}

func fieldCode(err error, field string) string {
	var fe *domain.FieldError
	if errors.As(err, &fe) && fe.Field == field {
		return fe.Code
	}
	return ""
}

func TestTC_CHAT_403_CreateConversationRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, org := e.dir.AddEmployer("HR", "PT Satu")
	sk := e.dir.AddUser(domain.RoleSeeker, "Sari")
	other := e.dir.AddUser(domain.RoleSeeker, "Andi")
	job := e.dir.AddJob(org, "Frontend Intern")
	_, otherOrg := e.dir.AddEmployer("HR2", "PT Dua")
	foreignJob := e.dir.AddJob(otherOrg, "Backend")

	c, created, err := e.svc.CreateConversation(ctx, employer(emp), chat.CreateInput{RecipientID: sk, JobID: &job, InitialMessage: ptr("Halo Sari")})
	if err != nil || !created {
		t.Fatalf("create: %v created=%v", err, created)
	}
	if c.Job == nil || c.Job.Title == nil || *c.Job.Title != "Frontend Intern" || c.Seeker.ID != sk || c.Employer.ID != emp {
		t.Fatalf("view = %+v", c)
	}
	if c.Employer.Organization == nil || c.Employer.Organization.Name == nil || *c.Employer.Organization.Name != "PT Satu" {
		t.Fatalf("organization = %+v", c.Employer.Organization)
	}
	if c.Last == nil || c.Last.Content != "Halo Sari" {
		t.Fatalf("last = %+v", c.Last)
	}
	// Same pair and job: the existing conversation, from either side.
	again, created, err := e.svc.CreateConversation(ctx, seeker(sk), chat.CreateInput{RecipientID: emp, JobID: &job})
	if err != nil || created || again.ID != c.ID {
		t.Fatalf("again: %v created=%v id=%v", err, created, again.ID)
	}
	// Without a job context it is another conversation.
	if _, created, err := e.svc.CreateConversation(ctx, employer(emp), chat.CreateInput{RecipientID: sk}); err != nil || !created {
		t.Fatalf("no-job: %v created=%v", err, created)
	}
	// Seeker to seeker, oneself and unknown users are invalid recipients.
	for _, tc := range []struct {
		a chat.Actor
		r uuid.UUID
	}{{seeker(sk), other}, {seeker(sk), sk}, {employer(emp), uuid.Must(uuid.NewV7())}} {
		if _, _, err := e.svc.CreateConversation(ctx, tc.a, chat.CreateInput{RecipientID: tc.r}); fieldCode(err, "recipient_id") != "invalid_recipient" {
			t.Fatalf("recipient %v: err = %v", tc.r, err)
		}
	}
	// A job of another organization is not found.
	if _, _, err := e.svc.CreateConversation(ctx, employer(emp), chat.CreateInput{RecipientID: other, JobID: &foreignJob}); fieldCode(err, "job_id") != "not_found" {
		t.Fatalf("foreign job: err = %v", err)
	}
	// Admin and campus cannot chat.
	for _, role := range []string{"admin", "campus"} {
		a := chat.Actor{UserID: uuid.Must(uuid.NewV7()), Role: role}
		if _, _, err := e.svc.CreateConversation(ctx, a, chat.CreateInput{RecipientID: sk}); !errors.Is(err, domain.ErrRoleNotAllowed) {
			t.Fatalf("%s: err = %v", role, err)
		}
	}
	// An employer without a company cannot start one.
	lone := e.dir.AddUser(domain.RoleEmployer, "Lone")
	if _, _, err := e.svc.CreateConversation(ctx, employer(lone), chat.CreateInput{RecipientID: sk}); !errors.Is(err, domain.ErrOrganizationNotFound) {
		t.Fatalf("lone employer: err = %v", err)
	}
	// User down: creating needs the directory.
	e.dir.SetDown(true)
	if _, _, err := e.svc.CreateConversation(ctx, employer(emp), chat.CreateInput{RecipientID: other}); !errors.Is(err, domain.ErrUnavailable) {
		t.Fatalf("down: err = %v", err)
	}
}

func TestTC_CHAT_402_ListConversations(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	if _, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("Halo")}); err != nil {
		t.Fatal(err)
	}
	e.advance(time.Second)
	if _, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("Apa kabar?")}); err != nil {
		t.Fatal(err)
	}
	if err := e.presence.Set(ctx, emp.UserID, domain.PresenceOnline, time.Minute); err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.ListConversations(ctx, sk, chat.ListInput{})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 {
		t.Fatalf("items = %d", len(page.Items))
	}
	got := page.Items[0]
	if got.Unread != 2 || got.Last == nil || got.Last.Content != "Apa kabar?" || got.Employer.Presence != domain.PresenceOnline || got.Seeker.Presence != domain.PresenceOffline {
		t.Fatalf("item = %+v last=%+v", got, got.Last)
	}
	if got.Seeker.FullName == nil || *got.Seeker.FullName != "Sari" {
		t.Fatalf("seeker name = %v", got.Seeker.FullName)
	}
	// The sender has nothing unread.
	mine, err := e.svc.ListConversations(ctx, emp, chat.ListInput{})
	if err != nil || len(mine.Items) != 1 || mine.Items[0].Unread != 0 {
		t.Fatalf("employer list = %+v, %v", mine, err)
	}
	// A stranger sees nothing and cannot open it.
	stranger := seeker(e.dir.AddUser(domain.RoleSeeker, "X"))
	if p, err := e.svc.ListConversations(ctx, stranger, chat.ListInput{}); err != nil || len(p.Items) != 0 {
		t.Fatalf("stranger list = %+v, %v", p, err)
	}
	if _, err := e.svc.GetConversation(ctx, stranger, c.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("stranger get: %v", err)
	}
	// Directory down: reads still work with null names.
	e.dir.SetDown(true)
	p, err := e.svc.ListConversations(ctx, sk, chat.ListInput{})
	if err != nil || len(p.Items) != 1 || p.Items[0].Seeker.FullName != nil {
		t.Fatalf("down list = %+v, %v", p, err)
	}
}

func TestTC_CHAT_402_ListPagesByCursor(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, _ := e.dir.AddEmployer("HR", "PT")
	var ids []uuid.UUID
	for range 5 {
		sk := e.dir.AddUser(domain.RoleSeeker, "S")
		c, _, err := e.svc.CreateConversation(ctx, employer(emp), chat.CreateInput{RecipientID: sk, InitialMessage: ptr("hai")})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, c.ID)
		e.advance(time.Second)
	}
	seen := map[uuid.UUID]bool{}
	cursor := ""
	for {
		p, err := e.svc.ListConversations(ctx, employer(emp), chat.ListInput{Cursor: cursor, Limit: 2})
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range p.Items {
			if seen[c.ID] {
				t.Fatalf("duplicate %v", c.ID)
			}
			seen[c.ID] = true
		}
		if p.Next == nil {
			break
		}
		cursor = *p.Next
	}
	if len(seen) != 5 {
		t.Fatalf("seen %d", len(seen))
	}
	first, _ := e.svc.ListConversations(ctx, employer(emp), chat.ListInput{Limit: 1})
	if first.Items[0].ID != ids[4] {
		t.Fatal("newest activity must come first")
	}
	if _, err := e.svc.ListConversations(ctx, employer(emp), chat.ListInput{Cursor: "garbage"}); fieldCode(err, "cursor") == "" {
		t.Fatalf("bad cursor: %v", err)
	}
}

func TestTC_CHAT_404_SendMessageRules(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	m, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("  Halo  "), RequestID: "r1"})
	if err != nil {
		t.Fatal(err)
	}
	if m.Content != "Halo" || m.SenderID != sk.UserID || m.Type != domain.TypeText {
		t.Fatalf("message = %+v", m)
	}
	// Both participants get the frame; the sender's carries request_id.
	if f := e.bus.Frames(emp.UserID, "message"); len(f) != 1 || f[0].RequestID != "" {
		t.Fatalf("recipient frames = %+v", f)
	}
	if f := e.bus.Frames(sk.UserID, "message"); len(f) != 1 || f[0].RequestID != "r1" {
		t.Fatalf("sender frames = %+v", f)
	}
	for _, bad := range []string{"   ", string(make([]rune, 0)), "a\x00b"} {
		if _, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr(bad)}); fieldCode(err, "content") == "" {
			t.Fatalf("content %q: %v", bad, err)
		}
	}
	long := make([]rune, 2001)
	for i := range long {
		long[i] = 'x'
	}
	if _, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr(string(long))}); fieldCode(err, "content") != "too_long" {
		t.Fatalf("long: %v", err)
	}
	if _, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr(string(long[:2000]))}); err != nil {
		t.Fatalf("2000 chars: %v", err)
	}
	// A non-member cannot send, read or type.
	stranger := seeker(e.dir.AddUser(domain.RoleSeeker, "X"))
	if _, err := e.svc.SendMessage(ctx, stranger, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("hi")}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("stranger send: %v", err)
	}
	if _, err := e.svc.ListMessages(ctx, stranger, c.ID, "", 50); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("stranger read: %v", err)
	}
	if err := e.svc.Typing(ctx, stranger, c.ID, true); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("stranger typing: %v", err)
	}
}

func TestTC_CHAT_404_FileMessage(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	up, err := e.svc.CreateAttachmentUpload(ctx, sk, c.ID, chat.UploadInput{ContentType: "application/pdf", Length: 1000, FileName: "cv.pdf"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CreateAttachmentUpload(ctx, sk, c.ID, chat.UploadInput{ContentType: "application/zip", Length: 10, FileName: "x.zip"}); !errors.Is(err, domain.ErrInvalidFile) {
		t.Fatalf("zip: %v", err)
	}
	// Not uploaded yet: invalid file. Another user's key: not found.
	if _, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeFile, AttachmentKey: &up.ObjectKey}); !errors.Is(err, domain.ErrUploadNotFound) {
		t.Fatalf("foreign key: %v", err)
	}
	e.objects.Put(up.ObjectKey, "application/pdf", 1000)
	m, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeFile, AttachmentKey: &up.ObjectKey})
	if err != nil {
		t.Fatal(err)
	}
	if m.Attachment == nil || m.Attachment.FileName != "cv.pdf" || m.Attachment.FileSize != 1000 || m.AttachmentURL == nil || m.Content != "cv.pdf" {
		t.Fatalf("file message = %+v", m)
	}
	if e.objects.Has(up.ObjectKey) {
		t.Fatal("staging object must be moved")
	}
	// The ticket is single use.
	if _, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeFile, AttachmentKey: &up.ObjectKey}); !errors.Is(err, domain.ErrUploadNotFound) {
		t.Fatalf("reuse: %v", err)
	}
	if _, err := e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeFile}); fieldCode(err, "attachment_key") != "required" {
		t.Fatalf("missing key: %v", err)
	}
}

func TestTC_CHAT_405_RestFallbackIsDurable(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	sent, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("via REST")})
	if err != nil {
		t.Fatal(err)
	}
	page, err := e.svc.ListMessages(ctx, sk, c.ID, "", 50)
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != sent.ID {
		t.Fatalf("history = %+v, %v", page, err)
	}
}

func TestTC_CHAT_406_MessagesOrderedWithCursor(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	var sent []uuid.UUID
	for i := range 7 {
		a := emp
		if i%2 == 1 {
			a = sk
		}
		m, err := e.svc.SendMessage(ctx, a, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("m")})
		if err != nil {
			t.Fatal(err)
		}
		sent = append(sent, m.ID)
	}
	var got []uuid.UUID
	cursor := ""
	for {
		p, err := e.svc.ListMessages(ctx, sk, c.ID, cursor, 3)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range p.Items {
			got = append(got, m.ID)
		}
		if p.Next == nil {
			break
		}
		cursor = *p.Next
	}
	if len(got) != 7 {
		t.Fatalf("got %d", len(got))
	}
	for i := range got {
		if got[i] != sent[len(sent)-1-i] {
			t.Fatalf("order at %d", i)
		}
	}
}

func TestTC_CHAT_407_408_MarkReadAndReceipt(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	first, _ := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("1")})
	e.advance(time.Second)
	second, _ := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("2")})
	_, _ = e.svc.SendMessage(ctx, sk, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("mine")})

	r, err := e.svc.MarkRead(ctx, sk, c.ID, &first.ID)
	if err != nil || r.Updated != 1 {
		t.Fatalf("read first: %+v, %v", r, err)
	}
	r, err = e.svc.MarkRead(ctx, sk, c.ID, nil)
	if err != nil || r.Updated != 1 {
		t.Fatalf("read rest: %+v, %v", r, err)
	}
	// Idempotent.
	if r, err := e.svc.MarkRead(ctx, sk, c.ID, nil); err != nil || r.Updated != 0 {
		t.Fatalf("again: %+v, %v", r, err)
	}
	receipts := e.bus.Frames(emp.UserID, "read_receipt")
	if len(receipts) != 2 {
		t.Fatalf("receipts = %d", len(receipts))
	}
	b, _ := json.Marshal(receipts[1].Data)
	var rr struct {
		MessageID uuid.UUID `json:"message_id"`
		ReadBy    uuid.UUID `json:"read_by"`
	}
	_ = json.Unmarshal(b, &rr)
	if rr.MessageID != second.ID || rr.ReadBy != sk.UserID {
		t.Fatalf("receipt = %s", b)
	}
	page, _ := e.svc.ListMessages(ctx, emp, c.ID, "", 50)
	for _, m := range page.Items {
		if m.SenderID == emp.UserID && m.ReadAt == nil {
			t.Fatalf("message %v unread", m.ID)
		}
		if m.SenderID == sk.UserID && m.ReadAt != nil {
			t.Fatal("own messages are not marked by the reader")
		}
	}
	foreign := uuid.Must(uuid.NewV7())
	if _, err := e.svc.MarkRead(ctx, sk, c.ID, &foreign); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown message: %v", err)
	}
}

func TestTC_CHAT_409_414_Presence(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, _ := e.pair(t)
	if err := e.svc.Connected(ctx, sk); err != nil {
		t.Fatal(err)
	}
	p, err := e.svc.Presence(ctx, emp, sk.UserID)
	if err != nil || p.Status != domain.PresenceOnline {
		t.Fatalf("online: %+v, %v", p, err)
	}
	if f := e.bus.Frames(emp.UserID, "presence"); len(f) != 1 {
		t.Fatalf("partner presence frames = %d", len(f))
	}
	if err := e.svc.Heartbeat(ctx, sk, domain.PresenceAway); err != nil {
		t.Fatal(err)
	}
	if p, _ := e.svc.Presence(ctx, emp, sk.UserID); p.Status != domain.PresenceAway {
		t.Fatalf("away: %+v", p)
	}
	if err := e.svc.Heartbeat(ctx, sk, "offline"); fieldCode(err, "status") == "" {
		t.Fatalf("bad status: %v", err)
	}
	e.advance(time.Minute)
	if err := e.svc.Disconnected(ctx, sk); err != nil {
		t.Fatal(err)
	}
	p, err = e.svc.Presence(ctx, emp, sk.UserID)
	if err != nil || p.Status != domain.PresenceOffline || p.LastSeen == nil || !p.LastSeen.Equal(e.clock()) {
		t.Fatalf("offline: %+v, %v", p, err)
	}
	// Self is allowed; a stranger is not.
	if _, err := e.svc.Presence(ctx, sk, sk.UserID); err != nil {
		t.Fatalf("self: %v", err)
	}
	stranger := seeker(e.dir.AddUser(domain.RoleSeeker, "X"))
	if _, err := e.svc.Presence(ctx, stranger, sk.UserID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("stranger: %v", err)
	}
}

func TestTC_CHAT_410_Typing(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	if err := e.svc.Typing(ctx, sk, c.ID, true); err != nil {
		t.Fatal(err)
	}
	if f := e.bus.Frames(emp.UserID, "typing"); len(f) != 1 {
		t.Fatalf("typing to employer = %d", len(f))
	}
	if f := e.bus.Frames(sk.UserID, "typing"); len(f) != 0 {
		t.Fatal("typing must not echo to the typist")
	}
}

func TestTC_CHAT_411_Archive(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	got, err := e.svc.Archive(ctx, sk, c.ID)
	if err != nil || got.Status != domain.StatusArchived {
		t.Fatalf("archive: %+v, %v", got, err)
	}
	if again, err := e.svc.Archive(ctx, sk, c.ID); err != nil || again.Status != domain.StatusArchived {
		t.Fatalf("idempotent: %v", err)
	}
	if p, _ := e.svc.ListConversations(ctx, sk, chat.ListInput{}); len(p.Items) != 0 {
		t.Fatal("active list must hide archived")
	}
	if p, _ := e.svc.ListConversations(ctx, sk, chat.ListInput{Status: domain.StatusArchived}); len(p.Items) != 1 {
		t.Fatal("archived list")
	}
	if _, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("back")}); err != nil {
		t.Fatal(err)
	}
	if got, _ := e.svc.GetConversation(ctx, sk, c.ID); got.Status != domain.StatusActive {
		t.Fatalf("a new message reactivates: %s", got.Status)
	}
}

func TestTC_CHAT_412_BlockRejectsSends(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	got, err := e.svc.Block(ctx, sk, c.ID)
	if err != nil || got.Status != domain.StatusBlocked {
		t.Fatalf("block: %+v, %v", got, err)
	}
	for _, a := range []chat.Actor{emp, sk} {
		if _, err := e.svc.SendMessage(ctx, a, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("x")}); !errors.Is(err, domain.ErrBlocked) {
			t.Fatalf("send after block: %v", err)
		}
		if err := e.svc.Typing(ctx, a, c.ID, true); !errors.Is(err, domain.ErrBlocked) {
			t.Fatalf("typing after block: %v", err)
		}
	}
	if _, err := e.svc.Archive(ctx, emp, c.ID); !errors.Is(err, domain.ErrBlocked) {
		t.Fatalf("archive blocked: %v", err)
	}
	if _, _, err := e.svc.CreateConversation(ctx, emp, chat.CreateInput{RecipientID: sk.UserID, InitialMessage: ptr("again")}); !errors.Is(err, domain.ErrBlocked) {
		t.Fatalf("create into blocked: %v", err)
	}
	// History stays readable.
	if _, err := e.svc.ListMessages(ctx, emp, c.ID, "", 10); err != nil {
		t.Fatal(err)
	}
}

func TestTC_CHAT_413_UnreadSweep(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	_, _ = e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("1")})
	_, _ = e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("2")})
	e.advance(59 * time.Minute)
	if n, err := e.svc.SweepUnread(ctx); err != nil || n != 0 {
		t.Fatalf("before an hour: %d, %v", n, err)
	}
	e.advance(2 * time.Minute)
	if n, err := e.svc.SweepUnread(ctx); err != nil || n != 1 {
		t.Fatalf("after an hour: %d, %v", n, err)
	}
	if n, _ := e.svc.SweepUnread(ctx); n != 0 {
		t.Fatal("a burst is notified once")
	}
	var payload []byte
	if err := e.pool.QueryRow(ctx, `SELECT payload FROM chat.outbox_events WHERE subject = 'findme.message.unread.v1'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var ev struct {
		Data struct {
			RecipientID uuid.UUID `json:"recipient_id"`
			SenderID    uuid.UUID `json:"sender_id"`
			SenderName  *string   `json:"sender_name"`
		} `json:"data"`
	}
	_ = json.Unmarshal(payload, &ev)
	if ev.Data.RecipientID != sk.UserID || ev.Data.SenderID != emp.UserID || ev.Data.SenderName == nil {
		t.Fatalf("event = %s", payload)
	}
	// A read message is never notified.
	_, _ = e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("3")})
	_, _ = e.svc.MarkRead(ctx, sk, c.ID, nil)
	e.advance(2 * time.Hour)
	if n, _ := e.svc.SweepUnread(ctx); n != 0 {
		t.Fatalf("read messages notified: %d", n)
	}
}

func TestTC_CHAT_415_Tickets(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	_, sk, _ := e.pair(t)
	if _, err := e.svc.IssueTicket(ctx, sk, "https://evil.test"); !errors.Is(err, domain.ErrForbiddenOrigin) {
		t.Fatalf("bad origin: %v", err)
	}
	if _, err := e.svc.IssueTicket(ctx, chat.Actor{UserID: sk.UserID, Role: "admin"}, origin); !errors.Is(err, domain.ErrRoleNotAllowed) {
		t.Fatalf("admin: %v", err)
	}
	tk, err := e.svc.IssueTicket(ctx, sk, origin+"/")
	if err != nil || len(tk) < 40 {
		t.Fatalf("issue: %q, %v", tk, err)
	}
	// Wrong origin at the handshake.
	if _, err := e.svc.ConsumeTicket(ctx, tk, "https://other.test"); !errors.Is(err, domain.ErrForbiddenOrigin) {
		t.Fatalf("origin mismatch: %v", err)
	}
	// The failed handshake consumed it: reuse is rejected.
	if _, err := e.svc.ConsumeTicket(ctx, tk, origin); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("reuse: %v", err)
	}
	tk, _ = e.svc.IssueTicket(ctx, sk, origin)
	s, err := e.svc.ConsumeTicket(ctx, tk, origin)
	if err != nil || s.UserID != sk.UserID || s.SessionID != sk.SessionID {
		t.Fatalf("consume: %+v, %v", s, err)
	}
	if _, err := e.svc.ConsumeTicket(ctx, tk, origin); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("second use: %v", err)
	}
	// Expired after 30 s.
	tk, _ = e.svc.IssueTicket(ctx, sk, origin)
	e.advance(31 * time.Second)
	if _, err := e.svc.ConsumeTicket(ctx, tk, origin); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("expired: %v", err)
	}
	// A revoked session cannot connect, nor send frames.
	tk, _ = e.svc.IssueTicket(ctx, sk, origin)
	e.revoked.Revoke(sk.SessionID)
	if _, err := e.svc.ConsumeTicket(ctx, tk, origin); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("revoked: %v", err)
	}
	if err := e.svc.CheckSession(ctx, sk.SessionID); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("check session: %v", err)
	}
	if _, err := e.svc.ConsumeTicket(ctx, "", origin); !errors.Is(err, domain.ErrTicketInvalid) {
		t.Fatalf("empty: %v", err)
	}
}

func TestUserDeletedErasesConversations(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	_, _ = e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("x")})
	store := postgres.NewStore(e.pool)
	if err := store.InTx(ctx, func(ctx context.Context, tx chat.Tx) error { return e.svc.OnUserDeleted(ctx, tx, sk.UserID) }); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.GetConversation(ctx, emp, c.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("after erasure: %v", err)
	}
}

// TC-CHAT-413: messages sent minutes apart while the recipient reads none
// give one email until the recipient reads; the event matches its schema.
func TestTC_CHAT_413_OneEmailPerBurst(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	emp, sk, c := e.pair(t)
	for range 3 {
		if _, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("ping")}); err != nil {
			t.Fatal(err)
		}
		e.advance(5 * time.Minute)
	}
	// Sweep every minute for 70 minutes: every message becomes due.
	total := 0
	for range 70 {
		e.advance(time.Minute)
		n, err := e.svc.SweepUnread(ctx)
		if err != nil {
			t.Fatal(err)
		}
		total += n
	}
	if total != 1 {
		t.Fatalf("emails for one burst = %d, want 1", total)
	}
	var payload []byte
	if err := e.pool.QueryRow(ctx, `SELECT payload FROM chat.outbox_events WHERE subject = 'findme.message.unread.v1'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	eventschema.RequireValidEvent(t, payload)
	// After reading, a new unread message is a new burst.
	if _, err := e.svc.MarkRead(ctx, sk, c.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SendMessage(ctx, emp, c.ID, chat.SendInput{Type: domain.TypeText, Content: ptr("lagi")}); err != nil {
		t.Fatal(err)
	}
	e.advance(61 * time.Minute)
	if n, _ := e.svc.SweepUnread(ctx); n != 1 {
		t.Fatalf("new burst = %d, want 1", n)
	}
}
