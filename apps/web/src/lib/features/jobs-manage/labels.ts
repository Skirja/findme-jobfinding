import { m } from '#lib/paraglide/messages.js';
import type { EmploymentType, ExperienceLevel, JobStatus } from './types';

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

/** Badge look of a status. */
export function statusVariant(s: JobStatus): 'default' | 'secondary' | 'outline' {
	if (s === 'active') return 'default';
	if (s === 'draft') return 'secondary';
	return 'outline';
}
