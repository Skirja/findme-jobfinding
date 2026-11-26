import type { Filters } from './params';

/** Page size of the search results (FR-314: default 20, at most 100). */
export const PER_PAGE = 20;

/** The `GET /jobs` query of the filters. */
export function apiQuery(f: Filters) {
	return {
		...(f.q ? { q: f.q } : {}),
		...(f.employment_type.length ? { employment_type: f.employment_type } : {}),
		...(f.experience_level.length ? { experience_level: f.experience_level } : {}),
		...(f.location_city ? { location_city: f.location_city } : {}),
		...(f.location_province ? { location_province: f.location_province } : {}),
		...(f.is_remote ? { is_remote: f.is_remote === 'true' } : {}),
		...(f.salary_min !== null ? { salary_min: f.salary_min } : {}),
		...(f.salary_max !== null ? { salary_max: f.salary_max } : {}),
		...(f.category_id ? { category_id: f.category_id } : {}),
		...(f.organization_id ? { organization_id: f.organization_id } : {}),
		...(f.experience_years_min !== null ? { experience_years_min: f.experience_years_min } : {}),
		sort: f.sort,
		page: f.page,
		per_page: PER_PAGE
	};
}
