//go:build integration

package authjwt_test

import (
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

func TestRedisRevocations(t *testing.T) {
	opts, err := redis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })
	rv := authjwt.RedisRevocations{Client: rdb}
	ctx := t.Context()
	if revoked, err := rv.IsRevoked(ctx, "s1"); err != nil || revoked {
		t.Fatalf("fresh sid: %v %v", revoked, err)
	}
	if err := rv.Revoke(ctx, time.Minute, "s1", "s2"); err != nil {
		t.Fatal(err)
	}
	for _, sid := range []string{"s1", "s2"} {
		if revoked, err := rv.IsRevoked(ctx, sid); err != nil || !revoked {
			t.Fatalf("%s: %v %v", sid, revoked, err)
		}
	}
	if ttl := rdb.TTL(ctx, authjwt.RevokedSIDPrefix+"s1").Val(); ttl <= 0 || ttl > time.Minute {
		t.Fatalf("marker TTL = %v", ttl)
	}
}
