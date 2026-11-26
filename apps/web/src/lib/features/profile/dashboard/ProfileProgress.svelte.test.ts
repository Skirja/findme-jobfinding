import { tick } from 'svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { cdp, page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../../routes/layout.css';
import type { ProfileCompletenessItem } from './missions';

// TC-UX-401 / TC-UX-402 (U4, UI-27, design §B.6, ADR-0038): the seeker dashboard's progress
// block. The ring is a progressbar with the percentage as text (never colour or shape alone)
// and the tier name; the missions are links to the profile anchors, heaviest first. The
// celebration appears only when a tier threshold is crossed while the page is open, never for
// the value the page loaded with; it is announced through a polite live region, and under
// reduced motion it keeps the text but drops every particle.

vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

const { default: ProfileProgress } = await import('./ProfileProgress.svelte');
const { createCompletenessTracker } = await import('./celebration');
const { createHiddenCards } = await import('./hidden.svelte');
const { m } = await import('#lib/paraglide/messages.js');

/** FR-203 items completed up to `pct` in SRS order (pct is one of the fixture's steps). */
function items(completed: ProfileCompletenessItem['key'][]): ProfileCompletenessItem[] {
	const all: [ProfileCompletenessItem['key'], number][] = [
		['full_name', 10],
		['headline', 10],
		['bio', 10],
		['phone', 5],
		['location', 5],
		['avatar', 10],
		['education', 15],
		['experience', 10],
		['skills', 15],
		['resume', 10]
	];
	return all.map(([key, weight]) => ({ key, weight, completed: completed.includes(key) }));
}

const AT_25 = items(['full_name', 'headline', 'phone']);
const AT_40 = items(['full_name', 'headline', 'phone', 'education']);
const AT_45 = items(['full_name', 'headline', 'phone', 'location', 'education']);
const FULL = items(AT_25.map((i) => i.key));

function props(
	completeness: number,
	list: ProfileCompletenessItem[],
	tracker = createCompletenessTracker()
) {
	return {
		owner: 'user-1',
		completeness,
		items: list,
		tracker,
		hidden: createHiddenCards(() => null)
	};
}

const status = () => page.getByRole('status');
const particles = () => document.querySelectorAll('[data-celebration-particle]');

describe('TC-UX-401 dashboard progress and missions', () => {
	it('TC-UX-401 shows the percentage as text, the tier name and a labelled progressbar', async () => {
		render(ProfileProgress, props(45, AT_45));
		const bar = page.getByRole('progressbar', { name: m.profile_completeness_label() });
		await expect.element(bar).toHaveAttribute('aria-valuenow', '45');
		await expect.element(page.getByText('45%', { exact: true })).toBeVisible();
		await expect
			.element(page.getByText(m.seeker_dash_tier_label({ tier: m.seeker_dash_tier_berkembang() })))
			.toBeVisible();
		await expect
			.element(
				page.getByText(
					m.seeker_dash_next_tier({ points: 16, tier: m.seeker_dash_tier_siap_melamar() })
				)
			)
			.toBeVisible();
	});

	it('TC-UX-401 lists the open items as links to their profile anchors, heaviest first', async () => {
		render(ProfileProgress, props(45, AT_45));
		const list = page.getByRole('list', { name: m.seeker_dash_missions_title() });
		const links = list.getByRole('link').all();
		expect(links.map((l) => l.element().getAttribute('href'))).toEqual([
			'/seeker/profile#skills',
			'/seeker/profile#basics',
			'/seeker/profile#basics',
			'/seeker/profile#experiences',
			'/seeker/profile#resumes'
		]);
		await expect.element(links[0]).toHaveTextContent(m.seeker_dash_mission_skills());
		await expect.element(links[0]).toHaveTextContent(m.seeker_dash_mission_points({ points: 15 }));
	});

	it('TC-UX-401 a breakdown that does not add up shows the server number without missions', async () => {
		render(ProfileProgress, props(50, AT_45));
		await expect.element(page.getByText('50%', { exact: true })).toBeVisible();
		await expect.element(page.getByText(m.seeker_dash_missions_unavailable())).toBeVisible();
		expect(page.getByRole('list', { name: m.seeker_dash_missions_title() }).elements()).toEqual([]);
	});

	it('TC-UX-401 below Siap Melamar the card says applying is open at any time (UC-04, ADR-0038)', async () => {
		const view = render(ProfileProgress, props(25, AT_25));
		await expect.element(page.getByText(m.seeker_dash_apply_open())).toBeVisible();
		await view.rerender(props(45, AT_45));
		await expect.element(page.getByText(m.seeker_dash_apply_open())).toBeVisible();
		await view.rerender(props(100, FULL));
		await expect.element(page.getByText(m.seeker_dash_apply_open())).not.toBeInTheDocument();
	});

	it('TC-UX-401 the progress and mission cards can be hidden', async () => {
		const p = props(45, AT_45);
		render(ProfileProgress, p);
		await page
			.getByRole('button', { name: `${m.seeker_dash_hide()} ${m.seeker_dash_missions_title()}` })
			.click();
		expect(p.hidden.isHidden('missions')).toBe(true);
		await expect
			.element(page.getByRole('heading', { name: m.seeker_dash_missions_title() }))
			.not.toBeInTheDocument();
		await page
			.getByRole('button', { name: `${m.seeker_dash_hide()} ${m.seeker_dash_progress_title()}` })
			.click();
		expect(p.hidden.isHidden('progress')).toBe(true);
	});
});

describe('TC-UX-402 tier celebration', () => {
	afterEach(async () => {
		await cdp().send('Emulation.setEmulatedMedia', { features: [] });
	});

	it('TC-UX-402 never celebrates the value the page loaded with', async () => {
		render(ProfileProgress, props(100, FULL));
		await expect.element(status()).toBeInTheDocument();
		await expect.element(status()).toHaveAttribute('aria-live', 'polite');
		expect(status().element().textContent?.trim()).toBe('');
		expect(particles().length).toBe(0);
	});

	it('TC-UX-402 celebrates a threshold crossed on the page, once, with live text and particles', async () => {
		const tracker = createCompletenessTracker();
		const view = render(ProfileProgress, props(25, AT_25, tracker));
		expect(status().element().textContent?.trim()).toBe('');

		await view.rerender(props(40, AT_40, tracker));
		const text = m.seeker_dash_celebrate_title({ tier: m.seeker_dash_tier_berkembang() });
		await expect.element(status()).toHaveTextContent(text);
		const count = particles().length;
		expect(count).toBeGreaterThanOrEqual(16);
		expect(count).toBeLessThanOrEqual(24);
		for (const p of particles()) expect(p.closest('[aria-hidden="true"]')).not.toBeNull();

		await expect.element(page.getByRole('region', { name: text })).toBeVisible();
		await expect.element(page.getByTestId('celebration')).toBeVisible();
		await page.getByRole('button', { name: m.seeker_dash_celebrate_close() }).click();
		expect(particles().length).toBe(0);
		await expect.element(page.getByRole('region', { name: text })).not.toBeInTheDocument();
	});

	it('TC-UX-402 a crossing found when the dashboard mounts is announced after its live region exists', async () => {
		// Back from the profile editor: the tracker saw 25 % earlier in the session.
		const tracker = createCompletenessTracker();
		tracker.observe('user-1', 25);
		render(ProfileProgress, props(40, AT_40, tracker));
		await tick();
		await expect.element(status()).toBeInTheDocument();
		// Text inserted in the same task as its live region is not announced: it comes later.
		expect(status().element().textContent?.trim()).toBe('');
		await expect
			.element(status())
			.toHaveTextContent(m.seeker_dash_celebrate_title({ tier: m.seeker_dash_tier_berkembang() }));
	});

	it('TC-UX-402 closing the celebration keeps focus in the progress card', async () => {
		const tracker = createCompletenessTracker();
		const view = render(ProfileProgress, props(25, AT_25, tracker));
		await view.rerender(props(40, AT_40, tracker));
		const close = page.getByRole('button', { name: m.seeker_dash_celebrate_close() });
		await close.click();
		await expect.element(close).not.toBeInTheDocument();
		await expect
			.element(page.getByRole('heading', { name: m.seeker_dash_progress_title() }))
			.toHaveFocus();
	});

	it('TC-UX-402 a crossing while the progress card is hidden is not replayed when it is shown again', async () => {
		const tracker = createCompletenessTracker();
		const p = props(25, AT_25, tracker);
		const view = render(ProfileProgress, p);
		p.hidden.hide('progress');
		await view.rerender({ ...p, completeness: 40, items: AT_40 });
		p.hidden.showAll();
		await expect
			.element(page.getByRole('heading', { name: m.seeker_dash_progress_title() }))
			.toBeVisible();
		await new Promise((r) => setTimeout(r, 300));
		await expect.element(page.getByTestId('celebration')).not.toBeInTheDocument();
		expect(status().element().textContent?.trim()).toBe('');
		expect(particles().length).toBe(0);
	});

	it('TC-UX-402 hiding the progress card ends its celebration: showing it again replays nothing', async () => {
		const tracker = createCompletenessTracker();
		const p = props(25, AT_25, tracker);
		const view = render(ProfileProgress, p);
		await view.rerender({ ...p, completeness: 40, items: AT_40 });
		await expect.element(page.getByTestId('celebration')).toBeVisible();
		await page
			.getByRole('button', { name: `${m.seeker_dash_hide()} ${m.seeker_dash_progress_title()}` })
			.click();
		p.hidden.showAll();
		await expect
			.element(page.getByRole('heading', { name: m.seeker_dash_progress_title() }))
			.toBeVisible();
		await new Promise((r) => setTimeout(r, 300));
		await expect.element(page.getByTestId('celebration')).not.toBeInTheDocument();
		expect(status().element().textContent?.trim()).toBe('');
	});

	it('TC-UX-402 under reduced motion the text stays and no particle is drawn', async () => {
		await cdp().send('Emulation.setEmulatedMedia', {
			features: [{ name: 'prefers-reduced-motion', value: 'reduce' }]
		});
		expect(window.matchMedia('(prefers-reduced-motion: reduce)').matches).toBe(true);
		const tracker = createCompletenessTracker();
		const view = render(ProfileProgress, props(25, AT_25, tracker));
		await view.rerender(props(40, AT_40, tracker));
		await expect
			.element(status())
			.toHaveTextContent(m.seeker_dash_celebrate_title({ tier: m.seeker_dash_tier_berkembang() }));
		expect(particles().length).toBe(0);
	});
});
