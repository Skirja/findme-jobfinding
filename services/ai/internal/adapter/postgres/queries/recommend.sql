-- Job recommendations and regeneration runs (ERD §9.5–9.6, FR-601–FR-607,
-- ADR-0025).

-- name: GetRecommendationRun :one
SELECT user_id, profile_hash, generated_at, invalidated_at
FROM recommendation_runs
WHERE user_id = @user_id;

-- name: UpsertRecommendationRun :exec
INSERT INTO recommendation_runs (user_id, profile_hash, generated_at, invalidated_at)
VALUES (@user_id, @profile_hash, @generated_at, NULL)
ON CONFLICT (user_id) DO UPDATE
SET profile_hash = EXCLUDED.profile_hash, generated_at = EXCLUDED.generated_at,
    -- A job posted after this regeneration started keeps the run stale.
    invalidated_at = CASE
        WHEN recommendation_runs.invalidated_at > EXCLUDED.generated_at THEN recommendation_runs.invalidated_at
    END;

-- name: DeleteActiveRecommendations :exec
DELETE FROM job_recommendations
WHERE user_id = @user_id AND (NOT is_dismissed OR job_id = ANY(@drop_job_ids::uuid[]));

-- name: InsertRecommendation :exec
INSERT INTO job_recommendations (
    id, user_id, job_id, match_score, match_reasons, matched_skills, gap_skills, job_snapshot, generated_at
) VALUES (
    @id, @user_id, @job_id, @match_score, @match_reasons, @matched_skills, @gap_skills, @job_snapshot, @generated_at
)
ON CONFLICT (user_id, job_id) DO NOTHING;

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

-- name: DeleteUserRecommendations :exec
DELETE FROM job_recommendations WHERE user_id = @user_id;

-- name: DeleteUserRecommendationRun :exec
DELETE FROM recommendation_runs WHERE user_id = @user_id;

-- name: PurgeRecommendations :execrows
DELETE FROM job_recommendations WHERE NOT is_dismissed AND generated_at < @before;

-- name: PurgeRecommendationRuns :execrows
DELETE FROM recommendation_runs WHERE generated_at < @before;
