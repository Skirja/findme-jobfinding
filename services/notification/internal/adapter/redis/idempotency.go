// Package redis holds Notification's ephemeral state in Valkey.
package redis

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

// idemPrefix prefixes an email idempotency key.
const idemPrefix = "notification:email_idem:"

// Idempotency implements grpctransport.Idempotency with SET NX.
type Idempotency struct{ Client redis.Cmdable }

// Reserve stores id under key unless the key exists and returns the stored
// ID and whether this call stored it.
func (i Idempotency) Reserve(ctx context.Context, key, id string, ttl time.Duration) (string, bool, error) {
	ok, err := i.Client.SetNX(ctx, idemPrefix+key, id, ttl).Result()
	if err != nil {
		return "", false, err
	}
	if ok {
		return id, true, nil
	}
	existing, err := i.Client.Get(ctx, idemPrefix+key).Result()
	if errors.Is(err, redis.Nil) {
		// Expired between the two calls: try once more.
		return i.Reserve(ctx, key, id, ttl)
	}
	return existing, false, err
}

// Release forgets key.
func (i Idempotency) Release(ctx context.Context, key string) error {
	return i.Client.Del(ctx, idemPrefix+key).Err()
}
