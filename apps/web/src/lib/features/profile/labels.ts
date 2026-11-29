import { m } from '#lib/paraglide/messages.js';

const EMPLOYMENT: Record<string, () => string> = {
	internship: m.profile_type_internship,
	full_time: m.profile_type_full_time,
	part_time: m.profile_type_part_time,
	freelance: m.profile_type_freelance,
	contract: m.profile_type_contract
};

export function employmentLabel(type: string): string {
	return Object.hasOwn(EMPLOYMENT, type) ? EMPLOYMENT[type]() : type;
}

const LEVELS: Record<string, () => string> = {
	beginner: m.profile_level_beginner,
	intermediate: m.profile_level_intermediate,
	advanced: m.profile_level_advanced,
	expert: m.profile_level_expert
};

export function levelLabel(level: string): string {
	return Object.hasOwn(LEVELS, level) ? LEVELS[level]() : level;
}

const EXPERIENCE_LEVELS: Record<string, () => string> = {
	// The wording of the job pages (jobs_level_*), so a level reads the same everywhere (seeker-13).
	internship: m.jobs_level_internship,
	entry_level: m.jobs_level_entry
};

export function experienceLevelLabel(level: string): string {
	return Object.hasOwn(EXPERIENCE_LEVELS, level) ? EXPERIENCE_LEVELS[level]() : level;
}

const PORTFOLIO: Record<string, () => string> = {
	github: () => 'GitHub',
	behance: () => 'Behance',
	linkedin: () => 'LinkedIn',
	website: m.profile_port_type_website,
	other: m.profile_port_type_other
};

export function portfolioLabel(type: string): string {
	return Object.hasOwn(PORTFOLIO, type) ? PORTFOLIO[type]() : type;
}
