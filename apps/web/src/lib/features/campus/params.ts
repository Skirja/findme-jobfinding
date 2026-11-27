import { param } from '#lib/url-state.svelte.js';
import { STATUSES } from './labels';

/** An affiliation id in `?selected=` (a UUID); anything else reads as no selection. */
const AFFILIATION_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** The search box of the student list allows 100 characters. */
export const STUDENT_QUERY_MAX = 100;

/** The tabs of the student list: one per affiliation status, then all of them. */
export const STUDENT_TABS = [...STATUSES, 'all'] as const;

export type StudentTab = (typeof STUDENT_TABS)[number];

/**
 * The URL query of the campus student list (FR-801, FR-803, campus-admin-04, TDD §7.5): the
 * status tab (the verification queue when absent), the name or student number search, the page
 * and the student whose details and evidence are open.
 */
export const campusStudentsParams = {
	status: param.enum(STUDENT_TABS, 'pending'),
	q: param.string('', { max: STUDENT_QUERY_MAX }),
	page: param.number(1, { min: 1, integer: true }),
	selected: param.string('', { max: 36, pattern: AFFILIATION_ID })
};
