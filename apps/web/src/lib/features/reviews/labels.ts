import { m } from '#lib/paraglide/messages.js';
import { formatAverage } from './summary';
import type { AdminCompanyReviewStatus, RatingKey } from './types';

const CATEGORY: Record<RatingKey, () => string> = {
	rating_overall: m.review_rating_overall,
	rating_culture: m.review_rating_culture,
	rating_compensation: m.review_rating_compensation,
	rating_work_life_balance: m.review_rating_work_life_balance
};

export function ratingCategoryLabel(k: RatingKey): string {
	return CATEGORY[k]();
}

const STATUS: Record<AdminCompanyReviewStatus, () => string> = {
	pending: m.review_status_pending,
	approved: m.review_status_approved,
	rejected: m.review_status_rejected
};

export function reviewStatusLabel(s: AdminCompanyReviewStatus): string {
	return STATUS[s]();
}

export function reviewStatusVariant(
	s: AdminCompanyReviewStatus
): 'default' | 'outline' | 'destructive' {
	if (s === 'approved') return 'default';
	if (s === 'pending') return 'outline';
	return 'destructive';
}

/** "3 of 5 stars", for screen readers. */
export function starsLabel(count: number): string {
	return m.review_stars({ count });
}

/**
 * A read-only rating for screen readers, as it is shown (U3, public-21): an average keeps its
 * decimal ("4,3 dari 5 bintang") and a missing one is "not rated yet", never "0 of 5".
 */
export function ratingLabel(value: number | null, locale: string): string {
	if (value === null) return m.review_stars_none();
	return m.review_stars_average({ value: formatAverage(value, locale) });
}
