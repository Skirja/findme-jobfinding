import { param } from '#lib/url-state.svelte.js';
import { STATUSES } from './status';

/** An application id in `?selected=` (a UUID); anything else reads as no selection. */
export const APPLICATION_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/**
 * The URL query of the seeker's applications (FR-334, seeker-08, TDD §7.5): the status tab
 * (`all` when absent), the sort, the page and, from 1280px, the previewed application.
 */
export const myApplicationsParams = {
	status: param.enum(['all', ...STATUSES], 'all'),
	sort: param.enum(['applied_at:desc', 'status_updated_at:desc'], 'applied_at:desc'),
	page: param.number(1, { min: 1, integer: true }),
	selected: param.string('', { max: 36, pattern: APPLICATION_ID })
};
