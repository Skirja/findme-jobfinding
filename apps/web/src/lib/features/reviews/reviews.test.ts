import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { logValueLabel } from '#lib/features/admin/labels.js';
import { canReport } from '#lib/features/report/errors.js';
import { m } from '#lib/paraglide/messages.js';
import {
	reviewBlock,
	reviewBlockMessage,
	reviewErrorMessage,
	reviewFieldMessage,
	reviewerView
} from './errors';
import { ratingCategoryLabel, ratingLabel, reviewStatusLabel, starsLabel } from './labels';
import {
	adminReviewQuery,
	adminReviewSearch,
	canApproveReview,
	canRejectReview,
	parseAdminReviewFilter,
	parseReviewPage,
	REVIEW_PER_PAGE,
	REVIEW_STATUSES,
	reviewListQuery,
	reviewsPath
} from './params';
import {
	BODY_MAX,
	BODY_MIN,
	emptyReview,
	RATING_KEYS,
	rejectReviewBody,
	rejectReviewSchema,
	reviewBody,
	reviewSchema,
	TITLE_MAX,
	type ReviewForm
} from './schemas';
import { distributionRows, formatAverage } from './summary';
import type { CompanyReviewSummary } from './types';

const ID = '0192a3b4-0000-7000-8000-000000000001';
const ORG = '0192a3b4-0000-7000-8000-0000000000aa';
const sp = (q: string) => new URLSearchParams(q);

const valid = (over: Partial<ReviewForm> = {}): ReviewForm => ({
	rating_overall: 4,
	rating_culture: 5,
	rating_compensation: 3,
	rating_work_life_balance: 4,
	title: '',
	body: 'Mentor yang sabar dan proyek yang nyata.',
	...over
});

function err(status: number, code: string, extra: Partial<{ retryAfter: number }> = {}) {
	return new ApiError({ status, code, message: code, retryAfter: extra.retryAfter ?? null });
}

// TC-REVIEW-1101 (ADR-0032 §3): the review form mirrors CompanyReviewCreate.
describe('TC-REVIEW-1101 review form', () => {
	it('requires the four ratings as whole numbers 1..5', () => {
		expect(RATING_KEYS).toEqual([
			'rating_overall',
			'rating_culture',
			'rating_compensation',
			'rating_work_life_balance'
		]);
		expect(reviewSchema.safeParse(valid()).success).toBe(true);
		for (const key of RATING_KEYS) {
			for (const bad of [0, 6, 2.5]) {
				expect(reviewSchema.safeParse(valid({ [key]: bad })).success).toBe(false);
			}
			for (const ok of [1, 5]) {
				expect(reviewSchema.safeParse(valid({ [key]: ok })).success).toBe(true);
			}
		}
	});

	it('starts with no star chosen, which does not validate', () => {
		const e = emptyReview();
		for (const key of RATING_KEYS) expect(e[key]).toBe(0);
		expect(e.title).toBe('');
		expect(e.body).toBe('');
		expect(reviewSchema.safeParse(e).success).toBe(false);
	});

	it('takes an optional title of at most 120 characters', () => {
		expect(TITLE_MAX).toBe(120);
		expect(reviewSchema.safeParse(valid({ title: 'x'.repeat(TITLE_MAX) })).success).toBe(true);
		expect(reviewSchema.safeParse(valid({ title: 'x'.repeat(TITLE_MAX + 1) })).success).toBe(false);
		// Code points, as the server counts them.
		expect(reviewSchema.safeParse(valid({ title: '😀'.repeat(TITLE_MAX) })).success).toBe(true);
	});

	it('requires a body of 20..5000 characters after trim', () => {
		expect([BODY_MIN, BODY_MAX]).toEqual([20, 5000]);
		expect(reviewSchema.safeParse(valid({ body: 'x'.repeat(BODY_MIN) })).success).toBe(true);
		expect(reviewSchema.safeParse(valid({ body: 'x'.repeat(BODY_MIN - 1) })).success).toBe(false);
		expect(
			reviewSchema.safeParse(valid({ body: `   ${'x'.repeat(BODY_MIN - 1)}    ` })).success
		).toBe(false);
		expect(reviewSchema.safeParse(valid({ body: 'x'.repeat(BODY_MAX) })).success).toBe(true);
		expect(reviewSchema.safeParse(valid({ body: 'x'.repeat(BODY_MAX + 1) })).success).toBe(false);
	});

	it('sends the ratings, the body trimmed and the title trimmed (left out when blank)', () => {
		expect(
			reviewBody(valid({ title: '   ', body: '  Tempat belajar yang sangat baik.  ' }))
		).toEqual({
			rating_overall: 4,
			rating_culture: 5,
			rating_compensation: 3,
			rating_work_life_balance: 4,
			body: 'Tempat belajar yang sangat baik.'
		});
		expect(reviewBody(valid({ title: ' Magang seru ' })).title).toBe('Magang seru');
	});
});

// TC-REVIEW-1101 (ADR-0032 §1, §2, §7): who sees the form and the refusals shown in its place.
describe('TC-REVIEW-1101 who may write a review', () => {
	it('offers the form to a seeker, a sign-in link to visitors and nothing to other roles', () => {
		expect(reviewerView({ status: 'authenticated', role: 'seeker' })).toBe('form');
		expect(reviewerView({ status: 'anonymous', role: null })).toBe('sign_in');
		expect(reviewerView({ status: 'loading', role: null })).toBe('none');
		for (const role of ['employer', 'campus', 'admin'] as const) {
			expect(reviewerView({ status: 'authenticated', role })).toBe('none');
		}
	});

	it('turns 403 FORBIDDEN and 409 DUPLICATE_RESOURCE into a message in place of the form', () => {
		expect(reviewBlock(err(403, 'FORBIDDEN'))).toBe('not_eligible');
		expect(reviewBlock(err(409, 'DUPLICATE_RESOURCE'))).toBe('duplicate');
		expect(reviewBlock(err(429, 'RATE_LIMITED'))).toBeNull();
		expect(reviewBlock(err(422, 'VALIDATION_FAILED'))).toBeNull();
		expect(reviewBlock(new Error('x'))).toBeNull();
		expect(reviewBlockMessage('not_eligible')).toBe(m.review_blocked_not_eligible());
		expect(reviewBlockMessage('duplicate')).toBe(m.review_blocked_duplicate());
	});

	it('words other failures', () => {
		expect(reviewErrorMessage(err(429, 'RATE_LIMITED', { retryAfter: 30 }))).toBe(
			m.review_err_rate_limited({ seconds: 30 })
		);
		expect(reviewErrorMessage(err(429, 'RATE_LIMITED'))).toBe(m.review_err_rate_limited_short());
		expect(reviewErrorMessage(err(404, 'NOT_FOUND'))).toBe(m.review_err_not_found());
		expect(reviewErrorMessage(err(422, 'VALIDATION_FAILED'))).toBe(m.state_form_error());
		expect(reviewErrorMessage(new Error('x'))).toBe(m.review_err_generic());
	});

	it('translates field errors of the server', () => {
		expect(reviewFieldMessage('body', 'too_short', 'x')).toBe(
			m.review_v_body({ min: BODY_MIN, max: BODY_MAX })
		);
		expect(reviewFieldMessage('title', 'too_long', 'x')).toBe(m.review_v_title({ max: TITLE_MAX }));
		expect(reviewFieldMessage('rating_culture', 'out_of_range', 'x')).toBe(m.review_v_rating());
		expect(reviewFieldMessage('other', 'invalid', 'server says')).toBe('server says');
	});
});

// TC-REVIEW-1102 (ADR-0032 §4, §7): the public list pages in the URL and asks for approved rows.
describe('TC-REVIEW-1102 public review list', () => {
	it('reads the page from the URL and drops a value the API would refuse', () => {
		expect(parseReviewPage(sp(''))).toBe(1);
		expect(parseReviewPage(sp('page=3'))).toBe(3);
		for (const bad of ['0', '-1', 'abc', '1.5', '99999999999']) {
			expect(parseReviewPage(sp(`page=${bad}`))).toBe(1);
		}
	});

	it('builds the page links and the API query (10 per page)', () => {
		expect(REVIEW_PER_PAGE).toBe(10);
		expect(reviewsPath('acme', 1)).toBe('/organizations/acme/reviews');
		expect(reviewsPath('acme', 4)).toBe('/organizations/acme/reviews?page=4');
		expect(reviewListQuery(2)).toEqual({ page: 2, per_page: 10 });
	});

	it('offers "Report" on a review to every signed-in user and never to visitors', () => {
		const target = { type: 'company_review', id: ID } as const;
		expect(canReport({ signedIn: false, userId: null, organizationId: null }, target)).toBe(false);
		expect(canReport({ signedIn: true, userId: ID, organizationId: null }, target)).toBe(true);
		expect(canReport({ signedIn: true, userId: null, organizationId: ORG }, target)).toBe(true);
	});
});

// TC-REVIEW-1103 (ADR-0032 §4): the rating summary.
describe('TC-REVIEW-1103 rating summary', () => {
	const summary: CompanyReviewSummary = {
		count: 4,
		average_overall: 4.3,
		average_culture: 4,
		average_compensation: 3.5,
		average_work_life_balance: null,
		distribution: { '1': 0, '2': 1, '3': 0, '4': 1, '5': 2 }
	};

	it('lists the 1-5 distribution from five stars down with its share', () => {
		expect(distributionRows(summary)).toEqual([
			{ stars: 5, count: 2, percent: 50 },
			{ stars: 4, count: 1, percent: 25 },
			{ stars: 3, count: 0, percent: 0 },
			{ stars: 2, count: 1, percent: 25 },
			{ stars: 1, count: 0, percent: 0 }
		]);
		expect(
			distributionRows({
				...summary,
				count: 0,
				distribution: { '1': 0, '2': 0, '3': 0, '4': 0, '5': 0 }
			}).every((r) => r.percent === 0)
		).toBe(true);
	});

	it('shows averages with one decimal in the reader language, and a dash for none', () => {
		expect(formatAverage(4.3, 'en')).toBe('4.3');
		expect(formatAverage(4, 'en')).toBe('4.0');
		expect(formatAverage(3.5, 'id')).toBe('3,5');
		expect(formatAverage(null, 'id')).toBe('—');
	});

	it('labels the categories and the stars', () => {
		expect(ratingCategoryLabel('rating_culture')).toBe(m.review_rating_culture());
		expect(ratingCategoryLabel('rating_compensation')).toBe(m.review_rating_compensation());
		expect(ratingCategoryLabel('rating_work_life_balance')).toBe(
			m.review_rating_work_life_balance()
		);
		expect(ratingCategoryLabel('rating_overall')).toBe(m.review_rating_overall());
		expect(starsLabel(3)).toBe(m.review_stars({ count: 3 }));
	});

	// U3 (public-21): a read-only rating is announced as it is shown, not rounded, and an
	// average that does not exist yet is not announced as "0 of 5".
	it('TC-REVIEW-1103 announces a decimal average as shown and no average as not rated', () => {
		expect(ratingLabel(4.3, 'id')).toBe(m.review_stars_average({ value: '4,3' }));
		expect(ratingLabel(4.3, 'en')).toBe(m.review_stars_average({ value: '4.3' }));
		expect(ratingLabel(4, 'id')).toBe(m.review_stars_average({ value: '4,0' }));
		expect(ratingLabel(null, 'id')).toBe(m.review_stars_none());
		expect(ratingLabel(null, 'id')).not.toMatch(/\b0\b/);
	});
});

// TC-REVIEW-1104 (ADR-0032 §5): the admin moderation queue.
describe('TC-REVIEW-1104 moderation queue', () => {
	it('mirrors AdminCompanyReviewStatus and defaults the tab to pending', () => {
		expect(REVIEW_STATUSES).toEqual(['pending', 'approved', 'rejected']);
		expect(parseAdminReviewFilter(sp(''))).toEqual({
			status: 'pending',
			organizationId: '',
			page: 1
		});
		expect(
			parseAdminReviewFilter(sp(`status=approved&organization_id=${ORG.toUpperCase()}&page=2`))
		).toEqual({ status: 'approved', organizationId: ORG, page: 2 });
		expect(parseAdminReviewFilter(sp('status=deleted&organization_id=nope&page=0'))).toEqual({
			status: 'pending',
			organizationId: '',
			page: 1
		});
	});

	it('keeps the filter in a short URL and sends it to the API', () => {
		expect(adminReviewSearch({ status: 'pending', organizationId: '', page: 1 })).toBe('');
		expect(adminReviewSearch({ status: 'rejected', organizationId: ORG, page: 3 })).toBe(
			`?status=rejected&organization_id=${ORG}&page=3`
		);
		expect(adminReviewQuery({ status: 'pending', organizationId: '', page: 1 })).toEqual({
			status: 'pending',
			page: 1,
			per_page: 20
		});
		expect(adminReviewQuery({ status: 'approved', organizationId: ORG, page: 2 })).toEqual({
			status: 'approved',
			organization_id: ORG,
			page: 2,
			per_page: 20
		});
	});

	it('offers approve from pending or rejected, and reject from pending or approved', () => {
		expect(canApproveReview('pending')).toBe(true);
		expect(canApproveReview('rejected')).toBe(true);
		expect(canApproveReview('approved')).toBe(false);
		expect(canRejectReview('pending')).toBe(true);
		expect(canRejectReview('approved')).toBe(true);
		expect(canRejectReview('rejected')).toBe(false);
	});

	it('requires a reject reason of 1..500 characters, sent trimmed', () => {
		expect(rejectReviewSchema.safeParse({ reason: '' }).success).toBe(false);
		expect(rejectReviewSchema.safeParse({ reason: '   ' }).success).toBe(false);
		expect(rejectReviewSchema.safeParse({ reason: 'x'.repeat(500) }).success).toBe(true);
		expect(rejectReviewSchema.safeParse({ reason: 'x'.repeat(501) }).success).toBe(false);
		expect(rejectReviewBody({ reason: '  Ujaran kebencian  ' })).toEqual({
			reason: 'Ujaran kebencian'
		});
	});

	it('labels the statuses', () => {
		expect(reviewStatusLabel('pending')).toBe(m.review_status_pending());
		expect(reviewStatusLabel('approved')).toBe(m.review_status_approved());
		expect(reviewStatusLabel('rejected')).toBe(m.review_status_rejected());
	});
});

describe('TC-REVIEW-1104 moderation log labels', () => {
	it('reads a company review decision in review words', () => {
		expect(logValueLabel('status', 'approved', 'id')).toBe(m.review_status_approved());
		expect(logValueLabel('status', 'rejected', 'id')).toBe(m.review_status_rejected());
		expect(logValueLabel('status', 'pending', 'id')).toBe(m.admin_report_status_pending());
	});
});
