// Package chattest holds in-memory fakes of the chat ports for tests.
package chattest

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Directory is a fake User/Job directory.
type Directory struct {
	mu      sync.Mutex
	users   map[uuid.UUID]chat.UserSummary
	orgs    map[uuid.UUID]chat.OrganizationSummary
	jobs    map[uuid.UUID]chat.JobSummary
	members map[uuid.UUID]chat.MemberOrganization
	// Down makes every call fail with domain.ErrUnavailable.
	Down bool
}

// NewDirectory returns an empty directory.
func NewDirectory() *Directory {
	return &Directory{
		users: map[uuid.UUID]chat.UserSummary{}, orgs: map[uuid.UUID]chat.OrganizationSummary{},
		jobs: map[uuid.UUID]chat.JobSummary{}, members: map[uuid.UUID]chat.MemberOrganization{},
	}
}

// AddUser registers a user with a role and name.
func (d *Directory) AddUser(role, name string) uuid.UUID {
	d.mu.Lock()
	defer d.mu.Unlock()
	id := uuid.Must(uuid.NewV7())
	d.users[id] = chat.UserSummary{ID: id, FullName: name, Role: role}
	return id
}

// AddEmployer registers an employer with a company organization.
func (d *Directory) AddEmployer(name, company string) (user, org uuid.UUID) {
	user = d.AddUser(domain.RoleEmployer, name)
	d.mu.Lock()
	defer d.mu.Unlock()
	org = uuid.Must(uuid.NewV7())
	d.orgs[org] = chat.OrganizationSummary{ID: org, Name: company, Type: "company"}
	d.members[user] = chat.MemberOrganization{ID: org, Type: "company"}
	return user, org
}

// AddJob registers a job of org.
func (d *Directory) AddJob(org uuid.UUID, title string) uuid.UUID {
	d.mu.Lock()
	defer d.mu.Unlock()
	id := uuid.Must(uuid.NewV7())
	d.jobs[id] = chat.JobSummary{ID: id, OrganizationID: org, Title: title, Slug: "job", Status: "active"}
	return id
}

// SetDown toggles an outage.
func (d *Directory) SetDown(down bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.Down = down
}

// Users implements chat.Directory.
func (d *Directory) Users(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]chat.UserSummary, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Down {
		return nil, domain.ErrUnavailable
	}
	return pick(d.users, ids), nil
}

// Organizations implements chat.Directory.
func (d *Directory) Organizations(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]chat.OrganizationSummary, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Down {
		return nil, domain.ErrUnavailable
	}
	return pick(d.orgs, ids), nil
}

// Jobs implements chat.Directory.
func (d *Directory) Jobs(_ context.Context, ids []uuid.UUID) (map[uuid.UUID]chat.JobSummary, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Down {
		return nil, domain.ErrUnavailable
	}
	return pick(d.jobs, ids), nil
}

// MemberOrganization implements chat.Directory.
func (d *Directory) MemberOrganization(_ context.Context, user uuid.UUID) (chat.MemberOrganization, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.Down {
		return chat.MemberOrganization{}, domain.ErrUnavailable
	}
	m, ok := d.members[user]
	if !ok {
		return chat.MemberOrganization{}, domain.ErrNotFound
	}
	return m, nil
}

func pick[T any](m map[uuid.UUID]T, ids []uuid.UUID) map[uuid.UUID]T {
	out := map[uuid.UUID]T{}
	for _, id := range ids {
		if v, ok := m[id]; ok {
			out[id] = v
		}
	}
	return out
}

// Objects is a fake object store: Put registers an uploaded object.
type Objects struct {
	mu      sync.Mutex
	objects map[string]chat.StoredObject
}

// NewObjects returns an empty store.
func NewObjects() *Objects { return &Objects{objects: map[string]chat.StoredObject{}} }

// Put simulates the browser upload of key.
func (o *Objects) Put(key, contentType string, size int64) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.objects[key] = chat.StoredObject{Size: size, ContentType: contentType}
}

// Has reports whether key exists.
func (o *Objects) Has(key string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	_, ok := o.objects[key]
	return ok
}

// attachmentKinds mirrors the allowed attachment types (ADR-0023 §9).
var attachmentKinds = map[string]bool{
	"image/jpeg": true, "image/png": true, "image/webp": true, "application/pdf": true,
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": true,
}

// PresignAttachmentPut implements chat.Objects.
func (o *Objects) PresignAttachmentPut(_ context.Context, key, contentType string, length int64) (chat.Presigned, error) {
	if !attachmentKinds[contentType] || length <= 0 || length > 5<<20 {
		return chat.Presigned{}, domain.ErrInvalidFile
	}
	return chat.Presigned{URL: "https://s3.test/" + key, Method: "PUT", Headers: map[string]string{"Content-Type": contentType},
		Expires: time.Now().Add(10 * time.Minute)}, nil
}

// ConfirmAttachment implements chat.Objects.
func (o *Objects) ConfirmAttachment(_ context.Context, key string) (chat.StoredObject, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	obj, ok := o.objects[key]
	if !ok || !attachmentKinds[obj.ContentType] || obj.Size > 5<<20 {
		return chat.StoredObject{}, domain.ErrInvalidFile
	}
	return obj, nil
}

// MoveAttachment implements chat.Objects.
func (o *Objects) MoveAttachment(_ context.Context, src, dst string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	obj, ok := o.objects[src]
	if !ok {
		return domain.ErrInvalidFile
	}
	o.objects[dst] = obj
	delete(o.objects, src)
	return nil
}

// DeleteAttachment implements chat.Objects.
func (o *Objects) DeleteAttachment(_ context.Context, key string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.objects, key)
	return nil
}

// AttachmentURL implements chat.Objects.
func (o *Objects) AttachmentURL(_ context.Context, key string) (string, error) {
	return "https://s3.test/chat/" + key, nil
}

// MediaURL implements chat.Objects.
func (o *Objects) MediaURL(_ context.Context, key string) (string, error) {
	return "https://s3.test/media/" + key, nil
}

// Bus records published frames per user.
type Bus struct {
	mu     sync.Mutex
	frames map[uuid.UUID][]chat.Frame
}

// NewBus returns an empty bus.
func NewBus() *Bus { return &Bus{frames: map[uuid.UUID][]chat.Frame{}} }

// Publish implements chat.Bus.
func (b *Bus) Publish(_ context.Context, user uuid.UUID, f chat.Frame) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.frames[user] = append(b.frames[user], f)
	return nil
}

// Frames returns the frames of type typ sent to user.
func (b *Bus) Frames(user uuid.UUID, typ string) []chat.Frame {
	b.mu.Lock()
	defer b.mu.Unlock()
	var out []chat.Frame
	for _, f := range b.frames[user] {
		if f.Type == typ {
			out = append(out, f)
		}
	}
	return out
}

// Tickets is an in-memory WebSocket ticket store with expiry by clock.
type Tickets struct {
	mu    sync.Mutex
	items map[string]ticket
	Now   func() time.Time
}

type ticket struct {
	s   chat.Session
	exp time.Time
}

// NewTickets returns an empty store using now.
func NewTickets(now func() time.Time) *Tickets { return &Tickets{items: map[string]ticket{}, Now: now} }

// Put implements chat.WSTickets.
func (t *Tickets) Put(_ context.Context, hash string, s chat.Session, ttl time.Duration) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.items[hash] = ticket{s: s, exp: t.Now().Add(ttl)}
	return nil
}

// Take implements chat.WSTickets.
func (t *Tickets) Take(_ context.Context, hash string) (chat.Session, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	it, ok := t.items[hash]
	delete(t.items, hash)
	if !ok || !t.Now().Before(it.exp) {
		return chat.Session{}, domain.ErrTicketInvalid
	}
	return it.s, nil
}

// Revocations is an in-memory set of revoked sids.
type Revocations struct {
	mu   sync.Mutex
	sids map[string]bool
}

// NewRevocations returns an empty set.
func NewRevocations() *Revocations { return &Revocations{sids: map[string]bool{}} }

// Revoke marks sid.
func (r *Revocations) Revoke(sid string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sids[sid] = true
}

// IsRevoked implements chat.Revocations.
func (r *Revocations) IsRevoked(_ context.Context, sid string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sids[sid], nil
}

// Presence is an in-memory live presence (TTL ignored; Delete expires).
type Presence struct {
	mu     sync.Mutex
	status map[uuid.UUID]string
}

// NewPresence returns an empty presence.
func NewPresence() *Presence { return &Presence{status: map[uuid.UUID]string{}} }

// Set implements chat.LivePresence.
func (p *Presence) Set(_ context.Context, user uuid.UUID, status string, _ time.Duration) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.status[user] = status
	return nil
}

// Get implements chat.LivePresence.
func (p *Presence) Get(_ context.Context, users []uuid.UUID) (map[uuid.UUID]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return pick(p.status, users), nil
}

// Delete implements chat.LivePresence.
func (p *Presence) Delete(_ context.Context, user uuid.UUID) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.status, user)
	return nil
}

// Limiter counts calls per name and user; it never resets.
type Limiter struct {
	mu     sync.Mutex
	counts map[string]int
}

// NewLimiter returns a fresh limiter.
func NewLimiter() *Limiter { return &Limiter{counts: map[string]int{}} }

// Allow implements chat.Limiter.
func (l *Limiter) Allow(_ context.Context, name string, user uuid.UUID, limit int, window time.Duration) (time.Duration, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	k := strings.Join([]string{name, user.String()}, ":")
	l.counts[k]++
	if l.counts[k] > limit {
		return window, domain.ErrRateLimited
	}
	return 0, nil
}
