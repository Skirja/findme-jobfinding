-- name: UpsertPlatformStats :exec
-- One row per stat_date; a later run for the same date replaces it
-- (ADR-0030 §4).
INSERT INTO platform_stats (stat_date, total_users, total_seekers, total_employers, total_organizations,
                            total_jobs, total_active_jobs, total_applications, revenue_idr, extra_stats)
VALUES (@stat_date, @total_users, @total_seekers, @total_employers, @total_organizations,
        @total_jobs, @total_active_jobs, @total_applications, @revenue_idr, @extra_stats)
ON CONFLICT (stat_date) DO UPDATE
SET total_users         = EXCLUDED.total_users,
    total_seekers       = EXCLUDED.total_seekers,
    total_employers     = EXCLUDED.total_employers,
    total_organizations = EXCLUDED.total_organizations,
    total_jobs          = EXCLUDED.total_jobs,
    total_active_jobs   = EXCLUDED.total_active_jobs,
    total_applications  = EXCLUDED.total_applications,
    revenue_idr         = EXCLUDED.revenue_idr,
    extra_stats         = EXCLUDED.extra_stats;

-- name: ListPlatformStats :many
SELECT stat_date, total_users, total_seekers, total_employers, total_organizations,
       total_jobs, total_active_jobs, total_applications, revenue_idr, extra_stats
FROM platform_stats
WHERE stat_date BETWEEN @from_date::date AND @to_date::date
ORDER BY stat_date;
