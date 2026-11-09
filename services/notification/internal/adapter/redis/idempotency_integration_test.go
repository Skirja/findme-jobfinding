//go:build integration

package redis_test

import (
	"testing"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/notification/internal/adapter/redis"
)

func TestIdempotency(t *testing.T) {
	opts, err := goredis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	rdb := goredis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })
	i := redis.Idempotency{Client: rdb}
	ctx := t.Context()
	id, ok, err := i.Reserve(ctx, "auth:k", "m1", time.Minute)
	if err != nil || !ok || id != "m1" {
		t.Fatalf("first = %q %v %v", id, ok, err)
	}
	id, ok, err = i.Reserve(ctx, "auth:k", "m2", time.Minute)
	if err != nil || ok || id != "m1" {
		t.Fatalf("second = %q %v %v", id, ok, err)
	}
	if err := i.Release(ctx, "auth:k"); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := i.Reserve(ctx, "auth:k", "m3", time.Minute); !ok {
		t.Fatal("a released key must be reservable")
	}
}
