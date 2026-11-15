import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type PublicCompanyReview = S['PublicCompanyReview'];
export type MyCompanyReview = S['MyCompanyReview'];
export type CompanyReviewCreate = S['CompanyReviewCreate'];
export type CompanyReviewSummary = S['CompanyReviewSummary'];
export type OrganizationReviews = S['OrganizationReviews'];
export type AdminCompanyReview = S['AdminCompanyReview'];
export type AdminCompanyReviewStatus = S['AdminCompanyReviewStatus'];
export type PageMeta = S['PageMeta'];

/** The four rating fields of a review (FR-1103). */
export type RatingKey =
	'rating_overall' | 'rating_culture' | 'rating_compensation' | 'rating_work_life_balance';

/** A page of approved reviews with the summary over all of them (ADR-0032 §4). */
export interface ReviewPage {
	summary: CompanyReviewSummary;
	reviews: PublicCompanyReview[];
	meta: PageMeta;
}

/** The moderation queue state in the URL (ADR-0032 §5). */
export interface AdminReviewFilter {
	status: AdminCompanyReviewStatus;
	organizationId: string;
	page: number;
}

/** What the review area offers the viewer (ADR-0032 §7). */
export type ReviewerView = 'form' | 'sign_in' | 'none';

/** A refusal shown in place of the form: not eligible (403) or already reviewed (409). */
export type ReviewBlock = 'not_eligible' | 'duplicate';
