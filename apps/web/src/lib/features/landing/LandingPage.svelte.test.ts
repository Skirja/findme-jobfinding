import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { JobListItem } from '#lib/features/job-search/types.js';

// TC-UX-301 (U3, UI-01, T6, design §B.3, audit public-01/-02/-03/-12, design-system-19): the
// landing hero is the display-size h1, the job search is a real GET form to /jobs that works
// without JavaScript, the audience cards lead to sign-up with the role preselected, the shape
// mosaic and step markers are decorative SVG without text, the featured-jobs carousel shows
// real featured or sponsored jobs from `GET /jobs`, keeps its box while loading and hides
// itself when there are none, and testimonials stay hidden until real content exists (F.4).

type Envelope = { data: { success: true; data: JobListItem[]; meta: object } };

const api = vi.hoisted(() => ({
	GET: vi.fn<(path: string, init?: unknown) => Promise<Envelope>>()
}));
vi.mock('#lib/api/index.js', () => ({ api }));

const { default: Harness } = await import('./LandingHarness.testing.svelte');
const { m } = await import('#lib/paraglide/messages.js');

function job(over: Partial<JobListItem> & { slug: string; title: string }): JobListItem {
	return {
		id: `id-${over.slug}`,
		organization: {
			id: 'org-1',
			type: 'company',
			name: 'PT Contoh Maju',
			slug: 'pt-contoh-maju',
			logo_url: null,
			verification_status: 'verified'
		},
		employment_type: 'internship',
		experience_level: 'internship',
		location_city: 'Bandung',
		location_province: 'Jawa Barat',
		is_remote: false,
		salary_min: 3_000_000,
		salary_max: 4_000_000,
		currency: 'IDR',
		duration_months: 3,
		application_deadline: null,
		is_featured: false,
		is_sponsored: false,
		view_count: 0,
		application_count: 0,
		posted_at: '2026-11-20T00:00:00Z',
		is_saved: false,
		...over
	};
}

function envelope(items: JobListItem[]): Envelope {
	return {
		data: {
			success: true,
			data: items,
			meta: { page: 1, per_page: 20, total: items.length, total_pages: 1 }
		}
	};
}

const featuredHeading = () =>
	page.getByRole('heading', { level: 2, name: m.home_featured_title() });

afterEach(() => {
	api.GET.mockReset();
});

describe('TC-UX-301 landing hero, search and audiences', () => {
	it('TC-UX-301 the hero is the single display-size h1', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		const h1 = page.getByRole('heading', { level: 1 });
		await expect.element(h1).toHaveTextContent(m.home_hero_title());
		expect(document.querySelectorAll('h1')).toHaveLength(1);
		expect(h1.element().classList.contains('text-display-hero')).toBe(true);
	});

	it('TC-UX-301 the job search is a labelled GET form to /jobs that works without JavaScript', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		const box = page.getByRole('searchbox', { name: m.home_search_label() });
		await expect.element(box).toBeVisible();
		const input = box.element() as HTMLInputElement;
		expect(input.name).toBe('q');
		const form = input.form;
		expect(form).not.toBeNull();
		expect(form!.getAttribute('method')?.toLowerCase()).toBe('get');
		expect(new URL(form!.action).pathname).toBe('/jobs');
		// A real <label> names the field, not only a placeholder or aria-label.
		expect(input.labels?.[0]?.textContent?.trim()).toBe(m.home_search_label());
		const submit = form!.querySelector<HTMLButtonElement>('button[type="submit"]');
		expect(submit?.textContent?.trim()).toBe(m.home_search_submit());
	});

	it('TC-UX-301 quick searches link to /jobs with real filters', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		const quick = page.getByRole('list', { name: m.home_search_quick() });
		const hrefs = [
			[m.jobs_type_internship(), '/jobs?employment_type=internship'],
			[m.jobs_type_full_time(), '/jobs?employment_type=full_time'],
			[m.jobs_remote(), '/jobs?is_remote=true']
		];
		for (const [name, href] of hrefs) {
			await expect
				.element(quick.getByRole('link', { name, exact: true }))
				.toHaveAttribute('href', href);
		}
	});

	it('TC-UX-301 each audience card signs up with its role preselected', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		const cards = [
			[m.home_audience_seeker_cta(), 'seeker'],
			[m.home_audience_employer_cta(), 'employer'],
			[m.home_audience_campus_cta(), 'campus']
		];
		for (const [name, role] of cards) {
			await expect
				.element(page.getByRole('link', { name, exact: true }))
				.toHaveAttribute('href', `/register?role=${role}`);
		}
	});

	it('TC-UX-301 the main call to action leads to sign-up, not to log in', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		const ctas = page.getByRole('link', { name: m.home_hero_cta(), exact: true }).elements();
		expect(ctas.length).toBeGreaterThan(0);
		for (const a of ctas) expect(a.getAttribute('href')).toBe('/register');
		expect(document.querySelector('a[href="/login"]')).toBeNull();
	});

	it('TC-UX-301 how it works is an ordered list of three steps', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		const how = page.getByRole('region', { name: m.home_how_title() });
		await expect.element(how).toBeVisible();
		const steps = how.element().querySelectorAll('ol > li');
		expect(steps).toHaveLength(3);
		const titles = [...steps].map((li) => li.querySelector('h3')?.textContent?.trim());
		expect(titles).toEqual([
			m.home_how_profile_title(),
			m.home_how_search_title(),
			m.home_how_apply_title()
		]);
		// Each step carries a decorative shape marker.
		for (const li of steps) expect(li.querySelector('svg[aria-hidden="true"]')).not.toBeNull();
	});

	it('TC-UX-301 the shape mosaic and markers are decorative SVG with no text inside', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		await expect.element(page.getByRole('heading', { level: 1 })).toBeVisible();
		const mosaic = document.querySelector<SVGSVGElement>('[data-testid="hero-mosaic"]');
		expect(mosaic).not.toBeNull();
		expect(mosaic!.getAttribute('aria-hidden')).toBe('true');
		const pieces = mosaic!.querySelectorAll('path');
		expect(pieces.length).toBeGreaterThan(0);
		expect(pieces.length).toBeLessThanOrEqual(5);
		// No text over the shapes: the mosaic's whole box holds no text at all.
		const box = mosaic!.closest('[data-testid="hero-mosaic-box"]');
		expect(box).not.toBeNull();
		expect(box!.textContent?.trim()).toBe('');
		for (const svg of document.querySelectorAll('svg')) {
			expect(svg.querySelector('text, foreignObject')).toBeNull();
			expect(svg.textContent?.trim()).toBe('');
		}
	});

	it('TC-UX-301 the features copy only promises filters the search has (FR-312)', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		await expect.element(page.getByText(m.home_feature_search_body())).toBeVisible();
		for (const claim of [/industri/i, /durasi magang/i]) {
			expect(document.body.textContent).not.toMatch(claim);
		}
	});

	it('TC-UX-301 testimonials stay hidden until real content exists', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		await expect.element(page.getByRole('heading', { level: 1 })).toBeVisible();
		expect(document.body.textContent).not.toMatch(/testimoni/i);
	});
});

describe('TC-UX-301 featured jobs carousel', () => {
	it('TC-UX-301 reads the first page of GET /jobs, where featured and sponsored jobs come first', async () => {
		api.GET.mockResolvedValue(envelope([]));
		render(Harness);
		await vi.waitFor(() => expect(api.GET).toHaveBeenCalled());
		expect(api.GET.mock.calls[0][0]).toBe('/jobs');
	});

	it('TC-UX-301 shows only the real featured and sponsored jobs, each linking to its detail', async () => {
		api.GET.mockResolvedValue(
			envelope([
				job({ slug: 'magang-data', title: 'Magang Data Analyst', is_sponsored: true }),
				job({ slug: 'magang-ui', title: 'Magang UI Designer', is_featured: true }),
				job({ slug: 'staf-biasa', title: 'Staf Administrasi' })
			])
		);
		render(Harness);
		const section = page.getByRole('region', { name: m.home_featured_title() });
		await expect.element(section).toBeVisible();
		const data = section.getByRole('link', { name: 'Magang Data Analyst' });
		await expect.element(data).toHaveAttribute('href', '/jobs/magang-data');
		await expect
			.element(section.getByRole('link', { name: 'Magang UI Designer' }))
			.toHaveAttribute('href', '/jobs/magang-ui');
		expect(section.element().textContent).not.toContain('Staf Administrasi');
		await expect
			.element(section.getByText(m.search_badge_sponsored(), { exact: true }))
			.toBeVisible();
		await expect
			.element(section.getByText(m.search_badge_featured(), { exact: true }))
			.toBeVisible();
		// The region holds only job links (stack TC-UX-301); "see all" follows it right after.
		for (const link of section.getByRole('link').elements()) {
			expect(new URL((link as HTMLAnchorElement).href).pathname).toMatch(/^\/jobs\/[a-z0-9-]+$/);
		}
		const all = page.getByRole('link', { name: m.home_featured_all() });
		await expect.element(all).toHaveAttribute('href', '/jobs');
		expect(section.element().nextElementSibling).toBe(all.element());
	});

	it('TC-UX-301 hides itself when there is no featured job', async () => {
		api.GET.mockResolvedValue(envelope([job({ slug: 'staf-biasa', title: 'Staf Administrasi' })]));
		render(Harness);
		await vi.waitFor(() => expect(api.GET).toHaveBeenCalled());
		await expect
			.element(page.getByRole('heading', { level: 2, name: m.home_cta_title() }))
			.toBeVisible();
		await expect.poll(() => featuredHeading().elements().length).toBe(0);
		expect(document.body.textContent).not.toContain('Staf Administrasi');
	});

	it('TC-UX-301 hides itself when the search fails, without an error box on the landing page', async () => {
		api.GET.mockRejectedValue(new Error('offline'));
		render(Harness);
		await vi.waitFor(() => expect(api.GET).toHaveBeenCalled());
		await expect.poll(() => featuredHeading().elements().length).toBe(0);
		expect(page.getByRole('alert').elements()).toHaveLength(0);
	});

	it('TC-UX-301 keeps the same box while loading and once loaded (no layout shift)', async () => {
		let answer: (v: Envelope) => void = () => {};
		api.GET.mockImplementation(() => new Promise<Envelope>((r) => (answer = r)));
		render(Harness);
		const box = page.getByTestId('featured-jobs');
		await expect.element(box).toHaveAttribute('aria-busy', 'true');
		await expect.element(box.getByRole('status')).toHaveTextContent(m.home_featured_loading());
		const before = box.element().getBoundingClientRect().height;
		expect(before).toBeGreaterThan(0);
		answer(
			envelope([
				job({
					slug: 'magang-panjang',
					title:
						'Magang Pengembang Perangkat Lunak Backend dan Infrastruktur Cloud untuk Platform Data',
					is_featured: true
				})
			])
		);
		await expect.element(box).not.toHaveAttribute('aria-busy');
		await expect.element(box.getByRole('link', { name: /Magang Pengembang/ })).toBeVisible();
		expect(box.element().getBoundingClientRect().height).toBe(before);
	});
});

// TC-UX-301 (audit publik-01/-20): the carousel arrows are enabled only when there is something
// to scroll to in that direction, so two cards in a wide row leave both arrows disabled, and a
// long row starts with "previous" disabled and "next" enabled.
describe('TC-UX-301 featured jobs carousel arrows', () => {
	const previous = () => page.getByRole('button', { name: m.home_featured_previous() });
	const next = () => page.getByRole('button', { name: m.home_featured_next() });
	const featuredJobs = (n: number) =>
		envelope(
			Array.from({ length: n }, (_, i) =>
				job({ slug: `magang-${i}`, title: `Magang ${i}`, is_featured: true })
			)
		);

	it('TC-UX-301 both arrows are disabled when every card already fits', async () => {
		await page.viewport(1440, 900);
		api.GET.mockResolvedValue(featuredJobs(2));
		render(Harness);
		await expect.element(page.getByRole('link', { name: 'Magang 1' })).toBeVisible();
		await expect.element(previous()).toBeDisabled();
		await expect.element(next()).toBeDisabled();
	});

	it('TC-UX-301 a row that overflows enables "next" first, then "previous" once scrolled', async () => {
		await page.viewport(1024, 900);
		api.GET.mockResolvedValue(featuredJobs(8));
		render(Harness);
		await expect.element(page.getByRole('link', { name: 'Magang 0' })).toBeVisible();
		await expect.element(previous()).toBeDisabled();
		await expect.element(next()).toBeEnabled();
		const list = document.getElementById('home-featured-list')!;
		list.scrollLeft = list.scrollWidth;
		await expect.element(previous()).toBeEnabled();
		await expect.element(next()).toBeDisabled();
	});
});
