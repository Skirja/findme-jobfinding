import type {
	CandidateInvitation,
	EmploymentType,
	ExperienceLevel,
	InvitationStatus,
	TalentFilter
} from './types';

/** The job preferences a candidate can be filtered by (`GET /talent-pool`). */
export const TALENT_EMPLOYMENT_TYPES = [
	'internship',
	'full_time',
	'part_time',
	'contract',
	'freelance'
] as const satisfies readonly EmploymentType[];
export const TALENT_LEVELS = [
	'internship',
	'entry_level'
] as const satisfies readonly ExperienceLevel[];

/** Page size of the talent search (the contract allows at most 50). */
export const TALENT_PER_PAGE = 20;
/** Page size of the seeker's invitations. */
export const INVITATIONS_PER_PAGE = 5;
/** Bounds of the text filters (`GET /talent-pool`). */
export const Q_MAX = 100;
export const CITY_MAX = 100;

/** The empty filter: every opted-in candidate. */
export function emptyFilter(): TalentFilter {
	return {
		q: '',
		skill: null,
		badgeSkill: null,
		minAtsScore: null,
		city: '',
		employmentType: null,
		experienceLevel: null,
		page: 1
	};
}

/** Whether a minimum ATS score is a whole number in 0..100. */
export function validScore(v: number | null | undefined): v is number {
	return v != null && Number.isInteger(v) && v >= 0 && v <= 100;
}

/**
 * Whether the minimum ATS score field blocks the search: only a typed, out-of-range value does.
 * A cleared number input (null, or undefined from the binding) means "no minimum".
 */
export function scoreFieldInvalid(v: number | null | undefined): boolean {
	return v != null && !validScore(v);
}

/**
 * `GET /talent-pool` query of the filters (FR-361): blank text, an unset choice and an invalid
 * score send nothing; text is trimmed and cut to the contract's 100 characters.
 */
export function talentQuery(f: TalentFilter) {
	const q = f.q.trim().slice(0, Q_MAX);
	const city = f.city.trim().slice(0, CITY_MAX);
	return {
		...(q ? { q } : {}),
		...(f.skill ? { skill_id: f.skill.id } : {}),
		...(f.badgeSkill ? { badge_skill_id: f.badgeSkill.id } : {}),
		...(validScore(f.minAtsScore) ? { min_ats_score: f.minAtsScore } : {}),
		...(city ? { location_city: city } : {}),
		...(f.employmentType ? { employment_type: f.employmentType } : {}),
		...(f.experienceLevel ? { experience_level: f.experienceLevel } : {}),
		page: f.page,
		per_page: TALENT_PER_PAGE
	};
}

/** Whether any filter narrows the search (the empty state then suggests clearing them). */
export function isFiltered(f: TalentFilter): boolean {
	const q = talentQuery(f);
	return Object.keys(q).some((k) => k !== 'page' && k !== 'per_page');
}

/** Whether the seeker can still answer an invitation. */
export function canRespond(i: CandidateInvitation): boolean {
	return i.status === 'sent';
}

/** Whether the invitation's job takes applications on its public page. */
export function canApply(i: CandidateInvitation): boolean {
	return (
		i.job.status === 'active' && !i.applied && i.status !== 'declined' && i.status !== 'expired'
	);
}

/** Badge variants of the invitation statuses. */
export function statusVariant(s: InvitationStatus): 'default' | 'secondary' | 'outline' {
	switch (s) {
		case 'sent':
			return 'default';
		case 'accepted':
			return 'secondary';
		default:
			return 'outline';
	}
}

/** Today's date in Asia/Jakarta (`YYYY-MM-DD`), the calendar of application deadlines. */
export function jakartaToday(now: Date = new Date()): string {
	return new Date(now.getTime() + 7 * 3_600_000).toISOString().slice(0, 10);
}

/**
 * The jobs an invitation can name (FR-362): not rejected by moderation and not past their
 * deadline in Asia/Jakarta, the rule the server checks again.
 */
export function invitableJobs<
	J extends { moderation_status: string; application_deadline: string | null }
>(jobs: J[], today: string = jakartaToday()): J[] {
	return jobs.filter(
		(j) =>
			j.moderation_status !== 'rejected' &&
			(j.application_deadline === null || j.application_deadline >= today)
	);
}
