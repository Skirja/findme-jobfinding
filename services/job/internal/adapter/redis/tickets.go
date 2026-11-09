// Package redis holds the ephemeral Job state in Valkey: presigned upload
// tickets (ADR-0011). No business data lives here.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/organization"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// ticketPrefix prefixes an upload ticket key: job:upload:<user_id>:<object key>.
const ticketPrefix = "job:upload:"

func ticketKey(userID uuid.UUID, key string) string {
	return ticketPrefix + userID.String() + ":" + key
}

// Tickets implements organization.TicketStore.
type Tickets struct{ Client redis.Cmdable }

// Put stores t for ttl.
func (s Tickets) Put(ctx context.Context, t organization.Ticket, ttl time.Duration) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	return s.Client.Set(ctx, ticketKey(t.UserID, t.Key), b, ttl).Err()
}

// Peek returns a ticket without consuming it.
func (s Tickets) Peek(ctx context.Context, userID uuid.UUID, key string) (organization.Ticket, error) {
	return decode(s.Client.Get(ctx, ticketKey(userID, key)).Bytes())
}

// Take returns and deletes a ticket in one GETDEL, so a ticket is used once.
func (s Tickets) Take(ctx context.Context, userID uuid.UUID, key string) (organization.Ticket, error) {
	return decode(s.Client.GetDel(ctx, ticketKey(userID, key)).Bytes())
}

func decode(b []byte, err error) (organization.Ticket, error) {
	if errors.Is(err, redis.Nil) {
		return organization.Ticket{}, domain.ErrUploadNotFound
	}
	if err != nil {
		return organization.Ticket{}, err
	}
	var t organization.Ticket
	return t, json.Unmarshal(b, &t)
}
