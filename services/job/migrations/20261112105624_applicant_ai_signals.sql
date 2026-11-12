-- The AI signals of the applicant search projection (ERD §6.6; slice S14,
-- ADR-0026 §9). ats_analyzed_at is the analyzed_at of the applied resume
-- analysis, so an older analysis delivered late is ignored.

-- +goose Up
ALTER TABLE applicant_search_projection ADD COLUMN ats_analyzed_at timestamptz;

-- +goose Down
ALTER TABLE applicant_search_projection DROP COLUMN ats_analyzed_at;
