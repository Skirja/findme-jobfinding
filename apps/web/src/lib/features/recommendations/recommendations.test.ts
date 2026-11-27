import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import { recommendationErrorMessage, skillGapErrorMessage } from './errors';
import { scoreBand, scoreText } from './labels';
import { withoutRecommendation, type RecommendationPages } from './queries';
import { MIN_SCORE_OPTIONS, parseMinScore, recommendationQuerySchema } from './schemas';
import type { Recommendation } from './types';

const err = (
	code: string,
	status = 422,
	extra: Partial<ConstructorParameters<typeof ApiError>[0]> = {}
) => new ApiError({ status, code, message: code, ...extra });

function rec(id: string, score: number): Recommendation {
	return {
		id,
		match_score: score,
		match_reasons: [],
		matched_skills: [],
		gap_skills: [],
		generated_at: '2026-11-12T00:00:00Z',
		job: {
			id: `job-${id}`,
			slug: `job-${id}`,
			title: 'Frontend Intern',
			organization: { id: 'org', type: 'company', name: 'Acme', logo_url: null, verified: true },
			employment_type: 'internship',
			experience_level: 'internship',
			location_city: 'Jakarta',
			location_province: null,
			is_remote: false,
			salary_min: null,
			salary_max: null,
			status: 'active',
			visibility: 'public'
		}
	};
}

// TC-AI-602 (web): the list query mirrors the contract (limit 1–50, min_score 0–100).
describe('recommendationQuerySchema', () => {
	it('defaults to limit 10 and min_score 50', () => {
		expect(recommendationQuerySchema.parse({})).toEqual({ limit: 10, min_score: 50 });
	});
	it('refuses values outside the contract', () => {
		for (const q of [{ limit: 0 }, { limit: 51 }, { min_score: -1 }, { min_score: 101 }]) {
			expect(recommendationQuerySchema.safeParse(q).success).toBe(false);
		}
		expect(recommendationQuerySchema.safeParse({ limit: 50, min_score: 0 }).success).toBe(true);
	});
	it('reads the minimum score from the URL, falling back to the default', () => {
		expect(parseMinScore('70')).toBe(70);
		expect(parseMinScore(null)).toBe(50);
		expect(parseMinScore('abc')).toBe(50);
		expect(parseMinScore('150')).toBe(50);
		// Only the offered options, so one filter button is always pressed.
		expect(parseMinScore('33')).toBe(50);
		expect(parseMinScore('0')).toBe(0);
		expect(MIN_SCORE_OPTIONS).toContain(parseMinScore(null));
	});
});

// TC-AI-602 (web): the score badge band.
describe('scoreBand', () => {
	it('bands the match score', () => {
		expect(scoreBand(85)).toBe('high');
		expect(scoreBand(75)).toBe('high');
		expect(scoreBand(74.99)).toBe('medium');
		expect(scoreBand(50)).toBe('medium');
		expect(scoreBand(49.5)).toBe('low');
	});
	it('never shows a score above the real one', () => {
		expect(scoreText(49.6)).toBe('49');
		expect(scoreText(87.5)).toBe('87');
		expect(scoreText(100)).toBe('100');
	});
});

// TC-AI-605 (web): a dismissed recommendation leaves every cached page at once.
describe('withoutRecommendation', () => {
	it('removes the item from all pages', () => {
		const data: RecommendationPages = {
			pageParams: [null, 'c1'],
			pages: [
				{
					items: [rec('a', 90), rec('b', 80)],
					meta: { next_cursor: 'c1', has_more: true, limit: 2 }
				},
				{ items: [rec('c', 70)], meta: { next_cursor: null, has_more: false, limit: 2 } }
			]
		};
		const out = withoutRecommendation(data, 'b');
		expect(out?.pages[0].items.map((r) => r.id)).toEqual(['a']);
		expect(out?.pages[1].items.map((r) => r.id)).toEqual(['c']);
		expect(withoutRecommendation(undefined, 'b')).toBeUndefined();
	});
});

// TC-AI-606 (web): failures are worded for the seeker.
describe('recommendationErrorMessage', () => {
	it('words the service errors', () => {
		expect(recommendationErrorMessage(err('SERVICE_UNAVAILABLE', 503, { retryAfter: 30 }))).toBe(
			m.rec_err_busy({ seconds: 30 })
		);
		expect(recommendationErrorMessage(err('NOT_FOUND', 404))).toBe(m.rec_err_gone());
		expect(recommendationErrorMessage(err('ROLE_NOT_ALLOWED', 403))).toBe(m.rec_err_role());
		expect(recommendationErrorMessage(err('RATE_LIMITED', 429, { retryAfter: 5 }))).toBe(
			m.state_error_rate_limited({ seconds: 5 })
		);
		expect(recommendationErrorMessage(err('NETWORK_ERROR', 0))).toBe(m.rec_err_network());
		expect(recommendationErrorMessage(new Error('x'))).toBe(m.rec_err_generic());
	});
});

// TC-AI-621 (web): a skill gap 404 says the job closed, not the recommendation.
describe('skillGapErrorMessage', () => {
	it('words a missing job', () => {
		expect(skillGapErrorMessage(err('NOT_FOUND', 404))).toBe(m.rec_gap_err_gone());
		expect(skillGapErrorMessage(err('ROLE_NOT_ALLOWED', 403))).toBe(m.rec_err_role());
	});
});
