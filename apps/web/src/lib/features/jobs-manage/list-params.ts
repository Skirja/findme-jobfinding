import { param } from '#lib/url-state.svelte.js';
import type { JobStatus, MyJobsSort } from './types';

export const JOB_STATUSES = [
	'draft',
	'active',
	'closed',
	'expired'
] as const satisfies readonly JobStatus[];
export const MY_JOBS_SORTS = [
	'posted_at:desc',
	'application_count:desc'
] as const satisfies readonly MyJobsSort[];

/**
 * The URL query of "Lowongan saya" (FR-306, H-02, TDD §7.5): the status tab (`all` when absent),
 * the sort and the page.
 */
export const myJobsParams = {
	status: param.enum(['all', ...JOB_STATUSES], 'all'),
	sort: param.enum(MY_JOBS_SORTS, 'posted_at:desc'),
	page: param.number(1, { min: 1, integer: true })
};
