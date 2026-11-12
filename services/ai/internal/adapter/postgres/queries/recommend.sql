-- Job recommendations and regeneration runs (ERD §9.5–9.6, FR-601–FR-607,
-- ADR-0025).

-- name: GetRecommendationRun :one
SELECT user_id, profile_hash, generated_at, invalidated_at, campus_org_ids
FROM recommendation_runs
WHERE user_id = @user_id;

-- name: UpsertRecommendationRun :exec
INSERT INTO recommendation_runs (user_id, profile_hash, generated_at, invalidated_at, campus_org_ids)
VALUES (@user_id, @profile_hash, @generated_at, NULL, @campus_org_ids::uuid[])
ON CONFLICT (user_id) DO UPDATE
SET profile_hash = EXCLUDED.profile_hash, generated_at = EXCLUDED.generated_at,
    campus_org_ids = EXCLUDED.campus_org_ids,
    -- A job posted after this regeneration started keeps the run stale.
    invalidated_at = CASE
        WHEN recommendation_runs.invalidated_at > EXCLUDED.generated_at THEN recommendation_runs.invalidated_at
    END;

-- name: DeleteStaleRecommendations :exec
-- Removes the non-dismissed rows of jobs that left the list and the
-- dismissed rows of jobs that are gone.
DELETE FROM job_recommendations
WHERE user_id = @user_id
  AND ((NOT is_dismissed AND NOT (job_id = ANY(@keep_job_ids::uuid[])))
       OR job_id = ANY(@drop_job_ids::uuid[]));

-- name: UpsertRecommendation :batchexec
-- A job that stays in the list keeps its row id, so ids held by clients
-- and cursors survive a regeneration; a dismissed row is never touched.
INSERT INTO job_recommendations (
    id, user_id, job_id, match_score, match_reasons, matched_skills, gap_skills, job_snapshot, generated_at
) VALUES (
    @id, @user_id, @job_id, @match_score, @match_reasons, @matched_skills, @gap_skills, @job_snapshot, @generated_at
)
ON CONFLICT (user_id, job_id) DO UPDATE
SET match_score = EXCLUDED.match_score, match_reasons = EXCLUDED.match_reasons,
    matched_skills = EXCLUDED.matched_skills, gap_skills = EXCLUDED.gap_skills,
    job_snapshot = EXCLUDED.job_snapshot, generated_at = EXCLUDED.generated_at
WHERE NOT job_recommendations.is_dismissed;

-- name: ListRecommendations :many
SELECT id, user_id, job_id, match_score, match_reasons, matched_skills, gap_skills, job_snapshot, generated_at
FROM job_recommendations
WHERE user_id = @user_id AND NOT is_dismissed
ORDER BY match_score DESC, id;

-- name: ListDismissedJobIDs :many
SELECT job_id FROM job_recommendations WHERE user_id = @user_id AND is_dismissed;

-- name: DeleteRecommendations :exec
DELETE FROM job_recommendations WHERE user_id = @user_id AND id = ANY(@ids::uuid[]);

-- name: DismissRecommendation :execrows
UPDATE job_recommendations SET is_dismissed = true WHERE id = @id AND user_id = @user_id;

-- name: InvalidateRecommendationRuns :exec
UPDATE recommendation_runs SET invalidated_at = @posted_at
WHERE generated_at < @posted_at AND invalidated_at IS NULL;

-- name: InvalidateCampusRecommendationRuns :exec
-- A campus-only posting concerns only the students of its campus.
UPDATE recommendation_runs SET invalidated_at = @posted_at
WHERE generated_at < @posted_at AND invalidated_at IS NULL AND @campus_id::uuid = ANY(campus_org_ids);

-- name: DeleteUserRecommendations :exec
DELETE FROM job_recommendations WHERE user_id = @user_id;

-- name: DeleteUserRecommendationRun :exec
DELETE FROM recommendation_runs WHERE user_id = @user_id;

-- name: PurgeRecommendations :execrows
DELETE FROM job_recommendations WHERE NOT is_dismissed AND generated_at < @before;

-- name: PurgeRecommendationRuns :execrows
DELETE FROM recommendation_runs WHERE generated_at < @before;

-- name: ListOldDismissed :many
SELECT id, job_id FROM job_recommendations
WHERE is_dismissed AND generated_at < @before AND id > @after_id
ORDER BY id
LIMIT @lim;

-- name: DeleteDismissedByIDs :exec
DELETE FROM job_recommendations WHERE is_dismissed AND id = ANY(@ids::uuid[]);
