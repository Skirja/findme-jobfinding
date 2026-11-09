// Package uploadticket keeps presigned-upload tickets (ADR-0012): a service
// records each object key it presigns for a user, so the confirm step accepts
// only keys issued to that caller, once. Tickets live in Redis for a TTL
// (ADR-0011, ephemeral data only). The ticket type is the service's own; it
// only has to say whose ticket it is and for which key.
package uploadticket

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// Keyed is a ticket that names its owner and object key.
type Keyed interface {
	TicketOwner() uuid.UUID
	TicketKey() string
}

func redisKey(prefix string, userID uuid.UUID, key string) string {
	return prefix + userID.String() + ":" + key
}

// Redis stores tickets as JSON under <Prefix><user_id>:<object key>, so a
// user can neither see nor consume another user's ticket. Peek reads one;
// Take removes it with GETDEL, so exactly one confirm wins. Both return
// NotFound when the ticket is missing or expired.
type Redis[T Keyed] struct {
	Client redis.Cmdable
	// Prefix namespaces the keys, for example "user:upload:".
	Prefix string
	// NotFound is the error returned for a missing ticket (the service's
	// domain error).
	NotFound error
}

// Put stores t for ttl.
func (s Redis[T]) Put(ctx context.Context, t T, ttl time.Duration) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return s.Client.Set(ctx, redisKey(s.Prefix, t.TicketOwner(), t.TicketKey()), b, ttl).Err()
}

// Peek returns a ticket without consuming it.
func (s Redis[T]) Peek(ctx context.Context, userID uuid.UUID, key string) (T, error) {
	return s.decode(s.Client.Get(ctx, redisKey(s.Prefix, userID, key)).Bytes())
}

// Take returns and deletes a ticket atomically.
func (s Redis[T]) Take(ctx context.Context, userID uuid.UUID, key string) (T, error) {
	return s.decode(s.Client.GetDel(ctx, redisKey(s.Prefix, userID, key)).Bytes())
}

func (s Redis[T]) decode(b []byte, err error) (T, error) {
	var t T
	if errors.Is(err, redis.Nil) {
		return t, s.NotFound
	}
	if err != nil {
		return t, err
	}
	return t, json.Unmarshal(b, &t)
}

// Memory is an in-memory store with the same semantics, for tests (the TTL
// is ignored).
type Memory[T Keyed] struct {
	mu       sync.Mutex
	m        map[string]T
	notFound error
}

// NewMemory creates an empty store returning notFound for missing tickets.
func NewMemory[T Keyed](notFound error) *Memory[T] {
	return &Memory[T]{m: map[string]T{}, notFound: notFound}
}

// Put stores t.
func (s *Memory[T]) Put(_ context.Context, t T, _ time.Duration) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[redisKey("", t.TicketOwner(), t.TicketKey())] = t
	return nil
}

// Peek returns a ticket without consuming it.
func (s *Memory[T]) Peek(_ context.Context, userID uuid.UUID, key string) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.m[redisKey("", userID, key)]
	if !ok {
		return t, s.notFound
	}
	return t, nil
}

// Take returns and deletes a ticket.
func (s *Memory[T]) Take(_ context.Context, userID uuid.UUID, key string) (T, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	k := redisKey("", userID, key)
	t, ok := s.m[k]
	if !ok {
		return t, s.notFound
	}
	delete(s.m, k)
	return t, nil
}
