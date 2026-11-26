import { describe, expect, it } from 'vitest';
import { activeChips, clearFilters } from './chips';
import { emptyFilters, filtersToSearch, parseFilters, searchHref, type Filters } from './params';

// TC-UX-305 (U3, design doc §B.4, audit public-08): every active filter is shown as a chip that
// names it, organization included, and removes only itself; "clear all" keeps the keyword and
// the sort. All of it lives in the URL and survives a round trip through it.

const CATEGORY = '01990000-0000-7000-8000-000000000611';
const SUBCATEGORY = '01990000-0000-7000-8000-000000000612';
const ORG = '01990000-0000-7000-8000-000000000301';
const categories = [
	{
		id: CATEGORY,
		name: 'Teknologi',
		slug: 'teknologi',
		children: [{ id: SUBCATEGORY, name: 'Frontend', slug: 'frontend' }]
	}
];

function busy(): Filters {
	return {
		...emptyFilters(),
		q: 'design',
		employment_type: ['internship', 'contract'],
		experience_level: ['entry_level'],
		location_city: 'Bandung',
		location_province: 'Jawa Barat',
		is_remote: 'true',
		salary_min: 5_000_000,
		salary_max: 8_000_000,
		category_id: SUBCATEGORY,
		organization_id: ORG,
		experience_years_min: 1,
		sort: 'salary:desc',
		page: 3
	};
}

const ctx = { locale: 'id', categories, organizationName: 'PT Contoh Kreatif' };

describe('TC-UX-305 active filter chips', () => {
	it('TC-UX-305 shows no chip without filters, also with a keyword, sort and page', () => {
		expect(
			activeChips({ ...emptyFilters(), q: 'design', sort: 'relevance', page: 2 }, ctx)
		).toEqual([]);
	});

	it('TC-UX-305 shows one chip per active filter, each with a readable label', () => {
		const chips = activeChips(busy(), ctx);
		// Two employment types, one level, city, province, work mode, salary range, category,
		// organization and experience: the salary range is one chip.
		expect(chips).toHaveLength(10);
		const labels = chips.map((c) => c.label);
		expect(new Set(chips.map((c) => c.key)).size).toBe(chips.length);
		for (const text of ['Bandung', 'Jawa Barat', 'Frontend', 'PT Contoh Kreatif']) {
			expect(
				labels.some((l) => l.includes(text)),
				text
			).toBe(true);
		}
		expect(labels.some((l) => /5\.000\.000/.test(l) && /8\.000\.000/.test(l))).toBe(true);
		// A chip never shows an identifier.
		expect(labels.some((l) => l.includes(ORG) || l.includes(SUBCATEGORY))).toBe(false);
	});

	it('TC-UX-305 removing a chip drops only that filter, back on page 1', () => {
		const f = busy();
		const chips = activeChips(f, ctx);
		const contract = chips.find((c) => c.key === 'employment_type:contract');
		expect(contract?.next).toEqual({ ...f, employment_type: ['internship'], page: 1 });
		const salary = chips.find((c) => c.key === 'salary');
		expect(salary?.next).toEqual({ ...f, salary_min: null, salary_max: null, page: 1 });
		const org = chips.find((c) => c.key === 'organization_id');
		expect(org?.next).toEqual({ ...f, organization_id: '', page: 1 });
		const city = chips.find((c) => c.key === 'location_city');
		expect(city?.next).toEqual({ ...f, location_city: '', page: 1 });
	});

	it('TC-UX-305 names an organization or category it cannot resolve without its id', () => {
		const chips = activeChips(
			{ ...emptyFilters(), organization_id: ORG, category_id: CATEGORY },
			{ locale: 'id', categories: [], organizationName: null }
		);
		expect(chips).toHaveLength(2);
		for (const chip of chips) {
			expect(chip.label.trim()).not.toBe('');
			expect(chip.label).not.toContain(ORG);
			expect(chip.label).not.toContain(CATEGORY);
		}
	});

	it('TC-UX-305 a parent category chip uses the category name', () => {
		const [chip] = activeChips({ ...emptyFilters(), category_id: CATEGORY }, ctx);
		expect(chip.label).toContain('Teknologi');
	});

	it('TC-UX-305 clear all keeps the keyword and the sort', () => {
		expect(clearFilters(busy())).toEqual({ ...emptyFilters(), q: 'design', sort: 'salary:desc' });
	});
});

describe('TC-UX-305 search URL round trip', () => {
	it('TC-UX-305 every filter and the selected job survive the URL', () => {
		const f = busy();
		const href = searchHref(f, 'frontend-intern-0001');
		expect(href.startsWith('/jobs?')).toBe(true);
		const sp = new URL(href, 'http://findme.test').searchParams;
		expect(parseFilters(sp)).toEqual(f);
		expect(sp.get('selected')).toBe('frontend-intern-0001');
	});

	it('TC-UX-305 the default search is the bare listing, without a selection', () => {
		expect(searchHref(emptyFilters())).toBe('/jobs');
		expect(searchHref(emptyFilters(), '')).toBe('/jobs');
	});

	it('TC-UX-305 the URL and the API carry integers, never the formatted amount', () => {
		const f = { ...emptyFilters(), salary_min: 5_000_000 };
		expect(filtersToSearch(f).get('salary_min')).toBe('5000000');
		expect(parseFilters(new URLSearchParams('salary_min=5000000')).salary_min).toBe(5_000_000);
		expect(parseFilters(new URLSearchParams('salary_min=5.000.000')).salary_min).toBeNull();
	});
});
