//go:build integration && perf

package postgres_test

import (
	"context"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Skirja/findme-jobfinding/packages/go-kit/service"
	"github.com/Skirja/findme-jobfinding/packages/go-kit/testkit"
	"github.com/Skirja/findme-jobfinding/services/job/internal/adapter/postgres"
	"github.com/Skirja/findme-jobfinding/services/job/internal/app/jobs"
	"github.com/Skirja/findme-jobfinding/services/job/internal/config"
	"github.com/Skirja/findme-jobfinding/services/job/internal/domain"
	"github.com/Skirja/findme-jobfinding/services/job/migrations"
)

// NFR-109: database queries for job search must be < 100 ms (with indexes). The k6
// search run (tests/perf/k6/search.js) bounds the end-to-end time; this test bounds the
// query itself (ADR-0035 §7): the job part of the Q3 perf dataset (50 companies, 10 000
// active public jobs, tests/perf/seed/perf-seed.sql) in a real Postgres with the real
// migrations, and the search mix of search.js through the real SearchJobs/CountJobs.
// The measured time includes the transaction and the round trip, so it is an upper bound.
//
// The `perf` tag keeps this wall-clock gate out of CI's `go test -race -tags=integration`
// (race detector, parallel containers on a shared runner); run it on a quiet machine with
// `go test -tags=integration,perf -run TestTC_NFR_109 ./internal/adapter/postgres/`
// (ADR-0035 §7).

const (
	nfr109Budget  = 100 * time.Millisecond
	nfr109Runs    = 20
	nfr109Warmups = 3
)

// seedSearchDataset inserts the job part of perf-seed.sql.
func seedSearchDataset(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	for _, sql := range []string{
		`INSERT INTO organizations (owner_user_id, type, name, slug, description, industry, location_city,
		                            location_province, verification_status, verified_at)
		 SELECT uuidv7(), 'company', format('Perf Company %s', n), format('perf-company-%s', n),
		        'Perusahaan data uji performa.', 'Teknologi Informasi',
		        (ARRAY['Jakarta Selatan', 'Bandung', 'Surabaya', 'Yogyakarta', 'Medan'])[1 + n % 5],
		        (ARRAY['DKI Jakarta', 'Jawa Barat', 'Jawa Timur', 'DI Yogyakarta', 'Sumatera Utara'])[1 + n % 5],
		        'verified', now()
		 FROM generate_series(1, 50) AS n`,
		`INSERT INTO jobs (organization_id, title, slug, description, requirements, employment_type,
		                   experience_level, location_city, location_province, is_remote, salary_min, salary_max,
		                   duration_months, application_deadline, status, moderation_status, visibility,
		                   is_featured, is_sponsored, posted_at, created_at, updated_at)
		 SELECT (SELECT id FROM organizations WHERE slug = format('perf-company-%s', 1 + n % 50)),
		        t.title,
		        format('perf-%s-%s', lower(replace(t.title, ' ', '-')), n),
		        format('%s di Perf Company %s. Kamu akan bekerja dengan %s dan %s bersama mentor setiap minggu.',
		               t.title, 1 + n % 50, t.skill_a, t.skill_b),
		        format('- Paham %s' || E'\n' || '- Mau belajar %s', t.skill_a, t.skill_b),
		        (ARRAY['internship', 'full_time', 'part_time', 'contract', 'freelance'])[1 + n % 5],
		        CASE WHEN n % 3 = 0 THEN 'entry_level' ELSE 'internship' END,
		        (ARRAY['Jakarta Selatan', 'Bandung', 'Surabaya', 'Yogyakarta', 'Medan', 'Semarang', 'Denpasar'])[1 + n % 7],
		        (ARRAY['DKI Jakarta', 'Jawa Barat', 'Jawa Timur', 'DI Yogyakarta', 'Sumatera Utara', 'Jawa Tengah', 'Bali'])[1 + n % 7],
		        n % 4 = 0,
		        (2 + n % 6) * 1000000::bigint,
		        (3 + n % 6 + n % 8) * 1000000::bigint,
		        CASE WHEN n % 5 = 0 THEN 6 END,
		        current_date + 30 + n % 60,
		        'active', 'approved', 'public',
		        n % 97 = 0, n % 89 = 0,
		        now() - make_interval(mins => (n * 7) % 43200),
		        now() - make_interval(mins => (n * 7) % 43200),
		        now() - make_interval(mins => (n * 7) % 43200)
		 FROM generate_series(1, 10000) AS n
		 CROSS JOIN LATERAL (
		     SELECT (ARRAY['Frontend Developer Intern', 'Backend Engineer', 'Data Analyst Intern', 'UI UX Designer',
		                   'Mobile Developer Flutter', 'DevOps Engineer Intern', 'Digital Marketing Intern',
		                   'Quality Assurance Engineer', 'Product Manager Associate', 'Machine Learning Intern',
		                   'Customer Success Associate', 'Accounting Intern'])[1 + n % 12] AS title,
		            (ARRAY['Svelte', 'Go', 'SQL', 'Figma', 'Dart', 'Docker', 'SEO', 'Playwright', 'Roadmap',
		                   'Python', 'CRM', 'Excel'])[1 + n % 12] AS skill_a,
		            (ARRAY['TypeScript', 'PostgreSQL', 'Python', 'Riset pengguna', 'Firebase', 'Kubernetes',
		                   'Copywriting', 'k6', 'Analitik', 'PyTorch', 'Komunikasi', 'Pajak'])[1 + n % 12] AS skill_b
		 ) AS t`,
		`ANALYZE organizations`,
		`ANALYZE jobs`,
	} {
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM jobs WHERE status = 'active'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 10000 {
		t.Fatalf("perf dataset: %d active jobs, want 10000", n)
	}
}

func TestTC_NFR_109_SearchQueryUnder100ms(t *testing.T) {
	pg := testkit.StartPostgres(t)
	dsn := pg.ServiceURL(config.Name)
	ctx := context.Background()
	if err := service.Migrate(ctx, dsn, config.Schema, migrations.FS, "up", io.Discard); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	seedSearchDataset(t, pool)
	store := postgres.NewJobStore(pool)
	today := domain.JobToday(time.Now())

	// The query mix of tests/perf/k6/search.js.
	cases := []struct {
		name string
		q    jobs.SearchQuery
		page int
	}{
		{"keyword", jobs.SearchQuery{Q: "intern"}, 1},
		{"two words", jobs.SearchQuery{Q: "frontend developer"}, 1},
		{"typo", jobs.SearchQuery{Q: "engneer"}, 1}, // a dropped letter of "engineer" (FR-318)
		{"relevance", jobs.SearchQuery{Q: "data analyst", Sort: jobs.SortRelevance}, 1},
		{"keyword remote", jobs.SearchQuery{Q: "flutter", IsRemote: ptr(true)}, 1},
		{"city and type", jobs.SearchQuery{City: ptr("Bandung"),
			EmploymentTypes: []domain.EmploymentType{domain.EmploymentInternship}}, 1},
		{"level salary sort", jobs.SearchQuery{ExperienceLevels: []domain.ExperienceLevel{domain.LevelEntry},
			SalaryMin: ptr(int64(5000000)), Sort: jobs.SortSalary}, 1},
		{"province newest", jobs.SearchQuery{Province: ptr("DKI Jakarta"), Sort: jobs.SortPosted}, 1},
		{"type page 5", jobs.SearchQuery{EmploymentTypes: []domain.EmploymentType{domain.EmploymentFullTime}}, 5},
		{"keyword and filters", jobs.SearchQuery{Q: "marketing", City: ptr("Surabaya"),
			EmploymentTypes: []domain.EmploymentType{domain.EmploymentInternship}}, 1},
		{"per_page 100", jobs.SearchQuery{PerPage: jobs.MaxPerPage}, 1},
		{"deep page", jobs.SearchQuery{}, 40},
		{"past the end", jobs.SearchQuery{Q: "intern"}, 1000},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			q := c.q
			if q.Sort == "" {
				q.Sort = jobs.SortPosted
			}
			perPage := q.PerPage
			if perPage == 0 {
				perPage = jobs.DefaultPerPage
			}
			f := jobs.SearchFilter{SearchQuery: q, Today: today, Limit: perPage, Offset: (c.page - 1) * perPage}
			// What Search runs: the page, and the count when the page is past the end.
			run := func() (int, int64) {
				hits, total, err := store.SearchJobs(ctx, f)
				if err != nil {
					t.Fatal(err)
				}
				if len(hits) == 0 && f.Offset > 0 {
					if total, err = store.CountJobs(ctx, f); err != nil {
						t.Fatal(err)
					}
				}
				return len(hits), total
			}
			for range nfr109Warmups {
				run()
			}
			hits, total := run()
			if total == 0 {
				t.Fatalf("no match: the case does not exercise the search (hits %d)", hits)
			}
			times := make([]time.Duration, 0, nfr109Runs)
			for range nfr109Runs {
				start := time.Now()
				run()
				times = append(times, time.Since(start))
			}
			slices.Sort(times)
			p95 := times[(len(times)*95+99)/100-1]
			t.Logf("p95 %v (max %v, %d hits of %d)", p95, times[len(times)-1], hits, total)
			if p95 >= nfr109Budget {
				t.Errorf("p95 %v, want < %v (NFR-109)", p95, nfr109Budget)
			}
		})
	}
}
