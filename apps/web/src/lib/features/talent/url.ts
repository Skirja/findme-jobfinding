import { param, type Patch, type Values } from '#lib/url-state.svelte.js';
import { CITY_MAX, Q_MAX, TALENT_EMPLOYMENT_TYPES, TALENT_LEVELS, validScore } from './params';
import type { FilterSkill, TalentFilter } from './types';

/** A skill id in the query (a UUID); anything else reads as no skill filter. */
const SKILL_ID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
/** The longest skill name kept in the query, only to show the chosen skill. */
const SKILL_NAME_MAX = 100;
/** No minimum ATS score: below the contract's 0..100, so it never reaches the URL. */
const NO_SCORE = -1;

/**
 * The URL query of the talent pool (FR-361, H-02, TDD §7.5): the keyword, every filter and the
 * page, so a reload, a shared link and the back button restore the search. A skill filter keeps
 * its name next to its id (`skill` + `skill_name`): the master list has no lookup by id, and
 * the name is only shown, never sent. A missing or invalid value reads as no filter.
 */
export const talentParams = {
	q: param.string('', { max: Q_MAX }),
	city: param.string('', { max: CITY_MAX }),
	min_ats: param.number(NO_SCORE, { min: 0, max: 100, integer: true }),
	type: param.enum(['', ...TALENT_EMPLOYMENT_TYPES], ''),
	level: param.enum(['', ...TALENT_LEVELS], ''),
	skill: param.string('', { pattern: SKILL_ID }),
	skill_name: param.string('', { max: SKILL_NAME_MAX }),
	badge: param.string('', { pattern: SKILL_ID }),
	badge_name: param.string('', { max: SKILL_NAME_MAX }),
	page: param.number(1, { min: 1, integer: true })
};

export type TalentParams = typeof talentParams;

function skillOf(id: string, name: string): FilterSkill | null {
	return id && name ? { id, name } : null;
}

/** The search the query describes. */
export function filterFromUrl(v: Values<TalentParams>): TalentFilter {
	return {
		q: v.q,
		skill: skillOf(v.skill, v.skill_name),
		badgeSkill: skillOf(v.badge, v.badge_name),
		minAtsScore: v.min_ats === NO_SCORE ? null : v.min_ats,
		city: v.city,
		employmentType: v.type || null,
		experienceLevel: v.level || null,
		page: v.page
	};
}

/**
 * The query of a search: every param, trimmed; a filter that is not set (or an invalid score)
 * drops its param, and so does the first page.
 */
export function urlPatch(f: TalentFilter): Patch<TalentParams> {
	return {
		q: f.q.trim() || undefined,
		city: f.city.trim() || undefined,
		min_ats: validScore(f.minAtsScore) ? f.minAtsScore : undefined,
		type: f.employmentType ?? undefined,
		level: f.experienceLevel ?? undefined,
		skill: f.skill?.id,
		skill_name: f.skill?.name,
		badge: f.badgeSkill?.id,
		badge_name: f.badgeSkill?.name,
		page: f.page > 1 ? f.page : undefined
	};
}

/** How many filters of the panel narrow the search (the keyword and the page do not count). */
export function activeFilterCount(f: TalentFilter): number {
	return [
		f.city.trim() !== '',
		validScore(f.minAtsScore),
		f.employmentType !== null,
		f.experienceLevel !== null,
		f.skill !== null,
		f.badgeSkill !== null
	].filter(Boolean).length;
}
