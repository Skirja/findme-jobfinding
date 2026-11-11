-- Resume analyses (ERD §9.1, FR-616).

-- name: InsertResumeAnalysis :exec
INSERT INTO resume_analyses (
    id, user_id, resume_id, resume_file_name, resume_checksum_sha256, ats_score, score_breakdown,
    suggestions, keywords_found, keywords_missing, format_issues, language, ai_raw_response, analyzed_at
) VALUES (
    @id, @user_id, @resume_id, @resume_file_name, @resume_checksum_sha256, @ats_score, @score_breakdown,
    @suggestions, @keywords_found, @keywords_missing, @format_issues, @language, @ai_raw_response, @analyzed_at
);

-- name: ListResumeAnalyses :many
SELECT id, user_id, resume_id, resume_file_name, resume_checksum_sha256, ats_score, score_breakdown,
       suggestions, keywords_found, keywords_missing, format_issues, language, analyzed_at
FROM resume_analyses
WHERE user_id = @user_id
  AND (sqlc.narg(resume_id)::uuid IS NULL OR resume_id = sqlc.narg(resume_id)::uuid)
ORDER BY analyzed_at DESC, id DESC
LIMIT @lim OFFSET @off;

-- name: CountResumeAnalyses :one
SELECT count(*)
FROM resume_analyses
WHERE user_id = @user_id
  AND (sqlc.narg(resume_id)::uuid IS NULL OR resume_id = sqlc.narg(resume_id)::uuid);

-- name: GetResumeAnalysis :one
SELECT id, user_id, resume_id, resume_file_name, resume_checksum_sha256, ats_score, score_breakdown,
       suggestions, keywords_found, keywords_missing, format_issues, language, analyzed_at
FROM resume_analyses
WHERE id = @id AND user_id = @user_id;

-- name: DeleteUserResumeAnalyses :exec
DELETE FROM resume_analyses WHERE user_id = @user_id;

-- name: PurgeResumeRawResponses :execrows
UPDATE resume_analyses SET ai_raw_response = NULL
WHERE ai_raw_response IS NOT NULL AND analyzed_at < @before;
