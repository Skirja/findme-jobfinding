// Package redis holds the Valkey adapters of Chat (ADR-0011, ADR-0023):
// WebSocket tickets, live presence, frame fan-out, the control channel and
// the display-data cache. Everything here is ephemeral.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/services/chat/internal/app/chat"
	"github.com/Skirja/findme-jobfinding/services/chat/internal/domain"
)

// Key prefixes and channels.
const (
	ticketPrefix   = "chat:ws_ticket:"
	presencePrefix = "chat:presence:"
	// UserChannelPrefix + user id carries the frames of one user.
	UserChannelPrefix = "chat:user:"
	// ControlChannel carries session closes to every instance.
	ControlChannel = "chat:control"
)

// UserChannel is the Pub/Sub channel of a user.
func UserChannel(user uuid.UUID) string { return UserChannelPrefix + user.String() }

// Tickets implements chat.WSTickets.
type Tickets struct{ Client goredis.Cmdable }

// Put implements chat.WSTickets (SET NX EX).
func (t Tickets) Put(ctx context.Context, hash string, s chat.Session, ttl time.Duration) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	ok, err := t.Client.SetNX(ctx, ticketPrefix+hash, b, ttl).Result()
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("chat: ticket collision")
	}
	return nil
}

// Take implements chat.WSTickets (GETDEL).
func (t Tickets) Take(ctx context.Context, hash string) (chat.Session, error) {
	b, err := t.Client.GetDel(ctx, ticketPrefix+hash).Bytes()
	if errors.Is(err, goredis.Nil) {
		return chat.Session{}, domain.ErrTicketInvalid
	}
	if err != nil {
		return chat.Session{}, err
	}
	var s chat.Session
	if err := json.Unmarshal(b, &s); err != nil {
		return chat.Session{}, domain.ErrTicketInvalid
	}
	return s, nil
}

// Presence implements chat.LivePresence (FR-414).
type Presence struct{ Client goredis.Cmdable }

// Set implements chat.LivePresence.
func (p Presence) Set(ctx context.Context, user uuid.UUID, status string, ttl time.Duration) error {
	return p.Client.Set(ctx, presencePrefix+user.String(), status, ttl).Err()
}

// Get implements chat.LivePresence.
func (p Presence) Get(ctx context.Context, users []uuid.UUID) (map[uuid.UUID]string, error) {
	out := map[uuid.UUID]string{}
	if len(users) == 0 {
		return out, nil
	}
	keys := make([]string, len(users))
	for i, u := range users {
		keys[i] = presencePrefix + u.String()
	}
	vals, err := p.Client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	for i, v := range vals {
		if s, ok := v.(string); ok {
			out[users[i]] = s
		}
	}
	return out, nil
}

// Delete implements chat.LivePresence.
func (p Presence) Delete(ctx context.Context, user uuid.UUID) error {
	return p.Client.Del(ctx, presencePrefix+user.String()).Err()
}

// Bus implements chat.Bus with PUBLISH on the user's channel.
type Bus struct{ Client goredis.Cmdable }

// Publish implements chat.Bus.
func (b Bus) Publish(ctx context.Context, user uuid.UUID, f chat.Frame) error {
	payload, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return b.Client.Publish(ctx, UserChannel(user), payload).Err()
}

// Control broadcasts session closes (findme.auth.session_revoked.v1) to
// every Chat instance.
type Control struct{ Client goredis.Cmdable }

// CloseSession asks every instance to close the sockets of sid.
func (c Control) CloseSession(ctx context.Context, sid string) error {
	return c.Client.Publish(ctx, ControlChannel, sid).Err()
}

// Cache is a JSON cache of display data (10 minutes, ADR-0023 §5).
type Cache struct {
	Client goredis.Cmdable
	TTL    time.Duration
}

// GetMany reads the cached values of ids under prefix into out (by id);
// misses are returned.
func GetMany[T any](ctx context.Context, c Cache, prefix string, ids []uuid.UUID) (map[uuid.UUID]T, []uuid.UUID) {
	out := map[uuid.UUID]T{}
	if len(ids) == 0 {
		return out, nil
	}
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = prefix + id.String()
	}
	vals, err := c.Client.MGet(ctx, keys...).Result()
	if err != nil {
		return out, ids
	}
	var misses []uuid.UUID
	for i, v := range vals {
		s, ok := v.(string)
		var t T
		if !ok || json.Unmarshal([]byte(s), &t) != nil {
			misses = append(misses, ids[i])
			continue
		}
		out[ids[i]] = t
	}
	return out, misses
}

// PutMany caches values by id under prefix; errors are ignored (cache).
func PutMany[T any](ctx context.Context, c Cache, prefix string, values map[uuid.UUID]T) {
	if len(values) == 0 {
		return
	}
	pipe := c.Client.Pipeline()
	for id, v := range values {
		if b, err := json.Marshal(v); err == nil {
			pipe.Set(ctx, prefix+id.String(), b, c.TTL)
		}
	}
	_, _ = pipe.Exec(ctx)
}
