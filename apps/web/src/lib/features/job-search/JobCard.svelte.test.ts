import { beforeEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../routes/layout.css';
import type { JobListItem } from './types';

// TC-UX-310 (U3, UI-02, NFR-302, design doc §B.4): in the list-detail layout (from 1280px) the
// title stays the link to the job and a visible, labelled "Preview <title>" button opens the
// preview pane. No element is laid over the card: the card's text keeps a background axe can
// read (WCAG 1.4.3) and every focus stop is the topmost element at its centre (WCAG 2.4.11).

// The bookmark of a signed-in seeker while its save call is in flight (disabled), for the card
// click guard below. Other cases keep the session loading, so no bookmark is rendered.
const auth = vi.hoisted(() => ({ status: 'loading' as string, role: null as string | null }));
const toggle = vi.hoisted(() => ({ isPending: true, mutateAsync: async () => null }));
vi.mock('#lib/session.svelte.js', () => ({ session: auth }));
vi.mock('#lib/features/saved/queries', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createToggleSaved: () => toggle
}));

const { default: Harness } = await import('./JobCardHarness.testing.svelte');
const { m } = await import('#lib/paraglide/messages.js');

const LONG = 'Backend Engineer Intern (Go) untuk Platform Pembayaran dan Infrastruktur Data';

function job(over: Partial<JobListItem> = {}): JobListItem {
	return {
		id: 'id-backend',
		slug: 'backend-engineer-intern-go',
		title: LONG,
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
		is_featured: true,
		is_sponsored: false,
		view_count: 0,
		application_count: 0,
		posted_at: '2026-11-20T00:00:00Z',
		is_saved: false,
		...over
	};
}

/** Whether the topmost element at the centre of `el` is `el` or inside it. */
function onTop(el: Element): boolean {
	const r = el.getBoundingClientRect();
	const top = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
	return !!top && (top === el || el.contains(top));
}

beforeEach(async () => {
	Object.assign(auth, { status: 'loading', role: null });
	await page.viewport(1280, 900);
});

describe('TC-UX-310 JobCard in the list-detail layout', () => {
	it('TC-UX-310 shows a visible, labelled preview button that controls the pane', async () => {
		const onselect = vi.fn();
		const screen = render(Harness, { job: job(), onselect });
		const preview = screen.getByRole('button', { name: m.search_preview_job({ title: LONG }) });
		await expect.element(preview).toBeVisible();
		await expect.element(preview).toHaveAttribute('aria-controls', 'job-preview');
		await expect
			.element(preview)
			.toHaveAttribute('data-preview-slug', 'backend-engineer-intern-go');
		await expect.element(preview).not.toHaveAttribute('aria-current');
		// Its visible label starts its accessible name (WCAG 2.5.3) and it is a real target.
		const el = preview.element() as HTMLElement;
		expect(m.search_preview_job({ title: LONG }).startsWith(el.innerText.trim())).toBe(true);
		expect(el.innerText.trim().length).toBeGreaterThan(0);
		expect(el.getBoundingClientRect().height).toBeGreaterThanOrEqual(32);
		await preview.click();
		expect(onselect).toHaveBeenCalledTimes(1);
		expect(onselect).toHaveBeenCalledWith(
			expect.objectContaining({ slug: 'backend-engineer-intern-go' })
		);
	});

	it('TC-UX-310 marks the previewed job on its button', async () => {
		const screen = render(Harness, { job: job(), onselect: () => {}, selected: true });
		await expect
			.element(screen.getByRole('button', { name: m.search_preview_job({ title: LONG }) }))
			.toHaveAttribute('aria-current', 'true');
	});

	it('TC-UX-310 lays nothing over the card: no absolutely positioned control or layer', async () => {
		render(Harness, { job: job(), onselect: () => {} });
		const card = page.getByTestId('job-card');
		await expect.element(card).toBeVisible();
		// A wide absolutely positioned element, or a positioned ::after whose own element is static
		// (so it stretches over an ancestor). A button's hit area (`after:-inset-px` on a relative
		// button) stays inside that button and is not a layer over the card.
		const covering = [...card.element().querySelectorAll('*')].filter((el) => {
			const s = getComputedStyle(el);
			const after = getComputedStyle(el, '::after');
			return (
				(s.position === 'absolute' && el.getBoundingClientRect().width > 100) ||
				(after.position === 'absolute' && after.content !== 'none' && s.position === 'static')
			);
		});
		expect(covering.map((el) => el.outerHTML.slice(0, 80))).toEqual([]);
	});

	it('TC-UX-310 every focus stop and every text of the card is on top at its centre', async () => {
		const screen = render(Harness, { job: job(), onselect: () => {} });
		const title = screen.getByRole('link', { name: LONG });
		await expect.element(title).toBeVisible();
		// The long title wraps: its box must still be the link, not a gap between its lines.
		expect(title.element().getBoundingClientRect().height).toBeGreaterThan(40);
		expect(onTop(title.element())).toBe(true);
		expect(
			onTop(screen.getByRole('button', { name: m.search_preview_job({ title: LONG }) }).element())
		).toBe(true);
		expect(onTop(screen.getByText('PT Contoh Maju', { exact: true }).element())).toBe(true);
		expect(onTop(screen.getByText(/Bandung/).element())).toBe(true);
	});

	it('TC-UX-310 a click on the card body previews the job once; the title stays a link', async () => {
		const onselect = vi.fn();
		const screen = render(Harness, { job: job(), onselect });
		await screen.getByText('PT Contoh Maju', { exact: true }).click();
		expect(onselect).toHaveBeenCalledTimes(1);
		await expect
			.element(screen.getByRole('link', { name: LONG }))
			.toHaveAttribute('href', '/jobs/backend-engineer-intern-go');
	});

	it('TC-UX-310 below 1280px (no onselect) there is no preview button', async () => {
		const screen = render(Harness, { job: job() });
		await expect.element(screen.getByRole('link', { name: LONG })).toBeVisible();
		expect(
			screen.getByRole('button', { name: m.search_preview_job({ title: LONG }) }).elements()
		).toHaveLength(0);
	});

	it('TC-UX-310 a click on a disabled bookmark does not preview the job', async () => {
		Object.assign(auth, { status: 'authenticated', role: 'seeker' });
		const onselect = vi.fn();
		const screen = render(Harness, { job: job(), onselect });
		const save = screen.getByTestId('save-job');
		await expect.element(save).toBeDisabled();
		// A disabled button takes no pointer events, so the click lands on what is under it.
		const r = save.element().getBoundingClientRect();
		const hit = document.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2);
		expect(hit).not.toBeNull();
		hit!.dispatchEvent(new MouseEvent('click', { bubbles: true, cancelable: true, button: 0 }));
		expect(onselect).not.toHaveBeenCalled();
	});
});

// An unbreakable title (job titles are free text up to 255 characters) wraps inside the card
// at every width instead of spilling past its border.
describe('TC-UX-310 JobCard with an unbreakable title', () => {
	const TOKEN = 'Backend_Platform_Pembayaran_dan_Infrastruktur_Data_Engineer_Intern_Go';

	for (const [name, onselect] of [
		['list-detail', () => {}],
		['phone', undefined]
	] as const) {
		it(`TC-UX-310 keeps the title inside the card (${name})`, async () => {
			if (!onselect) await page.viewport(320, 800);
			const screen = render(Harness, { job: job({ title: TOKEN }), onselect });
			const link = screen.getByRole('link', { name: TOKEN });
			await expect.element(link).toBeVisible();
			const card = page.getByTestId('job-card').element();
			const heading = link.element().parentElement!;
			expect(link.element().getBoundingClientRect().width).toBeLessThanOrEqual(
				heading.getBoundingClientRect().width
			);
			expect(heading.scrollWidth).toBeLessThanOrEqual(heading.clientWidth);
			expect(card.scrollWidth).toBeLessThanOrEqual(card.clientWidth);
		});
	}
});
