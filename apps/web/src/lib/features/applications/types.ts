import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type ApplicationStatus = S['ApplicationStatus'];
export type TargetStatus = S['TargetStatus'];
export type ApplyRequest = S['ApplyRequest'];
export type ApplicationCreated = S['ApplicationCreated'];
export type MyApplication = S['MyApplication'];
export type MyApplicationDetail = S['MyApplicationDetail'];
export type Applicant = S['Applicant'];
export type ApplicationStatusChange = S['ApplicationStatusChange'];
export type PageMeta = S['PageMeta'];
export type ListingAnalytics = S['ListingAnalytics'];
export type FunnelAnalytics = S['FunnelAnalytics'];
export type OrganizationAnalytics = S['OrganizationAnalytics'];
export type StatusCounts = S['StatusCounts'];
export type MyApplicationsSort = components['parameters']['MyApplicationsSort'];
export type ApplicantsSort = components['parameters']['ApplicantsSort'];

/** A page of the seeker's applications. */
export interface MyApplicationPage {
	items: MyApplication[];
	meta: PageMeta;
}

/** A page of a job's applicants. */
export interface ApplicantPage {
	items: Applicant[];
	meta: PageMeta;
}

/** The filters of the seeker's tracker (FR-334). */
export interface MyApplicationsFilter {
	status: ApplicationStatus | null;
	sort: MyApplicationsSort;
	page: number;
}

/** The filters of a job's applicant list (FR-336, FR-340). */
export interface ApplicantsFilter {
	status: ApplicationStatus | null;
	sort: ApplicantsSort;
	skillId: string | null;
	minAtsScore: number | null;
	/** Applicants holding an AI skill badge for this skill. */
	badgeSkillId: string | null;
	page: number;
}

/** The date range of the analytics dashboard (`YYYY-MM-DD`, or empty for no bound). */
export interface DateRange {
	start: string;
	end: string;
}
