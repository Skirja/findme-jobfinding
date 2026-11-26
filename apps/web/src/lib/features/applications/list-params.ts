import { param } from '#lib/url-state.svelte.js';
import { STATUSES } from './status';

/** An application id in `?selected=` (a UUID); anything else reads as no selection. */
export const APPLICATION_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** A skill id in `?skill=` or `?badge=` (a UUID, like every id of the contract). */
const UUID = APPLICATION_ID;

/** The longest skill name kept in `?badge_name=` (the talent search keeps the same). */
const SKILL_NAME_MAX = 100;

/** A day of the analytics range (`YYYY-MM-DD`). */
const DAY = /^\d{4}-\d{2}-\d{2}$/;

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

/** `min_ats` when no minimum ATS score is set; never written to the URL. */
export const NO_MIN_ATS = -1;

/**
 * The URL query of a job's applicant pipeline (FR-336, FR-340, H-02, design doc §B.10): the
 * status tab, sort, skill and badge filters, minimum ATS score, page, the list or board view and,
 * from 1280px, the previewed application. The contract has no name search, so there is no `q`.
 * The badge skill keeps its name next to its id (`badge_name`, like the talent search): it can
 * be a skill outside the job's, which only listed applicants name, and the board lists none.
 */
export const applicantsParams = {
	status: param.enum(['all', ...STATUSES], 'all'),
	sort: param.enum(['applied_at:desc', 'ats_score:desc'], 'applied_at:desc'),
	skill: param.string('', { max: 36, pattern: UUID }),
	badge: param.string('', { max: 36, pattern: UUID }),
	badge_name: param.string('', { max: SKILL_NAME_MAX }),
	min_ats: param.number(NO_MIN_ATS, { min: 0, max: 100, integer: true }),
	page: param.number(1, { min: 1, integer: true }),
	view: param.enum(['list', 'board'], 'list'),
	selected: param.string('', { max: 36, pattern: APPLICATION_ID })
};

/** The URL query of the employer analytics (H-02): the date range, each bound optional. */
export const analyticsParams = {
	start: param.string('', { max: 10, pattern: DAY }),
	end: param.string('', { max: 10, pattern: DAY })
};
