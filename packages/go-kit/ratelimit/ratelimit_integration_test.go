//go:build integration

package ratelimit

import (
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
)

func TestRedisSlidingWindow(t *testing.T) {
	opt, err := redis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(opt)
	t.Cleanup(func() { _ = client.Close() })

	now := time.Now()
	l := NewRedis(client, "ratelimit:test")
	l.now = func() time.Time { return now }
	rule := Rule{Name: "t", Limit: 3, Window: time.Minute}

	for i := range 3 {
		d, err := l.Allow(t.Context(), rule, "u:1")
		if err != nil || !d.Allowed {
			t.Fatalf("request %d: %+v %v", i+1, d, err)
		}
		now = now.Add(10 * time.Second)
	}
	d, err := l.Allow(t.Context(), rule, "u:1")
	if err != nil || d.Allowed {
		t.Fatalf("4th request in window must be rejected: %+v %v", d, err)
	}
	// Oldest hit was 30 s ago, so a slot frees in 30 s.
	if d.RetryAfter != 30*time.Second {
		t.Fatalf("RetryAfter = %v, want 30s", d.RetryAfter)
	}
	if d, _ := l.Allow(t.Context(), rule, "u:2"); !d.Allowed {
		t.Fatal("keys must be independent")
	}
	now = now.Add(31 * time.Second)
	if d, _ := l.Allow(t.Context(), rule, "u:1"); !d.Allowed {
		t.Fatal("window must slide")
	}
}
