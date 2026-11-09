// Package organizationtest holds in-memory fakes of the organization app
// ports that are not the database: object storage, upload tickets and the
// invitation mailer.
package organizationtest

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// Objects is an in-memory organization.ObjectStore. Put stores what a
// browser would upload; Confirm accepts an object whose bytes start with
// the magic number of an image.
type Objects struct {
	mu      sync.Mutex
	objects map[string][]byte
}

// NewObjects creates an empty store.
func NewObjects() *Objects { return &Objects{objects: map[string][]byte{}} }

// Put stores an object as if the browser had uploaded it.
func (o *Objects) Put(key string, data []byte) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.objects[key] = data
}

// Has reports whether key exists.
func (o *Objects) Has(key string) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	_, ok := o.objects[key]
	return ok
}

// PresignPut implements organization.ObjectStore.
func (o *Objects) PresignPut(_ context.Context, kind organization.UploadKind, key, contentType string, length int64) (organization.Presigned, error) {
	spec := organization.UploadSpecs[kind]
	if length <= 0 || length > spec.MaxBytes || !spec.AllowsMIME(contentType) {
		return organization.Presigned{}, domain.ErrInvalidFile
	}
	return organization.Presigned{
		URL: "https://s3.test/" + spec.Bucket + "/" + key, Method: "PUT",
		Headers: map[string]string{"Content-Type": contentType}, Expires: time.Now().Add(10 * time.Minute),
	}, nil
}

// Confirm implements organization.ObjectStore.
func (o *Objects) Confirm(_ context.Context, kind organization.UploadKind, key string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.objects[key]
	if !ok || int64(len(b)) > organization.UploadSpecs[kind].MaxBytes {
		return domain.ErrInvalidFile
	}
	s := string(b)
	if strings.HasPrefix(s, "\x89PNG") || strings.HasPrefix(s, "\xff\xd8\xff") || (len(s) > 12 && s[:4] == "RIFF" && s[8:12] == "WEBP") {
		return nil
	}
	return domain.ErrInvalidFile
}

// Promote implements organization.ObjectStore.
func (o *Objects) Promote(_ context.Context, _ organization.UploadKind, staging, final string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.objects[staging]
	if !ok {
		return domain.ErrNotFound
	}
	o.objects[final] = b
	delete(o.objects, staging)
	return nil
}

// PresignGet implements organization.ObjectStore.
func (o *Objects) PresignGet(_ context.Context, kind organization.UploadKind, key string) (organization.Presigned, error) {
	return organization.Presigned{
		URL: "https://s3.test/" + organization.UploadSpecs[kind].Bucket + "/" + key + "?sig", Method: "GET",
		Expires: time.Now().Add(5 * time.Minute),
	}, nil
}

// Delete implements organization.ObjectStore.
func (o *Objects) Delete(_ context.Context, _ organization.UploadKind, key string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.objects, key)
	return nil
}

// Tickets is an in-memory organization.TicketStore (TTL is ignored).
type Tickets struct {
	mu sync.Mutex
	m  map[string]organization.Ticket
}

// NewTickets creates an empty ticket store.
func NewTickets() *Tickets { return &Tickets{m: map[string]organization.Ticket{}} }

// Put implements organization.TicketStore.
func (s *Tickets) Put(_ context.Context, t organization.Ticket, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[t.UserID.String()+":"+t.Key] = t
	return nil
}

// Peek implements organization.TicketStore.
func (s *Tickets) Peek(_ context.Context, userID uuid.UUID, key string) (organization.Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.m[userID.String()+":"+key]
	if !ok {
		return organization.Ticket{}, domain.ErrUploadNotFound
	}
	return t, nil
}

// Take implements organization.TicketStore.
func (s *Tickets) Take(_ context.Context, userID uuid.UUID, key string) (organization.Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := userID.String() + ":" + key
	t, ok := s.m[k]
	if !ok {
		return organization.Ticket{}, domain.ErrUploadNotFound
	}
	delete(s.m, k)
	return t, nil
}

// ErrMailDown is what Mailer returns for a call made to fail.
var ErrMailDown = errors.New("mail down")

// Mailer records invitation emails; FailNext makes the next calls fail.
type Mailer struct {
	mu    sync.Mutex
	sent  []organization.Invite
	calls int
	fail  int
}

// SendInvite implements organization.Mailer.
func (m *Mailer) SendInvite(_ context.Context, i organization.Invite) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.calls++
	if m.fail > 0 {
		m.fail--
		return ErrMailDown
	}
	m.sent = append(m.sent, i)
	return nil
}

// FailNext makes the next n sends fail.
func (m *Mailer) FailNext(n int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.fail = n
}

// Calls is the number of send attempts.
func (m *Mailer) Calls() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.calls
}

// Last is the last email delivered.
func (m *Mailer) Last() organization.Invite {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.sent) == 0 {
		return organization.Invite{}
	}
	return m.sent[len(m.sent)-1]
}
