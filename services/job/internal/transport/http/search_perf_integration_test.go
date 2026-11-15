//go:build integration

package httptransport_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"
)

// TC-JOB-318 (NFR-109): job search queries stay under 100 ms at p95 over
// 10,000 seeded jobs, with the indexes of ADR-0014. The time is measured
// around the HTTP handler, so it includes the count, the page and the
// response encoding.
func TestTC_JOB_318_SearchPerformance(t *testing.T) {
	e := newSearchEnv(t)
	org, _ := e.employer(t, "Perf Co")
	e.exec(t, `
INSERT INTO jobs (organization_id, title, slug, description, requirements, employment_type, experience_level,
                  location_city, location_province, is_remote, salary_min, salary_max, experience_years_min,
                  status, posted_at)
SELECT $1,
       (ARRAY['Frontend','Backend','Data','Mobile','Design','Marketing','Sales','DevOps'])[1 + g % 8]
         || ' ' || (ARRAY['Engineer','Intern','Analyst','Specialist'])[1 + g % 4] || ' ' || g,
       'perf-job-' || g,
       'Deskripsi pekerjaan nomor ' || g || ' untuk membangun produk dengan tim yang solid dan budaya yang baik.',
       '- Skill ' || (ARRAY['Svelte','Go','Python','Kotlin','Figma'])[1 + g % 5],
       (ARRAY['internship','full_time','part_time','contract','freelance'])[1 + g % 5],
       (ARRAY['internship','entry_level'])[1 + g % 2],
       (ARRAY['Jakarta','Bandung','Surabaya','Medan','Yogyakarta'])[1 + g % 5],
       (ARRAY['DKI Jakarta','Jawa Barat','Jawa Timur','Sumatera Utara','DI Yogyakarta'])[1 + g % 5],
       g % 7 = 0, 1000000 + (g % 50) * 100000, 3000000 + (g % 50) * 100000, g % 4,
       CASE WHEN g % 10 = 0 THEN 'closed' ELSE 'active' END,
       now() - make_interval(mins => g)
FROM generate_series(1, 10000) AS g`, org)
	e.exec(t, `ANALYZE jobs`)
	e.exec(t, `ANALYZE organizations`)

	queries := []string{
		"",
		"q=engineer",
		"q=enginer&sort=relevance",
		"q=svelte%20frontend&sort=relevance",
		"employment_type=internship&employment_type=full_time&location_city=Jakarta",
		"experience_level=entry_level&salary_min=3500000&sort=salary:desc",
		"is_remote=true&experience_years_min=1&page=3",
		"q=data&location_province=Jawa%20Barat&per_page=100",
		"category_id=01990000-0000-7000-8000-000000000601",
		"q=perf%20co",
	}
	// Warm the connection pool and the caches once.
	for _, q := range queries {
		want(t, e.search(t, q), 200, "")
	}
	// Time the service, not the test's own contract check (ADR-0033): the warm-up above went
	// through the conformance wrapper; the timed requests use the bare handler.
	e.h = e.bare
	var samples []time.Duration
	slowest := map[string]time.Duration{}
	for range 10 {
		for _, q := range queries {
			start := time.Now()
			r := e.do(t, http.MethodGet, "/api/v1/jobs?"+q, "", nil)
			d := time.Since(start)
			samples = append(samples, d)
			slowest[q] = max(slowest[q], d)
			want(t, r, 200, "")
		}
	}
	for _, q := range queries {
		t.Logf("%-80q max %v", q, slowest[q])
	}
	slices.Sort(samples)
	p95 := samples[len(samples)*95/100]
	t.Logf("search p95 over %d requests: %v (max %v)", len(samples), p95, samples[len(samples)-1])
	if p95 >= 100*time.Millisecond {
		t.Fatalf("p95 = %v, want < 100ms", p95)
	}

	var n int
	if err := e.pool.QueryRow(context.Background(), `SELECT count(*) FROM jobs`).Scan(&n); err != nil || n < 10000 {
		t.Fatalf("seeded %d jobs: %v", n, err)
	}
}
