import { m } from '#lib/paraglide/messages.js';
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
