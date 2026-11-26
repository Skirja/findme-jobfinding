import type { ApplicantsFilter, DateRange, MyApplicationsFilter } from './types';

/** Page size of the seeker's tracker. */
export const MY_PER_PAGE = 10;
/** Page size of the applicant list (the contract allows at most 50). */
export const APPLICANTS_PER_PAGE = 20;

/** `GET /applications` query of the tracker filters (FR-334); "all" sends no status. */
export function myApplicationsQuery(f: MyApplicationsFilter) {
	return {
		...(f.status ? { status: f.status } : {}),
		sort: f.sort,
		page: f.page,
		per_page: MY_PER_PAGE
	};
}

/**
 * `GET /jobs/{job_id}/applicants` query of the pipeline filters (FR-336, FR-340). An empty
 * skill, badge skill or score sends nothing; a score outside 0..100 or not whole is left out
 * (the input shows why).
 */
export function applicantsQuery(f: ApplicantsFilter) {
	return {
		...(f.status ? { status: f.status } : {}),
		sort: f.sort,
		...(f.skillId ? { skill_id: f.skillId } : {}),
		...(validScore(f.minAtsScore) ? { min_ats_score: f.minAtsScore } : {}),
		...(f.badgeSkillId ? { badge_skill_id: f.badgeSkillId } : {}),
		page: f.page,
		per_page: APPLICANTS_PER_PAGE
	};
}

/** Whether a minimum ATS score is a whole number in 0..100. */
export function validScore(v: number | null): v is number {
	return v !== null && Number.isInteger(v) && v >= 0 && v <= 100;
}

const DAY = /^\d{4}-\d{2}-\d{2}$/;

/** Whether `v` is a real calendar day written `YYYY-MM-DD` (not 2026-02-30 or 2026-13-01). */
export function isCalendarDay(v: string): boolean {
	if (!DAY.test(v)) return false;
	const d = new Date(`${v}T00:00:00Z`);
	return !Number.isNaN(d.getTime()) && d.toISOString().slice(0, 10) === v;
}

/** Whether the range can be sent: each bound empty or a date, and the end not before the start. */
export function validRange(r: DateRange): boolean {
	if (r.start !== '' && !isCalendarDay(r.start)) return false;
	if (r.end !== '' && !isCalendarDay(r.end)) return false;
	return r.start === '' || r.end === '' || r.end >= r.start;
}

/** The analytics date query: only the bounds that are set. */
export function rangeQuery(r: DateRange) {
	return {
		...(r.start ? { start_date: r.start } : {}),
		...(r.end ? { end_date: r.end } : {})
	};
}
