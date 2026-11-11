import { formatIDR } from '#lib/features/billing/format.js';
import { employmentLabel, levelLabel } from '#lib/features/jobs-manage/labels.js';
import { m } from '#lib/paraglide/messages.js';
import type { AlertFrequency, SavedSearchFilter } from './types';

const FREQUENCY_LABELS: Record<AlertFrequency, () => string> = {
	instant: m.saved_freq_instant,
	daily: m.saved_freq_daily,
	weekly: m.saved_freq_weekly,
	off: m.saved_freq_off
};

/** The label of an alert frequency. */
export function frequencyLabel(f: AlertFrequency): string {
	return FREQUENCY_LABELS[f]();
}

/**
 * A short reading of a saved search's filters ("frontend · Magang · Jakarta · Remote"); the
 * category and organization show as a generic note because only their IDs are stored.
 */
export function filterSummary(f: SavedSearchFilter, locale: string): string {
	const parts: string[] = [];
	if (f.q) parts.push(`“${f.q}”`);
	for (const t of f.employment_type ?? []) parts.push(employmentLabel(t));
	for (const l of f.experience_level ?? []) parts.push(levelLabel(l));
	const place = [f.location_city, f.location_province].filter(Boolean).join(', ');
	if (place) parts.push(place);
	if (f.is_remote !== undefined)
		parts.push(f.is_remote ? m.saved_sum_remote() : m.saved_sum_onsite());
	if (f.salary_min !== undefined)
		parts.push(m.saved_sum_salary_min({ amount: formatIDR(f.salary_min, locale) }));
	if (f.salary_max !== undefined)
		parts.push(m.saved_sum_salary_max({ amount: formatIDR(f.salary_max, locale) }));
	if (f.experience_years_min !== undefined) {
		parts.push(m.saved_sum_years({ years: f.experience_years_min }));
	}
	if (f.category_id) parts.push(m.saved_sum_category());
	if (f.organization_id) parts.push(m.saved_sum_organization());
	return parts.length ? parts.join(' · ') : m.saved_sum_all();
}
