import type { components } from '#lib/api/schema.js';

type S = components['schemas'];

export type JobListItem = S['JobListItem'];
export type JobDetail = S['JobDetail'];
export type JobOrganization = S['JobOrganization'];
export type SimilarJob = S['SimilarJob'];
export type PageMeta = S['PageMeta'];
export type EmploymentType = S['JobEmploymentType'];
export type ExperienceLevel = S['JobExperienceLevel'];
export type SearchSort = 'posted_at:desc' | 'salary:desc' | 'relevance';

/** A page of search results. */
export interface SearchPage {
	items: JobListItem[];
	meta: PageMeta;
}
