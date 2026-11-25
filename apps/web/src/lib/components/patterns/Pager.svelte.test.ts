import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { page as browser } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import Pager from './Pager.svelte';

// TC-UX-107 (U1, T10, audit public-09): one numbered pager for every list. It is a labelled
// <nav>, marks the current page with aria-current, collapses long runs into an ellipsis, disables
// previous/next at the ends, reports the chosen page and moves focus to the results heading.

let target: HTMLHeadingElement;

beforeEach(async () => {
	await browser.viewport(1024, 768);
	target = document.createElement('h2');
	target.id = 'results-heading';
	target.textContent = 'Hasil';
	document.body.prepend(target);
});

afterEach(() => {
	target.remove();
});

describe('TC-UX-107 Pager', () => {
	it('TC-UX-107 is a labelled nav with numbered buttons and aria-current', async () => {
		const screen = await render(Pager, { page: 5, total: 10, onchange: () => {} });
		const nav = screen.getByRole('navigation', { name: m.common_pager_label() });
		await expect.element(nav).toBeVisible();

		const current = nav.getByRole('button', {
			name: m.common_pager_page({ page: 5 }),
			exact: true
		});
		await expect.element(current).toHaveAttribute('aria-current', 'page');
		for (const p of [1, 4, 6, 10]) {
			const btn = nav.getByRole('button', { name: m.common_pager_page({ page: p }), exact: true });
			await expect.element(btn).toBeVisible();
			await expect.element(btn).not.toHaveAttribute('aria-current');
		}
		// Pages 2–3 and 7–9 are collapsed: two ellipses, hidden from assistive tech.
		const ellipses = screen.container.querySelectorAll('[data-pager-ellipsis]');
		expect(ellipses).toHaveLength(2);
		for (const e of ellipses) expect(e.getAttribute('aria-hidden')).toBe('true');
		expect(
			screen.container.querySelector(`[aria-label="${m.common_pager_page({ page: 3 })}"]`)
		).toBeNull();
	});

	it('TC-UX-107 previous is disabled on the first page and next on the last', async () => {
		const first = await render(Pager, { page: 1, total: 3, onchange: () => {} });
		await expect.element(first.getByRole('button', { name: m.common_pager_prev() })).toBeDisabled();
		await expect.element(first.getByRole('button', { name: m.common_pager_next() })).toBeEnabled();
		first.unmount();

		const last = await render(Pager, { page: 3, total: 3, onchange: () => {} });
		await expect.element(last.getByRole('button', { name: m.common_pager_next() })).toBeDisabled();
		await expect.element(last.getByRole('button', { name: m.common_pager_prev() })).toBeEnabled();
	});

	it('TC-UX-107 calls onchange with the chosen page', async () => {
		const chosen: number[] = [];
		const screen = await render(Pager, {
			page: 2,
			total: 6,
			onchange: (p: number) => chosen.push(p)
		});
		await screen
			.getByRole('button', { name: m.common_pager_page({ page: 4 }), exact: true })
			.click();
		await screen.getByRole('button', { name: m.common_pager_next() }).click();
		await screen.getByRole('button', { name: m.common_pager_prev() }).click();
		// The current page is not a change.
		await screen
			.getByRole('button', { name: m.common_pager_page({ page: 2 }), exact: true })
			.click();
		expect(chosen).toEqual([4, 3, 1]);
	});

	it('TC-UX-107 moves focus to the focus target after a change', async () => {
		const screen = await render(Pager, {
			page: 1,
			total: 4,
			onchange: () => {},
			focusTarget: '#results-heading'
		});
		await screen
			.getByRole('button', { name: m.common_pager_page({ page: 2 }), exact: true })
			.click();
		await expect.poll(() => document.activeElement).toBe(target);
		// A heading is not focusable by itself: the pager makes it programmatically focusable.
		expect(target.getAttribute('tabindex')).toBe('-1');
	});

	it('TC-UX-107 accepts an element as focus target', async () => {
		const screen = await render(Pager, {
			page: 2,
			total: 4,
			onchange: () => {},
			focusTarget: () => target
		});
		await screen.getByRole('button', { name: m.common_pager_next() }).click();
		await expect.poll(() => document.activeElement).toBe(target);
	});

	it('TC-UX-107 without a focus target, focus never falls to the body at the first or last page', async () => {
		const screen = await render(Pager, {
			page: 3,
			total: 4,
			onchange: (p: number) => void screen.rerender({ page: p })
		});
		const nav = screen.container.querySelector('nav');
		const keptInPager = () => {
			const active = document.activeElement;
			return (
				active instanceof HTMLElement &&
				active !== document.body &&
				!!nav?.contains(active) &&
				!active.matches(':disabled')
			);
		};

		await screen.getByRole('button', { name: m.common_pager_next() }).click();
		await expect
			.element(screen.getByRole('button', { name: m.common_pager_next() }))
			.toBeDisabled();
		await expect.poll(keptInPager).toBe(true);

		await screen.rerender({ page: 2 });
		await screen.getByRole('button', { name: m.common_pager_prev() }).click();
		await expect
			.element(screen.getByRole('button', { name: m.common_pager_prev() }))
			.toBeDisabled();
		await expect.poll(keptInPager).toBe(true);
	});

	it('TC-UX-107 renders nothing for a single page', async () => {
		const screen = await render(Pager, { page: 1, total: 1, onchange: () => {} });
		expect(screen.container.querySelector('nav')).toBeNull();
	});

	it('TC-UX-107 shows "page x of y" with previous/next on a compact screen', async () => {
		// The narrowest supported width (UI-13): nothing may overflow the bar.
		await browser.viewport(320, 700);
		const screen = await render(Pager, { page: 3, total: 9, onchange: () => {} });
		await expect
			.element(screen.getByText(m.common_pager_status({ page: 3, total: 9 })))
			.toBeVisible();
		await expect.element(screen.getByRole('button', { name: m.common_pager_next() })).toBeVisible();
		const nav = screen.container.querySelector('nav');
		expect(nav).not.toBeNull();
		expect(nav?.scrollWidth).toBeLessThanOrEqual(nav?.clientWidth ?? 0);
		expect(nav?.clientWidth).toBeLessThanOrEqual(320);
	});
});

// TC-UX-313 (U3, TDD §6.5): a pager of public pages (job search, blog, reviews) is crawlable.
// With `href` every page, previous and next is a link to its URL (rel=prev/next, the current
// page aria-current); a plain click still goes through `onchange` and the focus target.
describe('TC-UX-313 Pager with links', () => {
	const href = (p: number) => (p === 1 ? '/jobs?q=a' : `/jobs?q=a&page=${p}`);

	it('TC-UX-313 renders links with rel=prev/next and the current page', async () => {
		const screen = await render(Pager, { page: 2, total: 3, onchange: () => {}, href });
		const nav = screen.getByRole('navigation', { name: m.common_pager_label() });
		const prev = nav.getByRole('link', { name: m.common_pager_prev() });
		const next = nav.getByRole('link', { name: m.common_pager_next() });
		await expect.element(prev).toHaveAttribute('href', '/jobs?q=a');
		await expect.element(prev).toHaveAttribute('rel', 'prev');
		await expect.element(next).toHaveAttribute('href', '/jobs?q=a&page=3');
		await expect.element(next).toHaveAttribute('rel', 'next');
		const current = nav.getByRole('link', { name: m.common_pager_page({ page: 2 }), exact: true });
		await expect.element(current).toHaveAttribute('aria-current', 'page');
		await expect
			.element(nav.getByRole('link', { name: m.common_pager_page({ page: 3 }), exact: true }))
			.toHaveAttribute('href', '/jobs?q=a&page=3');
		expect(screen.container.querySelectorAll('nav button')).toHaveLength(0);
	});

	it('TC-UX-313 a click still reports the page and moves focus to the target', async () => {
		const chosen: number[] = [];
		const screen = await render(Pager, {
			page: 1,
			total: 3,
			onchange: (p: number) => chosen.push(p),
			focusTarget: '#results-heading',
			href
		});
		await screen.getByRole('link', { name: m.common_pager_page({ page: 3 }), exact: true }).click();
		expect(chosen).toEqual([3]);
		await expect.poll(() => document.activeElement).toBe(target);
		expect(location.search).not.toContain('page=3');
	});

	it('TC-UX-313 previous on the first page is not a link anyone can follow', async () => {
		const screen = await render(Pager, { page: 1, total: 3, onchange: () => {}, href });
		const nav = screen.container.querySelector('nav');
		const prev = [...(nav?.querySelectorAll('a') ?? [])].find((a) =>
			a.textContent?.includes(m.common_pager_prev())
		);
		expect(prev?.hasAttribute('href')).toBe(false);
		expect(prev?.getAttribute('aria-disabled')).toBe('true');
	});
});
