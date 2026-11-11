import { emptyFilters, filtersToSearch, type Filters } from '#lib/features/job-search/params.js';
import type { AlertFrequency, SavedSearchFilter } from './types';

/** The alert frequencies of a saved search (FR-354), in the order the UI offers them. */
export const FREQUENCIES: AlertFrequency[] = ['instant', 'daily', 'weekly', 'off'];

/**
 * The `filter_params` of a search page (ADR-0021: the `GET /jobs` filters, without sort and
 * page). Empty filters are left out, as the contract reads absent as "no filter".
 */
export function toSavedFilter(f: Filters): SavedSearchFilter {
	const out: SavedSearchFilter = {};
	if (f.q) out.q = f.q;
	if (f.employment_type.length) out.employment_type = [...f.employment_type];
	if (f.experience_level.length) out.experience_level = [...f.experience_level];
	if (f.location_city) out.location_city = f.location_city;
	if (f.location_province) out.location_province = f.location_province;
	if (f.is_remote) out.is_remote = f.is_remote === 'true';
	if (f.salary_min !== null) out.salary_min = f.salary_min;
	if (f.salary_max !== null) out.salary_max = f.salary_max;
	if (f.category_id) out.category_id = f.category_id;
	if (f.organization_id) out.organization_id = f.organization_id;
	if (f.experience_years_min !== null) out.experience_years_min = f.experience_years_min;
	return out;
}

/** The search page filters of a saved search, so "show results" opens the same search. */
export function fromSavedFilter(s: SavedSearchFilter): Filters {
	return {
		...emptyFilters(),
		q: s.q ?? '',
		employment_type: s.employment_type ?? [],
		experience_level: s.experience_level ?? [],
		location_city: s.location_city ?? '',
		location_province: s.location_province ?? '',
		is_remote: s.is_remote === undefined ? '' : s.is_remote ? 'true' : 'false',
		salary_min: s.salary_min ?? null,
		salary_max: s.salary_max ?? null,
		category_id: s.category_id ?? '',
		organization_id: s.organization_id ?? '',
		experience_years_min: s.experience_years_min ?? null
	};
}

/** The `/jobs` path (query included) of a saved search. */
export function searchPath(s: SavedSearchFilter): string {
	const qs = filtersToSearch(fromSavedFilter(s)).toString();
	return qs ? `/jobs?${qs}` : '/jobs';
}

/** A default name for "save this search": the keyword, else the city, else "". */
export function suggestedName(f: Filters): string {
	return (f.q || f.location_city || f.location_province).slice(0, 100);
}
