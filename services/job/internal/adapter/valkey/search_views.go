// Package valkey holds the job adapters over Valkey (ADR-0011: ephemeral
// data only).
package valkey

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// viewTTL keeps a day's marker a little past the end of that day.
const viewTTL = 25 * time.Hour

// SearchViews implements jobs.ViewDedup (FR-316): one marker per job,
// viewer and day. The viewer (a user id or a client IP) is stored only as
// a hash.
type SearchViews struct {
	Client *redis.Client
}

func viewKey(jobID uuid.UUID, viewer string, day time.Time) string {
	sum := sha256.Sum256([]byte(viewer))
	return "job:view:" + jobID.String() + ":" + day.Format("20060102") + ":" + hex.EncodeToString(sum[:16])
}

// FirstView implements jobs.ViewDedup.
func (v SearchViews) FirstView(ctx context.Context, jobID uuid.UUID, viewer string, day time.Time) (bool, error) {
	return v.Client.SetNX(ctx, viewKey(jobID, viewer, day), 1, viewTTL).Result()
}

// Forget implements jobs.ViewDedup.
func (v SearchViews) Forget(ctx context.Context, jobID uuid.UUID, viewer string, day time.Time) error {
	return v.Client.Del(ctx, viewKey(jobID, viewer, day)).Err()
}
