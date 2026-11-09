package authjwt

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// RevokedSIDPrefix prefixes the Redis marker of a revoked session
// (ADR-0011): auth:revoked_sid:<sid>.
const RevokedSIDPrefix = "auth:revoked_sid:"

// RedisRevocations implements RevocationChecker over the revoked-sid
// markers. Auth writes the markers with Revoke; every other service only
// reads them. A marker lives as long as an access token (ADR-0011), so it
// covers every token still in flight for that session.
type RedisRevocations struct {
	Client redis.Cmdable
}

// IsRevoked reports whether a marker exists for sid.
func (r RedisRevocations) IsRevoked(ctx context.Context, sid string) (bool, error) {
	n, err := r.Client.Exists(ctx, RevokedSIDPrefix+sid).Result()
	return n > 0, err
}

// Revoke sets the markers of sids for ttl.
func (r RedisRevocations) Revoke(ctx context.Context, ttl time.Duration, sids ...string) error {
	if len(sids) == 0 {
		return nil
	}
	_, err := r.Client.Pipelined(ctx, func(p redis.Pipeliner) error {
		for _, sid := range sids {
			p.Set(ctx, RevokedSIDPrefix+sid, "1", ttl)
		}
		return nil
	})
	return err
}
