package chat

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Config holds the chat policies (ADR-0023).
type Config struct {
	// AllowedOrigins are the web origins that may open the WebSocket.
	AllowedOrigins []string
	TicketTTL      time.Duration
	PresenceTTL    time.Duration
	// UnreadAfter is how long a message stays unread before the email
	// (FR-413); UnreadWindow bounds how old a message may be to be mailed.
	UnreadAfter  time.Duration
	UnreadWindow time.Duration
	UploadTTL    time.Duration
	// SendLimit messages per minute per user, for REST and WebSocket alike.
	SendLimit int
}

// DefaultConfig returns the policies of ADR-0023.
func DefaultConfig() Config {
	return Config{
		TicketTTL: 30 * time.Second, PresenceTTL: 30 * time.Second,
		UnreadAfter: time.Hour, UnreadWindow: 24 * time.Hour,
		UploadTTL: 10 * time.Minute, SendLimit: 60,
	}
}

// Deps are the ports of the service.
type Deps struct {
	Store       Store
	Directory   Directory
	Objects     Objects
	Uploads     UploadTickets
	Tickets     WSTickets
	Revocations Revocations
	Presence    LivePresence
	Bus         Bus
	Limiter     Limiter
	Clock       func() time.Time
	Logger      *slog.Logger
}

// Service runs the chat use cases.
type Service struct {
	cfg     Config
	d       Deps
	origins map[string]bool
}

// New builds a Service.
func New(cfg Config, d Deps) *Service {
	if d.Clock == nil {
		d.Clock = time.Now
	}
	if d.Logger == nil {
		d.Logger = slog.New(slog.DiscardHandler)
	}
	origins := map[string]bool{}
	for _, o := range cfg.AllowedOrigins {
		if n := NormalizeOrigin(o); n != "" {
			origins[n] = true
		}
	}
	return &Service{cfg: cfg, d: d, origins: origins}
}

func (s *Service) now() time.Time { return s.d.Clock().UTC().Truncate(time.Microsecond) }

// NormalizeOrigin lower-cases an origin and drops a trailing slash; an
// empty or "null" origin is "".
func NormalizeOrigin(o string) string {
	o = strings.TrimRight(strings.ToLower(strings.TrimSpace(o)), "/")
	if o == "null" {
		return ""
	}
	return o
}

// allowRole checks that the caller may chat (seeker or employer).
func allowRole(a Actor) error {
	if a.Role != domain.RoleSeeker && a.Role != domain.RoleEmployer {
		return domain.ErrRoleNotAllowed
	}
	return nil
}

// ParticipantView is one side of a conversation.
type ParticipantView struct {
	ID        uuid.UUID
	FullName  *string
	AvatarURL *string
	Presence  string
	// Organization is set for the employer.
	Organization *OrganizationView
}

// OrganizationView is the employer's company.
type OrganizationView struct {
	ID      uuid.UUID
	Name    *string
	LogoURL *string
}

// JobView is the job context.
type JobView struct {
	ID    uuid.UUID
	Title *string
	Slug  *string
}

// ConversationView is a conversation as the caller sees it (FR-402).
type ConversationView struct {
	ID        uuid.UUID
	Seeker    ParticipantView
	Employer  ParticipantView
	Job       *JobView
	Last      *domain.LastMessage
	Unread    int
	Status    string
	LastAt    *time.Time
	CreatedAt time.Time
}

// ConversationPage is one page of conversations.
type ConversationPage struct {
	Items []ConversationView
	Next  *string
	Limit int
}

// MessageView is a message with its download URL.
type MessageView struct {
	domain.Message
	AttachmentURL *string
}

// MessagePage is one page of messages, newest first.
type MessagePage struct {
	Items []MessageView
	Next  *string
	Limit int
}

// encodeCursor makes an opaque cursor.
func encodeCursor(c Cursor) string {
	b, _ := json.Marshal(struct {
		At time.Time `json:"t"`
		ID uuid.UUID `json:"i"`
	}{c.At, c.ID})
	return base64.RawURLEncoding.EncodeToString(b)
}

// decodeCursor reads a cursor; "" is the first page.
func decodeCursor(s string) (*Cursor, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, domain.Invalid("cursor", "invalid_format")
	}
	var c struct {
		At time.Time `json:"t"`
		ID uuid.UUID `json:"i"`
	}
	if err := json.Unmarshal(b, &c); err != nil || c.ID == uuid.Nil || c.At.IsZero() {
		return nil, domain.Invalid("cursor", "invalid_format")
	}
	return &Cursor{At: c.At, ID: c.ID}, nil
}

func clampLimit(n, def int) int {
	if n <= 0 {
		return def
	}
	return min(n, 100)
}

// participant loads the conversation the caller takes part in; anything
// else is domain.ErrNotFound (no existence leak).
func (s *Service) participant(ctx context.Context, tx Tx, a Actor, id uuid.UUID) (domain.Conversation, error) {
	if err := allowRole(a); err != nil {
		return domain.Conversation{}, err
	}
	c, err := tx.GetConversation(ctx, id)
	if err != nil {
		return domain.Conversation{}, err
	}
	if !c.Has(a.UserID) {
		return domain.Conversation{}, domain.ErrNotFound
	}
	return c, nil
}

// views decorates rows with names, avatars, organizations, jobs and
// presence. An unreachable directory leaves names null.
func (s *Service) views(ctx context.Context, rows []ConversationRow) []ConversationView {
	var users, orgs, jobs []uuid.UUID
	for _, r := range rows {
		users = append(users, r.SeekerID, r.EmployerID)
		if r.OrganizationID != nil {
			orgs = append(orgs, *r.OrganizationID)
		}
		if r.JobID != nil {
			jobs = append(jobs, *r.JobID)
		}
	}
	us, err := s.d.Directory.Users(ctx, users)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "chat: user summaries unavailable", "error", err)
	}
	os := map[uuid.UUID]OrganizationSummary{}
	if len(orgs) > 0 {
		if os, err = s.d.Directory.Organizations(ctx, orgs); err != nil {
			s.d.Logger.WarnContext(ctx, "chat: organization summaries unavailable", "error", err)
		}
	}
	js := map[uuid.UUID]JobSummary{}
	if len(jobs) > 0 {
		if js, err = s.d.Directory.Jobs(ctx, jobs); err != nil {
			s.d.Logger.WarnContext(ctx, "chat: job summaries unavailable", "error", err)
		}
	}
	live, err := s.d.Presence.Get(ctx, users)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "chat: presence unavailable", "error", err)
	}
	out := make([]ConversationView, len(rows))
	for i, r := range rows {
		v := ConversationView{
			ID: r.ID, Last: r.Last, Unread: r.Unread, Status: r.Status, LastAt: r.LastMessageAt, CreatedAt: r.CreatedAt,
			Seeker:   s.participantView(ctx, r.SeekerID, us, live),
			Employer: s.participantView(ctx, r.EmployerID, us, live),
		}
		if r.OrganizationID != nil {
			ov := &OrganizationView{ID: *r.OrganizationID}
			if o, ok := os[*r.OrganizationID]; ok {
				ov.Name = &o.Name
				ov.LogoURL = s.mediaURL(ctx, o.LogoKey)
			}
			v.Employer.Organization = ov
		}
		if r.JobID != nil {
			jv := &JobView{ID: *r.JobID}
			if j, ok := js[*r.JobID]; ok {
				jv.Title, jv.Slug = &j.Title, &j.Slug
			}
			v.Job = jv
		}
		out[i] = v
	}
	return out
}

func (s *Service) participantView(ctx context.Context, id uuid.UUID, us map[uuid.UUID]UserSummary, live map[uuid.UUID]string) ParticipantView {
	p := ParticipantView{ID: id, Presence: domain.PresenceOffline}
	if st, ok := live[id]; ok && domain.ValidPresence(st) {
		p.Presence = st
	}
	if u, ok := us[id]; ok {
		if u.FullName != "" {
			name := u.FullName
			p.FullName = &name
		}
		p.AvatarURL = s.mediaURL(ctx, u.AvatarKey)
	}
	return p
}

func (s *Service) mediaURL(ctx context.Context, key string) *string {
	if key == "" {
		return nil
	}
	u, err := s.d.Objects.MediaURL(ctx, key)
	if err != nil {
		return nil
	}
	return &u
}

// messageView adds the attachment download URL.
func (s *Service) messageView(ctx context.Context, m domain.Message) MessageView {
	v := MessageView{Message: m}
	if m.Attachment != nil {
		if u, err := s.d.Objects.AttachmentURL(ctx, m.Attachment.ObjectKey); err == nil {
			v.AttachmentURL = &u
		}
	}
	return v
}

// publish sends a frame to each user; failures are logged (the data is
// already durable, clients catch up from REST).
func (s *Service) publish(ctx context.Context, f Frame, users ...uuid.UUID) {
	for _, u := range users {
		if err := s.d.Bus.Publish(ctx, u, f); err != nil {
			s.d.Logger.WarnContext(ctx, "chat: publish frame", "type", f.Type, "error", err)
		}
	}
}
