import { z } from 'zod';
import { reasonBody, reasonSchema, type ReasonForm } from '#lib/features/admin/schemas.js';
import { m } from '#lib/paraglide/messages.js';
import type { CompanyReviewCreate, RatingKey } from './types';

/** `CompanyReviewCreate` limits (ADR-0032 §3). */
export const TITLE_MAX = 120;
export const BODY_MIN = 20;
export const BODY_MAX = 5000;

/** The rating fields in the order the form and the summary show them. */
export const RATING_KEYS: RatingKey[] = [
	'rating_overall',
	'rating_culture',
	'rating_compensation',
	'rating_work_life_balance'
];

/** Characters as the server counts them (code points; an emoji is one). */
export function charCount(s: string): number {
	return [...s].length;
}

/** `ReviewRating`: a whole number of stars 1..5; 0 is the "not chosen yet" of the form. */
const rating = z
	.number({ error: () => m.review_v_rating() })
	.int({ error: () => m.review_v_rating() })
	.min(1, { error: () => m.review_v_rating() })
	.max(5, { error: () => m.review_v_rating() });

/**
 * The review form, mirroring `CompanyReviewCreate`: four required ratings, an optional title
 * of at most 120 characters as sent, and a body of 20..5000 characters (at most 5000 as sent,
 * at least 20 after trim).
 */
export const reviewSchema = z.object({
	rating_overall: rating,
	rating_culture: rating,
	rating_compensation: rating,
	rating_work_life_balance: rating,
	title: z.string().refine((s) => charCount(s) <= TITLE_MAX, {
		error: () => m.review_v_title({ max: TITLE_MAX })
	}),
	body: z.string().refine((s) => charCount(s) <= BODY_MAX && charCount(s.trim()) >= BODY_MIN, {
		error: () => m.review_v_body({ min: BODY_MIN, max: BODY_MAX })
	})
});

export type ReviewForm = z.infer<typeof reviewSchema>;

/** A blank review: no star chosen yet. */
export function emptyReview(): ReviewForm {
	return {
		rating_overall: 0,
		rating_culture: 0,
		rating_compensation: 0,
		rating_work_life_balance: 0,
		title: '',
		body: ''
	};
}

/** The body as sent: body and title trimmed, the title left out when blank. */
export function reviewBody(f: ReviewForm): CompanyReviewCreate {
	const title = f.title.trim();
	return {
		rating_overall: f.rating_overall,
		rating_culture: f.rating_culture,
		rating_compensation: f.rating_compensation,
		rating_work_life_balance: f.rating_work_life_balance,
		...(title ? { title } : {}),
		body: f.body.trim()
	};
}

/** `RejectCompanyReviewRequest`: the shared `ModerationReason` (1..500). */
export const rejectReviewSchema = reasonSchema;
export type RejectReviewForm = ReasonForm;

/** The reject body as sent: the reason trimmed. */
export function rejectReviewBody(f: RejectReviewForm) {
	return reasonBody(f);
}
