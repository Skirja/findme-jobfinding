import { z } from 'zod';
import { MAX_RUPIAH } from './salary';
import type { EmploymentType, ExperienceLevel, SearchSort } from './types';

/** Page size of the search results (FR-314: default 20, at most 100). */
export const PER_PAGE = 20;

export const EMPLOYMENT_TYPES: EmploymentType[] = [
	'internship',
	'full_time',
	'part_time',
	'contract',
	'freelance'
];
export const LEVELS: ExperienceLevel[] = ['internship', 'entry_level'];
export const SORTS: SearchSort[] = ['posted_at:desc', 'salary:desc', 'relevance'];

/** The salary field's bound (15 digits): a longer amount in a link is dropped. */
const MAX_SALARY = MAX_RUPIAH;
/** The contract's `page` is an int32. */
const MAX_PAGE = 2_147_483_647;

/** The search filters, mirroring the `GET /jobs` parameters of the OpenAPI contract. */
export const filtersSchema = z
	.object({
		q: z.string().trim().max(200),
		employment_type: z.array(z.enum(EMPLOYMENT_TYPES)).max(5),
		experience_level: z.array(z.enum(LEVELS)).max(2),
		location_city: z.string().trim().max(100),
		location_province: z.string().trim().max(100),
		is_remote: z.enum(['', 'true', 'false']),
		salary_min: z.number().int().min(0).max(MAX_SALARY).nullable(),
		salary_max: z.number().int().min(0).max(MAX_SALARY).nullable(),
		category_id: z.union([z.literal(''), z.uuid()]),
		organization_id: z.union([z.literal(''), z.uuid()]),
		experience_years_min: z.number().int().min(0).max(50).nullable(),
		sort: z.enum(SORTS),
		page: z.number().int().min(1).max(MAX_PAGE)
	})
	.superRefine((f, ctx) => {
		if (f.salary_min !== null && f.salary_max !== null && f.salary_min > f.salary_max) {
			ctx.addIssue({ code: 'custom', path: ['salary_min'], message: 'out_of_range' });
		}
	});

export type Filters = z.infer<typeof filtersSchema>;

export function emptyFilters(): Filters {
	return {
		q: '',
		employment_type: [],
		experience_level: [],
		location_city: '',
		location_province: '',
		is_remote: '',
		salary_min: null,
		salary_max: null,
		category_id: '',
		organization_id: '',
		experience_years_min: null,
		sort: 'posted_at:desc',
		page: 1
	};
}

function int(v: string | null): number | null {
	if (v === null || !/^\d{1,16}$/.test(v)) return null;
	return Number(v);
}

/**
 * Reads the filters from the page URL. A value the contract would refuse is dropped, so a
 * hand-edited or stale link still shows results instead of an error.
 */
export function parseFilters(sp: Pick<URLSearchParams, 'get' | 'getAll'>): Filters {
	const f = emptyFilters();
	const pick = <K extends keyof Filters>(key: K, value: Filters[K]) => {
		const field = filtersSchema.shape[key] as unknown as z.ZodType;
		if (field.safeParse(value).success) f[key] = value;
	};
	pick('q', (sp.get('q') ?? '').trim().slice(0, 200));
	pick(
		'employment_type',
		[...new Set(sp.getAll('employment_type'))].filter((t): t is EmploymentType =>
			EMPLOYMENT_TYPES.includes(t as EmploymentType)
		)
	);
	pick(
		'experience_level',
		[...new Set(sp.getAll('experience_level'))].filter((l): l is ExperienceLevel =>
			LEVELS.includes(l as ExperienceLevel)
		)
	);
	pick('location_city', (sp.get('location_city') ?? '').trim());
	pick('location_province', (sp.get('location_province') ?? '').trim());
	pick('is_remote', (sp.get('is_remote') ?? '') as Filters['is_remote']);
	pick('salary_min', int(sp.get('salary_min')));
	pick('salary_max', int(sp.get('salary_max')));
	pick('category_id', sp.get('category_id') ?? '');
	pick('organization_id', sp.get('organization_id') ?? '');
	pick('experience_years_min', int(sp.get('experience_years_min')));
	pick('sort', (sp.get('sort') ?? 'posted_at:desc') as SearchSort);
	pick('page', int(sp.get('page')) ?? 1);
	if (f.salary_min !== null && f.salary_max !== null && f.salary_min > f.salary_max) {
		f.salary_max = null;
	}
	return normalizeSort(f);
}

/** Relevance needs a keyword; without one the API sorts by date, so the filters say so. */
export function normalizeSort(f: Filters): Filters {
	return f.sort === 'relevance' && !f.q ? { ...f, sort: 'posted_at:desc' } : f;
}

/** The URL query of the filters; defaults are left out so links stay short. */
export function filtersToSearch(f: Filters): URLSearchParams {
	const sp = new URLSearchParams();
	if (f.q) sp.set('q', f.q);
	for (const t of f.employment_type) sp.append('employment_type', t);
	for (const l of f.experience_level) sp.append('experience_level', l);
	if (f.location_city) sp.set('location_city', f.location_city);
	if (f.location_province) sp.set('location_province', f.location_province);
	if (f.is_remote) sp.set('is_remote', f.is_remote);
	if (f.salary_min !== null) sp.set('salary_min', String(f.salary_min));
	if (f.salary_max !== null) sp.set('salary_max', String(f.salary_max));
	if (f.category_id) sp.set('category_id', f.category_id);
	if (f.organization_id) sp.set('organization_id', f.organization_id);
	if (f.experience_years_min !== null) {
		sp.set('experience_years_min', String(f.experience_years_min));
	}
	if (f.sort !== 'posted_at:desc') sp.set('sort', f.sort);
	if (f.page > 1) sp.set('page', String(f.page));
	return sp;
}

/** The slug of the job previewed in the list-detail layout (`?selected=`, design doc §B.4). */
export const SELECTED_SLUG = /^[a-z0-9][a-z0-9-]{0,199}$/;

/**
 * The unlocalized search path of the filters, with the previewed job when there is one:
 * `/jobs` for the defaults. Localize and resolve it before navigating.
 */
export function searchHref(f: Filters, selected = ''): string {
	const sp = filtersToSearch(f);
	if (selected) sp.set('selected', selected);
	const qs = sp.toString();
	return qs ? `/jobs?${qs}` : '/jobs';
}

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

/** Whether any filter beyond the sort and page is set (the empty state differs). */
export function hasFilters(f: Filters): boolean {
	return filtersToSearch({ ...f, sort: 'posted_at:desc', page: 1 }).size > 0;
}
