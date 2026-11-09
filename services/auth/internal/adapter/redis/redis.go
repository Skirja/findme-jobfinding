// Package redis holds the ephemeral Auth state in Valkey: OAuth states
// (300 s, single use) and the revoked-sid markers (ADR-0011). No business
// data lives here.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/authjwt"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/app/auth"
	"github.com/Skirja/findme-jobfinding/services/auth/internal/domain"
)

// statePrefix prefixes an OAuth state key; the key holds the hash of the
// state, never the state itself.
const statePrefix = "auth:oauth_state:"

// States implements auth.StateStore.
type States struct{ Client redis.Cmdable }

// Put stores s under state for ttl.
func (st States) Put(ctx context.Context, state string, s auth.OAuthState, ttl time.Duration) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return st.Client.Set(ctx, statePrefix+auth.HashToken(state), b, ttl).Err()
}

// Take returns and deletes the state in one GETDEL, so a state is used once.
func (st States) Take(ctx context.Context, state string) (auth.OAuthState, error) {
	b, err := st.Client.GetDel(ctx, statePrefix+auth.HashToken(state)).Bytes()
	if errors.Is(err, redis.Nil) {
		return auth.OAuthState{}, domain.ErrNotFound
	}
	if err != nil {
		return auth.OAuthState{}, err
	}
	var s auth.OAuthState
	return s, json.Unmarshal(b, &s)
}

// Revoker implements auth.Revoker: a marker lives as long as an access
// token, so it covers every token of the session still in flight.
type Revoker struct {
	Marks     authjwt.RedisRevocations
	AccessTTL time.Duration
}

// Revoke sets the markers of sids.
func (r Revoker) Revoke(ctx context.Context, sids ...string) error {
	return r.Marks.Revoke(ctx, r.AccessTTL, sids...)
}
