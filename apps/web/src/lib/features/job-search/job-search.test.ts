import { describe, expect, it } from 'vitest';
import { jobPostingJsonLd, validUntil } from './jsonld';
import {
	apiQuery,
	emptyFilters,
	filtersSchema,
	filtersToSearch,
	hasFilters,
	normalizeSort,
	parseFilters,
	PER_PAGE
} from './params';
import type { JobDetail } from './types';

const sp = (q: string) => new URLSearchParams(q);

describe('search filters in the URL (TC-JOB-312, TC-JOB-313, TC-JOB-314)', () => {
	it('reads every filter, multi-select included, and writes it back', () => {
		const q =
			'q=frontend&employment_type=internship&employment_type=contract&experience_level=entry_level' +
			'&location_city=Jakarta&location_province=DKI+Jakarta&is_remote=true&salary_min=3000000' +
			'&salary_max=5000000&category_id=01990000-0000-7000-8000-000000000611' +
			'&organization_id=01990000-0000-7000-8000-000000000301&experience_years_min=1' +
			'&sort=salary%3Adesc&page=2';
		const f = parseFilters(sp(q));
		expect(f).toEqual({
			q: 'frontend',
			employment_type: ['internship', 'contract'],
			experience_level: ['entry_level'],
			location_city: 'Jakarta',
			location_province: 'DKI Jakarta',
			is_remote: 'true',
			salary_min: 3000000,
			salary_max: 5000000,
			category_id: '01990000-0000-7000-8000-000000000611',
			organization_id: '01990000-0000-7000-8000-000000000301',
			experience_years_min: 1,
			sort: 'salary:desc',
			page: 2
		});
		expect(parseFilters(filtersToSearch(f))).toEqual(f);
	});

	it('drops values the contract refuses instead of failing', () => {
		const f = parseFilters(
			sp(
				'employment_type=boss&employment_type=internship&experience_level=senior&is_remote=maybe' +
					'&salary_min=-5&category_id=nope&experience_years_min=99&sort=random&page=0&q=' +
					'x'.repeat(250)
			)
		);
		expect(f.employment_type).toEqual(['internship']);
		expect(f.experience_level).toEqual([]);
		expect(f.is_remote).toBe('');
		expect(f.salary_min).toBeNull();
		expect(f.category_id).toBe('');
		expect(f.experience_years_min).toBeNull();
		expect(f.sort).toBe('posted_at:desc');
		expect(f.page).toBe(1);
		expect(f.q).toHaveLength(200);
	});

	it('caps the page at the int32 of the contract and needs a keyword for relevance', () => {
		expect(parseFilters(sp('page=99999999999')).page).toBe(1);
		expect(parseFilters(sp('page=2147483647')).page).toBe(2147483647);
		expect(parseFilters(sp('sort=relevance')).sort).toBe('posted_at:desc');
		expect(parseFilters(sp('sort=relevance&q=go')).sort).toBe('relevance');
		expect(normalizeSort({ ...emptyFilters(), sort: 'relevance' }).sort).toBe('posted_at:desc');
	});

	it('drops an inverted salary range from a link', () => {
		const f = parseFilters(sp('salary_min=9&salary_max=1'));
		expect(f.salary_min).toBe(9);
		expect(f.salary_max).toBeNull();
	});

	it('refuses an inverted salary range in the form', () => {
		const r = filtersSchema.safeParse({ ...emptyFilters(), salary_min: 9, salary_max: 1 });
		expect(r.success).toBe(false);
		expect(r.error?.issues[0].path).toEqual(['salary_min']);
	});

	it('keeps default values out of the URL', () => {
		expect(filtersToSearch(emptyFilters()).toString()).toBe('');
		expect(hasFilters(emptyFilters())).toBe(false);
		expect(hasFilters({ ...emptyFilters(), sort: 'salary:desc', page: 3 })).toBe(false);
		expect(hasFilters({ ...emptyFilters(), is_remote: 'false' })).toBe(true);
	});

	it('asks the API for a page of 20 with only the set filters', () => {
		expect(PER_PAGE).toBe(20);
		expect(apiQuery(emptyFilters())).toEqual({ sort: 'posted_at:desc', page: 1, per_page: 20 });
		expect(
			apiQuery({ ...emptyFilters(), is_remote: 'false', employment_type: ['freelance'] })
		).toMatchObject({ is_remote: false, employment_type: ['freelance'] });
	});
});

const detail = (over: Partial<JobDetail> = {}): JobDetail => ({
	id: '0192a3b4-0000-7000-8000-000000000001',
	slug: 'frontend-intern-acme',
	title: 'Frontend Intern',
	organization: {
		id: '0192a3b4-0000-7000-8000-000000000002',
		type: 'company',
		name: 'Acme </script>',
		slug: 'acme',
		logo_url: 'https://s3.test/logo?sig=1',
		verification_status: 'verified'
	},
	description: 'Build things.',
	requirements: '- Svelte',
	employment_type: 'internship',
	experience_level: 'internship',
	location_city: 'Jakarta',
	location_province: 'DKI Jakarta',
	is_remote: true,
	salary_min: 3000000,
	salary_max: 5000000,
	currency: 'IDR',
	duration_months: 3,
	start_date: null,
	application_deadline: '2026-12-01',
	experience_years_min: 1,
	visibility: 'public',
	audience_organization_id: null,
	category: null,
	required_skills: [],
	nice_to_have_skills: [],
	is_featured: false,
	is_sponsored: false,
	status: 'active',
	view_count: 3,
	application_count: 0,
	posted_at: '2026-11-01T02:00:00Z',
	closed_at: null,
	updated_at: '2026-11-01T02:00:00Z',
	similar_jobs: [],
	is_saved: false,
	...over
});

describe('JobPosting JSON-LD (TC-JOB-319, TC-JOB-320)', () => {
	const url = 'https://findme.test/jobs/frontend-intern-acme';
	const orgUrl = 'https://findme.test/organizations/acme';

	it('describes the posting with validThrough, location, salary and the canonical URL', () => {
		const ld = JSON.parse(jobPostingJsonLd(detail(), url, orgUrl));
		expect(ld['@type']).toBe('JobPosting');
		expect(ld.url).toBe(url);
		expect(ld.datePosted).toBe('2026-11-01T02:00:00Z');
		expect(ld.validThrough).toBe('2026-12-01T23:59:59+07:00');
		expect(ld.employmentType).toBe('INTERN');
		expect(ld.hiringOrganization).toEqual({
			'@type': 'Organization',
			name: 'Acme </script>',
			sameAs: orgUrl
		});
		expect(ld.jobLocation.address.addressLocality).toBe('Jakarta');
		expect(ld.jobLocationType).toBe('TELECOMMUTE');
		expect(ld.baseSalary.value).toMatchObject({
			minValue: 3000000,
			maxValue: 5000000,
			unitText: 'MONTH'
		});
		expect(ld.experienceRequirements.monthsOfExperience).toBe(12);
		expect(JSON.stringify(ld)).not.toContain('sig=1');
	});

	it('never lets the text close its script element', () => {
		expect(jobPostingJsonLd(detail(), url, orgUrl)).not.toContain('</script>');
	});

	it('ends a closed posting at its closing time', () => {
		const now = new Date('2026-11-10T00:00:00Z');
		expect(validUntil(detail({ status: 'closed', closed_at: '2026-11-05T01:00:00Z' }), now)).toBe(
			'2026-11-05T01:00:00Z'
		);
		expect(validUntil(detail({ status: 'expired' }), now)).toBe(now.toISOString());
		expect(validUntil(detail({ application_deadline: null }), now)).toBeNull();
	});
});
