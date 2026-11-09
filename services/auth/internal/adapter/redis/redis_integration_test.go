//go:build integration

package redis_test

import (
	"errors"
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/adapter/redis"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// TC-AUTH-109: an OAuth state is stored for its TTL and can be taken once.
func TestTC_AUTH_109_StatesSingleUse(t *testing.T) {
	opts, err := goredis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	rdb := goredis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })
	st := redis.States{Client: rdb}
	ctx := t.Context()
	in := auth.OAuthState{Provider: "google", Role: "seeker", Next: "/x", AgeConfirmed: true, BindingHash: "h", Verifier: "v"}
	if err := st.Put(ctx, "state-1", in, 300*time.Second); err != nil {
		t.Fatal(err)
	}
	if keys := rdb.Keys(ctx, "*state-1*").Val(); len(keys) != 0 {
		t.Fatal("the raw state must not be a key")
	}
	got, err := st.Take(ctx, "state-1")
	if err != nil || got != in {
		t.Fatalf("take = %+v, %v", got, err)
	}
	if _, err := st.Take(ctx, "state-1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second take: %v", err)
	}
	rv := redis.Revoker{Marks: authjwt.RedisRevocations{Client: rdb}, AccessTTL: 15 * time.Minute}
	if err := rv.Revoke(ctx, "sid-1"); err != nil {
		t.Fatal(err)
	}
	if ttl := rdb.TTL(ctx, authjwt.RevokedSIDPrefix+"sid-1").Val(); ttl <= 14*time.Minute || ttl > 15*time.Minute {
		t.Fatalf("marker TTL = %v", ttl)
	}
}
