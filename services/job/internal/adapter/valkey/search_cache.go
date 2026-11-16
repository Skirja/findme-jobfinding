package valkey

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
)

// SearchCacheTTL is how long a search page is served from Valkey: a change
// to a job shows in the search results after at most this long. The job
// detail and the saved flags are always read fresh.
const SearchCacheTTL = 10 * time.Second

// SearchCache is the hot-data cache of the public job search (SRS NFR-503,
// ADR-0011: a read cache with a TTL; ADR-0035). It wraps SearchJobs and
// CountJobs of the store, keyed by the whole validated filter (query,
// filters, sort, page, today and the caller's campuses); every other read
// passes through. Valkey errors only cost the cache: the store answers.
type SearchCache struct {
	jobs.SearchStore
	Client *redis.Client
	TTL    time.Duration
	Logger *slog.Logger
}

type cachedPage struct {
	Hits  []jobs.Hit `json:"hits"`
	Total int64      `json:"total"`
}

// searchKey is a hash of the filter; the campus set is sorted, so its
// order does not make a new entry.
func searchKey(kind string, f jobs.SearchFilter) (string, error) {
	f.Campuses = slices.Clone(f.Campuses)
	slices.SortFunc(f.Campuses, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
	raw, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return "job:search:" + kind + ":" + hex.EncodeToString(sum[:]), nil
}

// get reads key into v; false on a miss or any error.
func (c SearchCache) get(ctx context.Context, key string, v any) bool {
	raw, err := c.Client.Get(ctx, key).Bytes()
	if err != nil {
		if !errors.Is(err, redis.Nil) {
			c.Logger.WarnContext(ctx, "search cache read failed", "error", err.Error())
		}
		return false
	}
	if err := json.Unmarshal(raw, v); err != nil {
		c.Logger.WarnContext(ctx, "search cache entry unreadable", "error", err.Error())
		return false
	}
	return true
}

func (c SearchCache) put(ctx context.Context, key string, v any) {
	raw, err := json.Marshal(v)
	if err != nil {
		c.Logger.WarnContext(ctx, "search cache encode failed", "error", err.Error())
		return
	}
	if err := c.Client.Set(ctx, key, raw, c.TTL).Err(); err != nil {
		c.Logger.WarnContext(ctx, "search cache write failed", "error", err.Error())
	}
}

// SearchJobs implements jobs.SearchStore.
func (c SearchCache) SearchJobs(ctx context.Context, f jobs.SearchFilter) ([]jobs.Hit, int64, error) {
	key, err := searchKey("page", f)
	if err != nil {
		return c.SearchStore.SearchJobs(ctx, f)
	}
	var p cachedPage
	if c.get(ctx, key, &p) {
		return p.Hits, p.Total, nil
	}
	hits, total, err := c.SearchStore.SearchJobs(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	c.put(ctx, key, cachedPage{Hits: hits, Total: total})
	return hits, total, nil
}

// CountJobs implements jobs.SearchStore.
func (c SearchCache) CountJobs(ctx context.Context, f jobs.SearchFilter) (int64, error) {
	key, err := searchKey("count", f)
	if err != nil {
		return c.SearchStore.CountJobs(ctx, f)
	}
	var n int64
	if c.get(ctx, key, &n) {
		return n, nil
	}
	n, err = c.SearchStore.CountJobs(ctx, f)
	if err != nil {
		return 0, err
	}
	c.put(ctx, key, n)
	return n, nil
}
