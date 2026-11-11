package chat

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"

	"github.com/google/uuid"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// hashTicket is the Valkey key part of a ticket: the raw ticket is never
// stored.
func hashTicket(t string) string {
	h := sha256.Sum256([]byte(t))
	return hex.EncodeToString(h[:])
}

// IssueTicket creates a one-time WebSocket ticket bound to the caller, the
// session and the request origin, valid 30 seconds (FR-415).
func (s *Service) IssueTicket(ctx context.Context, a Actor, origin string) (string, error) {
	if err := allowRole(a); err != nil {
		return "", err
	}
	o := NormalizeOrigin(origin)
	if o == "" || !s.origins[o] {
		return "", domain.ErrForbiddenOrigin
	}
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	t := base64.RawURLEncoding.EncodeToString(b[:])
	err := s.d.Tickets.Put(ctx, hashTicket(t), Session{UserID: a.UserID, SessionID: a.SessionID, Role: a.Role, Origin: o}, s.cfg.TicketTTL)
	if err != nil {
		return "", err
	}
	return t, nil
}

// TicketTTL is the ticket lifetime the API reports.
func (s *Service) TicketTTL() int { return int(s.cfg.TicketTTL.Seconds()) }

// ConsumeTicket consumes a ticket at the handshake: it works once, before
// it expires, from the origin it was issued to, while the session lives
// (FR-415). A failed attempt still consumes it.
func (s *Service) ConsumeTicket(ctx context.Context, ticket, origin string) (Session, error) {
	if ticket == "" {
		return Session{}, domain.ErrTicketInvalid
	}
	sess, err := s.d.Tickets.Take(ctx, hashTicket(ticket))
	if err != nil {
		return Session{}, domain.ErrTicketInvalid
	}
	o := NormalizeOrigin(origin)
	if o == "" || o != sess.Origin || !s.origins[o] {
		return Session{}, domain.ErrForbiddenOrigin
	}
	if err := s.CheckSession(ctx, sess.SessionID); err != nil {
		return Session{}, err
	}
	return sess, nil
}

// CheckSession is domain.ErrTicketInvalid once the session was revoked
// (auth:revoked_sid:<sid>); every frame calls it (TDD §5.4).
func (s *Service) CheckSession(ctx context.Context, sid string) error {
	revoked, err := s.d.Revocations.IsRevoked(ctx, sid)
	if err != nil {
		return err
	}
	if revoked {
		return domain.ErrTicketInvalid
	}
	return nil
}

// Connected marks the user online when a socket opens (FR-409, FR-414).
func (s *Service) Connected(ctx context.Context, a Actor) error {
	prev, err := s.d.Presence.Get(ctx, []uuid.UUID{a.UserID})
	if err != nil {
		return err
	}
	// Another socket already shows the user online: refresh, do not announce.
	return s.setPresence(ctx, a.UserID, domain.PresenceOnline, prev[a.UserID] != domain.PresenceOnline)
}

// Heartbeat refreshes the presence TTL with the reported status (online or
// away); a change is announced to the partners.
func (s *Service) Heartbeat(ctx context.Context, a Actor, status string) error {
	if status == "" {
		status = domain.PresenceOnline
	}
	if !domain.ValidPresence(status) {
		return domain.Invalid("status", "invalid_value")
	}
	prev, err := s.d.Presence.Get(ctx, []uuid.UUID{a.UserID})
	if err != nil {
		return err
	}
	return s.setPresence(ctx, a.UserID, status, prev[a.UserID] != status)
}

func (s *Service) setPresence(ctx context.Context, user uuid.UUID, status string, announce bool) error {
	if err := s.d.Presence.Set(ctx, user, status, s.cfg.PresenceTTL); err != nil {
		return err
	}
	if !announce {
		return nil
	}
	now := s.now()
	if err := s.d.Store.UpsertPresence(ctx, domain.Presence{UserID: user, Status: status, LastSeen: &now}, now); err != nil {
		return err
	}
	s.announce(ctx, domain.Presence{UserID: user, Status: status, LastSeen: &now})
	return nil
}

// Disconnected marks the user offline when their last socket on this
// instance closed, and persists last_seen.
func (s *Service) Disconnected(ctx context.Context, a Actor) error {
	if err := s.d.Presence.Delete(ctx, a.UserID); err != nil {
		return err
	}
	now := s.now()
	p := domain.Presence{UserID: a.UserID, Status: domain.PresenceOffline, LastSeen: &now}
	if err := s.d.Store.UpsertPresence(ctx, p, now); err != nil {
		return err
	}
	s.announce(ctx, p)
	return nil
}

// announce sends a presence frame to the user's conversation partners.
func (s *Service) announce(ctx context.Context, p domain.Presence) {
	partners, err := s.d.Store.PartnerIDs(ctx, p.UserID)
	if err != nil {
		s.d.Logger.WarnContext(ctx, "chat: presence partners", "error", err)
		return
	}
	s.publish(ctx, Frame{Type: FramePresence, Data: PresenceData{UserID: p.UserID, Status: p.Status, LastSeen: p.LastSeen}}, partners...)
}

// PersistPresence writes the users connected to this instance as online
// with last_seen now, so last_seen survives a Valkey restart (ERD §7.3).
func (s *Service) PersistPresence(ctx context.Context, users []uuid.UUID) error {
	now := s.now()
	live, err := s.d.Presence.Get(ctx, users)
	if err != nil {
		return err
	}
	for _, u := range users {
		st := live[u]
		if !domain.ValidPresence(st) {
			st = domain.PresenceOnline
		}
		if err := s.d.Store.UpsertPresence(ctx, domain.Presence{UserID: u, Status: st, LastSeen: &now}, now); err != nil {
			return err
		}
	}
	return nil
}

// Presence returns the status of the caller or of a conversation partner
// (FR-409); anyone else is domain.ErrNotFound (ADR-0023 §13).
func (s *Service) Presence(ctx context.Context, a Actor, user uuid.UUID) (domain.Presence, error) {
	if err := allowRole(a); err != nil {
		return domain.Presence{}, err
	}
	if user != a.UserID {
		ok, err := s.d.Store.SharesConversation(ctx, a.UserID, user)
		if err != nil {
			return domain.Presence{}, err
		}
		if !ok {
			return domain.Presence{}, domain.ErrNotFound
		}
	}
	p := domain.Presence{UserID: user, Status: domain.PresenceOffline}
	stored, err := s.d.Store.GetPresence(ctx, user)
	switch {
	case err == nil:
		p.LastSeen = stored.LastSeen
	case !errors.Is(err, domain.ErrNotFound):
		return domain.Presence{}, err
	}
	live, err := s.d.Presence.Get(ctx, []uuid.UUID{user})
	if err != nil {
		return domain.Presence{}, err
	}
	if st, ok := live[user]; ok && domain.ValidPresence(st) {
		p.Status = st
	}
	return p, nil
}
