import { employmentLabel, levelLabel } from '#lib/features/jobs-manage/labels.js';
import type { JobCategory } from '#lib/features/jobs-manage/types.js';
import { m } from '#lib/paraglide/messages.js';
import { salaryRange } from './format';
import { emptyFilters, type Filters } from './params';

/** One active filter (design doc §B.4, audit public-08): its label and the search without it. */
export interface FilterChip {
	/** Unique within a search, for example `employment_type:internship` or `salary`. */
	key: string;
	label: string;
	/** The filters once this chip is removed, back on page 1. */
	next: Filters;
}

export interface ChipContext {
	locale: string;
	categories: JobCategory[];
	/** The name of the `organization_id` filter when it is known (from the results). */
	organizationName: string | null | undefined;
}

function categoryName(categories: JobCategory[], id: string): string | null {
	for (const c of categories) {
		if (c.id === id) return c.name;
		const child = c.children.find((x) => x.id === id);
		if (child) return child.name;
	}
	return null;
}

/**
 * The chips of the active filters, in the order of the filter panel. The keyword, sort and page
 * are not filters: the keyword has its own box and stays when chips are removed.
 */
export function activeChips(f: Filters, ctx: ChipContext): FilterChip[] {
	const chips: FilterChip[] = [];
	const add = (key: string, label: string, patch: Partial<Filters>) =>
		chips.push({ key, label, next: { ...f, ...patch, page: 1 } });

	for (const t of f.employment_type) {
		add(`employment_type:${t}`, employmentLabel(t), {
			employment_type: f.employment_type.filter((x) => x !== t)
		});
	}
	for (const l of f.experience_level) {
		add(`experience_level:${l}`, levelLabel(l), {
			experience_level: f.experience_level.filter((x) => x !== l)
		});
	}
	if (f.is_remote) {
		add(
			'is_remote',
			f.is_remote === 'true' ? m.search_work_mode_remote() : m.search_work_mode_onsite(),
			{ is_remote: '' }
		);
	}
	if (f.location_city) {
		add('location_city', m.search_chip_city({ city: f.location_city }), { location_city: '' });
	}
	if (f.location_province) {
		add('location_province', m.search_chip_province({ province: f.location_province }), {
			location_province: ''
		});
	}
	const salary = salaryRange(f.salary_min, f.salary_max, 'IDR', ctx.locale);
	if (salary) {
		add('salary', m.search_chip_salary({ range: salary }), { salary_min: null, salary_max: null });
	}
	if (f.category_id) {
		const name = categoryName(ctx.categories, f.category_id);
		add('category_id', name ? m.search_chip_category({ name }) : m.search_chip_category_unknown(), {
			category_id: ''
		});
	}
	if (f.experience_years_min !== null) {
		add('experience_years_min', m.search_chip_experience({ years: f.experience_years_min }), {
			experience_years_min: null
		});
	}
	if (f.organization_id) {
		add(
			'organization_id',
			ctx.organizationName
				? m.search_chip_organization({ name: ctx.organizationName })
				: m.search_chip_organization_unknown(),
			{ organization_id: '' }
		);
	}
	return chips;
}

/** Every filter cleared ("Hapus semua"); the keyword and the sort stay. */
export function clearFilters(f: Filters): Filters {
	return { ...emptyFilters(), q: f.q, sort: f.sort };
}
