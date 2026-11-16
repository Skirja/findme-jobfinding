//go:build integration

package valkey_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/valkey"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
)

// countingStore is a jobs.SearchStore that answers every search with the
// same page and counts how often it was asked.
type countingStore struct {
	jobs.SearchStore
	hits     []jobs.Hit
	total    int64
	searches int
	counts   int
	fail     error
}

func (s *countingStore) SearchJobs(context.Context, jobs.SearchFilter) ([]jobs.Hit, int64, error) {
	s.searches++
	if s.fail != nil {
		return nil, 0, s.fail
	}
	return s.hits, s.total, nil
}

func (s *countingStore) CountJobs(context.Context, jobs.SearchFilter) (int64, error) {
	s.counts++
	if s.fail != nil {
		return 0, s.fail
	}
	return s.total, nil
}

func ptr[T any](v T) *T { return &v }

func sampleHits() []jobs.Hit {
	at := time.Date(2026, 11, 10, 3, 4, 5, 0, time.UTC)
	deadline := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	org := uuid.Must(uuid.NewV7())
	return []jobs.Hit{
		{
			Job: domain.Job{
				ID: uuid.Must(uuid.NewV7()), OrganizationID: org, CategoryID: ptr(uuid.Must(uuid.NewV7())),
				Title: "Golang Intern", Slug: "golang-intern", Description: "Build services.", Requirements: ptr("Go"),
				EmploymentType: domain.EmploymentType("internship"), ExperienceLevel: domain.ExperienceLevel("entry"),
				City: ptr("Bandung"), Province: ptr("Jawa Barat"), SalaryMin: ptr(int64(3_000_000)), Currency: "IDR",
				DurationMonths: ptr(int32(6)), Deadline: &deadline, RequiredSkills: []uuid.UUID{uuid.Must(uuid.NewV7())},
				NiceSkills: []uuid.UUID{}, IsFeatured: true, Status: domain.JobStatus("active"),
				Moderation: domain.Moderation("approved"), Visibility: domain.Visibility("public"),
				ViewCount: 7, ApplicationCount: 2, PostedAt: &at, CreatedAt: at, UpdatedAt: at,
			},
			Org: jobs.OrgCard{
				ID: org, Type: domain.OrgType("company"), Name: "Nusantara", Slug: "nusantara", LogoKey: ptr("logos/n.png"),
				Verification: domain.VerificationStatus("verified"),
			},
		},
	}
}

func newCache(t *testing.T, store jobs.SearchStore) (valkey.SearchCache, *redis.Client) {
	t.Helper()
	opts, err := redis.ParseURL(testkit.StartValkey(t))
	if err != nil {
		t.Fatal(err)
	}
	rdb := redis.NewClient(opts)
	t.Cleanup(func() { _ = rdb.Close() })
	return valkey.SearchCache{
		SearchStore: store, Client: rdb, TTL: valkey.SearchCacheTTL,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}, rdb
}

func filter(q string, page int, campuses ...uuid.UUID) jobs.SearchFilter {
	return jobs.SearchFilter{
		SearchQuery: jobs.SearchQuery{Q: q, Sort: jobs.SortRelevance, Page: page, PerPage: 20, Campuses: campuses},
		Today:       time.Date(2026, 11, 16, 0, 0, 0, 0, time.UTC),
		Limit:       20, Offset: (page - 1) * 20,
	}
}

// TC-NFR-503: the public job search is a hot-data read cache in Redis
// (SRS NFR-503, ADR-0011, ADR-0035). A repeated search is served from
// Valkey with the same page; another query, page or campus set is a
// different entry; an entry lives at most SearchCacheTTL.
func TestTC_NFR_503_SearchCacheServesRepeatedSearch(t *testing.T) {
	ctx := context.Background()
	store := &countingStore{hits: sampleHits(), total: 41}
	c, rdb := newCache(t, store)

	first, total, err := c.SearchJobs(ctx, filter("golang", 1))
	if err != nil || total != 41 || !reflect.DeepEqual(first, store.hits) {
		t.Fatalf("miss: %v %d %+v", err, total, first)
	}
	again, total, err := c.SearchJobs(ctx, filter("golang", 1))
	if err != nil || total != 41 || !reflect.DeepEqual(again, store.hits) {
		t.Fatalf("hit: %v %d %+v, want %+v", err, total, again, store.hits)
	}
	if store.searches != 1 {
		t.Fatalf("store searched %d times, want 1 (second read from the cache)", store.searches)
	}

	a, b := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	for _, f := range []jobs.SearchFilter{filter("golang", 2), filter("data", 1), filter("golang", 1, a, b)} {
		if _, _, err := c.SearchJobs(ctx, f); err != nil {
			t.Fatal(err)
		}
	}
	if store.searches != 4 {
		t.Fatalf("store searched %d times, want 4 (page, query and campuses are separate entries)", store.searches)
	}
	// The campus set is a set: its order does not make a new entry.
	if _, _, err := c.SearchJobs(ctx, filter("golang", 1, b, a)); err != nil {
		t.Fatal(err)
	}
	if store.searches != 4 {
		t.Fatalf("store searched %d times after the same campuses in another order, want 4", store.searches)
	}

	keys, err := rdb.Keys(ctx, "job:search:*").Result()
	if err != nil || len(keys) != 4 {
		t.Fatalf("keys %v %v, want 4 job:search:* entries", keys, err)
	}
	for _, k := range keys {
		ttl, err := rdb.PTTL(ctx, k).Result()
		if err != nil || ttl <= 0 || ttl > valkey.SearchCacheTTL {
			t.Fatalf("%s ttl %v %v, want (0, %v]", k, ttl, err, valkey.SearchCacheTTL)
		}
	}
}

// TC-NFR-503: CountJobs (a page past the end) is cached like the page.
func TestTC_NFR_503_SearchCacheCount(t *testing.T) {
	ctx := context.Background()
	store := &countingStore{total: 12}
	c, _ := newCache(t, store)
	for range 2 {
		n, err := c.CountJobs(ctx, filter("golang", 9))
		if err != nil || n != 12 {
			t.Fatalf("count %d %v, want 12", n, err)
		}
	}
	if store.counts != 1 {
		t.Fatalf("store counted %d times, want 1", store.counts)
	}
}

// TC-NFR-503: a failed search is not cached, and a Valkey that cannot be
// reached only costs the cache: the search is answered by the store.
func TestTC_NFR_503_SearchCacheFailures(t *testing.T) {
	ctx := context.Background()
	errDB := errors.New("db down")
	store := &countingStore{fail: errDB}
	c, rdb := newCache(t, store)
	if _, _, err := c.SearchJobs(ctx, filter("golang", 1)); !errors.Is(err, errDB) {
		t.Fatalf("err %v, want the store's", err)
	}
	if n, _ := rdb.DBSize(ctx).Result(); n != 0 {
		t.Fatalf("%d keys after a failed search, want 0", n)
	}

	store.fail = nil
	store.hits, store.total = sampleHits(), 1
	if err := rdb.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		got, total, err := c.SearchJobs(ctx, filter("golang", 1))
		if err != nil || total != 1 || !reflect.DeepEqual(got, store.hits) {
			t.Fatalf("without Valkey: %v %d %+v", err, total, got)
		}
		if n, err := c.CountJobs(ctx, filter("golang", 3)); err != nil || n != 1 {
			t.Fatalf("count without Valkey: %d %v", n, err)
		}
	}
	if store.searches != 3 || store.counts != 2 {
		t.Fatalf("store searched %d / counted %d times without Valkey, want 3 / 2", store.searches, store.counts)
	}
}
