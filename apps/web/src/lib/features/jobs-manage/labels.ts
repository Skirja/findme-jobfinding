import { m } from '#lib/paraglide/messages.js';
import type { EmploymentType, ExperienceLevel, JobStatus, Visibility } from './types';

/** Type and level, once when both read the same (an internship is both). */
export function typeAndLevel(t: EmploymentType, l: ExperienceLevel): string {
	const type = employmentLabel(t);
	const level = levelLabel(l);
	return type === level ? type : `${type} · ${level}`;
}

export function statusLabel(s: JobStatus): string {
	switch (s) {
		case 'draft':
			return m.jobs_status_draft();
		case 'active':
			return m.jobs_status_active();
		case 'closed':
			return m.jobs_status_closed();
		default:
			return m.jobs_status_expired();
	}
}

export function employmentLabel(t: EmploymentType): string {
	switch (t) {
		case 'internship':
			return m.jobs_type_internship();
		case 'full_time':
			return m.jobs_type_full_time();
		case 'part_time':
			return m.jobs_type_part_time();
		case 'contract':
			return m.jobs_type_contract();
		default:
			return m.jobs_type_freelance();
	}
}

export function levelLabel(l: ExperienceLevel): string {
	return l === 'internship' ? m.jobs_level_internship() : m.jobs_level_entry();
}

/** Who sees a job (FR-802). */
export function visibilityLabel(v: Visibility): string {
	return v === 'campus_only' ? m.jobs_visibility_campus_only() : m.jobs_visibility_public();
}

/** Badge look of a status. */
export function statusVariant(s: JobStatus): 'default' | 'secondary' | 'outline' {
	if (s === 'active') return 'default';
	if (s === 'draft') return 'secondary';
	return 'outline';
}

/** A timestamp of the API as a calendar date in the reader's time zone. */
export function formatLocalDate(iso: string, locale: string): string {
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '-';
	return new Intl.DateTimeFormat(locale === 'en' ? 'en-US' : 'id-ID', {
		dateStyle: 'medium'
	}).format(d);
}
