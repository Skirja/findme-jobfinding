import type { CompanyReviewSummary } from './types';

export interface DistributionRow {
	stars: 1 | 2 | 3 | 4 | 5;
	count: number;
	/** Share of all approved reviews, a whole percent. */
	percent: number;
}

/** The 1-5 distribution of `rating_overall`, five stars first (FR-1103). */
export function distributionRows(summary: CompanyReviewSummary): DistributionRow[] {
	return ([5, 4, 3, 2, 1] as const).map((stars) => {
		const count = summary.distribution[String(stars) as '1' | '2' | '3' | '4' | '5'];
		return {
			stars,
			count,
			percent: summary.count > 0 ? Math.round((count / summary.count) * 100) : 0
		};
	});
}

/** An average with one decimal in the reader's language, or "—" when there is none. */
export function formatAverage(value: number | null, locale: string): string {
	if (value === null) return '—';
	return new Intl.NumberFormat(locale === 'en' ? 'en-GB' : 'id-ID', {
		minimumFractionDigits: 1,
		maximumFractionDigits: 1
	}).format(value);
}

/** The day a review was written, in the reader's time zone and language. */
export function formatReviewDate(iso: string, locale: string): string {
	return new Intl.DateTimeFormat(locale === 'en' ? 'en-GB' : 'id-ID', {
		dateStyle: 'medium'
	}).format(new Date(iso));
}
