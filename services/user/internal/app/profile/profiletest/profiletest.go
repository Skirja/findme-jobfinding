// Package profiletest holds in-memory fakes of the profile app ports that
// are not the database: object storage, upload tickets and the resume
// parser.
package profiletest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/Skirja/findme-jobfinding/services/user/internal/app/profile"
	"github.com/Skirja/findme-jobfinding/services/user/internal/domain"
)

// Objects is an in-memory profile.ObjectStore. Put stores what a browser
// would upload; Confirm accepts an object whose bytes start with the magic
// number of an allowed kind.
type Objects struct {
	mu      sync.Mutex
	objects map[string][]byte
	// Deleted lists the keys removed through Delete.
	Deleted []string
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

// PresignPut implements profile.ObjectStore.
func (o *Objects) PresignPut(_ context.Context, kind profile.UploadKind, key, contentType string, length int64) (profile.Presigned, error) {
	spec := profile.UploadSpecs[kind]
	if length <= 0 || length > spec.MaxBytes || !spec.AllowsMIME(contentType) {
		return profile.Presigned{}, domain.ErrInvalidFile
	}
	return profile.Presigned{
		URL: "https://s3.test/" + spec.Bucket + "/" + key, Method: "PUT",
		Headers: map[string]string{"Content-Type": contentType}, Expires: time.Now().Add(10 * time.Minute),
	}, nil
}

// Confirm implements profile.ObjectStore.
func (o *Objects) Confirm(_ context.Context, kind profile.UploadKind, key string) (profile.Object, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.objects[key]
	if !ok {
		return profile.Object{}, domain.ErrInvalidFile
	}
	spec := profile.UploadSpecs[kind]
	if int64(len(b)) > spec.MaxBytes {
		return profile.Object{}, domain.ErrInvalidFile
	}
	ext := sniff(b)
	for _, e := range spec.Extensions {
		if e == ext {
			sum := sha256.Sum256(b)
			return profile.Object{Size: int64(len(b)), Ext: ext, SHA256: hex.EncodeToString(sum[:])}, nil
		}
	}
	return profile.Object{}, domain.ErrInvalidFile
}

func sniff(b []byte) string {
	s := string(b)
	switch {
	case strings.HasPrefix(s, "%PDF-"):
		return domain.FilePDF
	case strings.HasPrefix(s, "PK\x03\x04"):
		return domain.FileDOCX
	case strings.HasPrefix(s, "\x89PNG"):
		return "png"
	case strings.HasPrefix(s, "\xff\xd8\xff"):
		return "jpg"
	case len(s) > 8 && s[4:8] == "ftyp":
		return "mp4"
	case strings.HasPrefix(s, "\x1a\x45\xdf\xa3"):
		return "webm"
	}
	return ""
}

// Get implements profile.ObjectStore.
func (o *Objects) Get(_ context.Context, _ profile.UploadKind, key string) ([]byte, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	b, ok := o.objects[key]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return b, nil
}

// PresignGet implements profile.ObjectStore.
func (o *Objects) PresignGet(_ context.Context, kind profile.UploadKind, key string) (profile.Presigned, error) {
	return profile.Presigned{
		URL: "https://s3.test/" + profile.UploadSpecs[kind].Bucket + "/" + key + "?sig", Method: "GET",
		Expires: time.Now().Add(5 * time.Minute),
	}, nil
}

// Delete implements profile.ObjectStore.
func (o *Objects) Delete(_ context.Context, _ profile.UploadKind, key string) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	delete(o.objects, key)
	o.Deleted = append(o.Deleted, key)
	return nil
}

// Tickets is an in-memory profile.TicketStore (TTL is ignored).
type Tickets struct {
	mu sync.Mutex
	m  map[string]profile.Ticket
}

// NewTickets creates an empty ticket store.
func NewTickets() *Tickets { return &Tickets{m: map[string]profile.Ticket{}} }

// Put implements profile.TicketStore.
func (s *Tickets) Put(_ context.Context, t profile.Ticket, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[t.Key] = t
	return nil
}

// Take implements profile.TicketStore.
func (s *Tickets) Take(_ context.Context, key string) (profile.Ticket, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.m[key]
	if !ok {
		return profile.Ticket{}, domain.ErrUploadNotFound
	}
	delete(s.m, key)
	return t, nil
}

// Keys lists the outstanding tickets.
func (s *Tickets) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for k := range maps.Keys(s.m) {
		out = append(out, k)
	}
	return out
}

// Parser is a profile.ResumeParser that returns Result, or Err when set.
type Parser struct {
	mu     sync.Mutex
	Result domain.ParsedResume
	Err    error
	Calls  int
}

// Parse implements profile.ResumeParser.
func (p *Parser) Parse(_ context.Context, _ string, _ []byte) (domain.ParsedResume, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Calls++
	if p.Err != nil {
		return domain.ParsedResume{}, p.Err
	}
	return p.Result, nil
}

// Set replaces the result and error.
func (p *Parser) Set(r domain.ParsedResume, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.Result, p.Err = r, err
}
