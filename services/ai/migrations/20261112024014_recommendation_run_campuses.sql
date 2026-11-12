-- The campuses that verified the seeker when the list was generated, so a
-- campus-only job posting invalidates only the lists of that campus's
-- students (S13, ADR-0025 §12).

-- +goose Up
ALTER TABLE recommendation_runs ADD COLUMN campus_org_ids uuid[] NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE recommendation_runs DROP COLUMN campus_org_ids;
