//go:build integration

package uploadticket_test

import (
	"testing"

	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/uploadticket"
)

func TestRedis(t *testing.T) {
	opt, err := redis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	client := redis.NewClient(opt)
	t.Cleanup(func() { _ = client.Close() })
	s := uploadticket.Redis[ticket]{Client: client, Prefix: "test:upload:", NotFound: errMissing}
	exercise(t, s)
	// Keys keep the service prefix and owner, as the S2 tickets did.
	tk := ticket{Key: "k", UserID: [16]byte{1}, Kind: "logo"}
	if err := s.Put(t.Context(), tk, 0); err != nil {
		t.Fatal(err)
	}
	if n, err := client.Exists(t.Context(), "test:upload:"+tk.UserID.String()+":k").Result(); err != nil || n != 1 {
		t.Fatalf("exists = %d %v", n, err)
	}
}
