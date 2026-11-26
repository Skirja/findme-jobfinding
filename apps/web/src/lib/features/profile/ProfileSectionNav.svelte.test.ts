import '../../../routes/layout.css';
import { afterEach, describe, expect, it } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { m } from '#lib/paraglide/messages.js';
import SectionNavHarness from './SectionNavHarness.testing.svelte';

// TC-UX-408 (U4, design §B.7, seeker-07): the profile's section navigation. It links every
// section by its anchor, marks the section in view with aria-current="location" (scrollspy),
// is a scrolling chip bar on compact widths and a sticky side list from lg (1024 px).

const sections = [
	{ id: 'basics', label: 'Informasi dasar' },
	{ id: 'resumes', label: 'CV' },
	{ id: 'experiences', label: 'Pengalaman' },
	{ id: 'skills', label: 'Keahlian' },
	{ id: 'video', label: 'Video CV' }
];

const nav = () => page.getByRole('navigation', { name: m.profile_sections_nav() });
const link = (name: string) => nav().getByRole('link', { name, exact: true });

function current(): string[] {
	return [...document.querySelectorAll('a[aria-current="location"]')].map(
		(a) => a.getAttribute('href') ?? ''
	);
}

afterEach(() => {
	window.scrollTo(0, 0);
});

describe('TC-UX-408 profile section navigation', () => {
	it('TC-UX-408 links every section by its anchor', async () => {
		await page.viewport(1280, 800);
		await render(SectionNavHarness, { sections });
		await expect.element(nav()).toBeVisible();
		for (const s of sections) {
			await expect.element(link(s.label)).toHaveAttribute('href', `#${s.id}`);
		}
	});

	it('TC-UX-408 marks the section in view with aria-current="location"', async () => {
		await page.viewport(1280, 800);
		await render(SectionNavHarness, { sections });
		await expect.poll(current).toEqual(['#basics']);

		document.getElementById('skills')?.scrollIntoView({ block: 'start' });
		await expect.poll(current).toEqual(['#skills']);
		await expect.element(link('Keahlian')).toHaveAttribute('aria-current', 'location');
		await expect.element(link('CV')).not.toHaveAttribute('aria-current');

		document.getElementById('resumes')?.scrollIntoView({ block: 'start' });
		await expect.poll(current).toEqual(['#resumes']);
	});

	it('TC-UX-408 a chosen section is current at once and while the page scrolls to it', async () => {
		await page.viewport(1280, 800);
		await render(SectionNavHarness, { sections });
		await expect.poll(current).toEqual(['#basics']);
		(link('Video CV').element() as HTMLElement).click();
		await expect.poll(current).toEqual(['#video']);
		// On its way down a smooth scroll passes the sections in between.
		document.getElementById('experiences')?.scrollIntoView({ block: 'start' });
		await new Promise((r) => setTimeout(r, 200));
		expect(current()).toEqual(['#video']);
		// Once the jump is over, the scrollspy follows the page again.
		await new Promise((r) => setTimeout(r, 1000));
		document.getElementById('resumes')?.scrollIntoView({ block: 'start' });
		await expect.poll(current).toEqual(['#resumes']);
	});

	it('TC-UX-408 is a sticky side list from lg', async () => {
		await page.viewport(1280, 800);
		await render(SectionNavHarness, { sections });
		const list = nav().element().querySelector('ul');
		expect(list).not.toBeNull();
		expect(getComputedStyle(list as HTMLElement).flexDirection).toBe('column');
		expect(getComputedStyle(nav().element()).position).toBe('sticky');
	});

	it('TC-UX-408 is a scrolling chip bar with 44 px targets on compact widths', async () => {
		await page.viewport(375, 800);
		await render(SectionNavHarness, { sections });
		const list = nav().element().querySelector('ul') as HTMLElement;
		expect(getComputedStyle(list).flexDirection).toBe('row');
		expect(['auto', 'scroll']).toContain(getComputedStyle(list).overflowX);
		expect(getComputedStyle(nav().element()).position).toBe('sticky');
		expect(document.documentElement.scrollWidth).toBeLessThanOrEqual(375);
		for (const s of sections) {
			const box = link(s.label).element().getBoundingClientRect();
			expect(box.height).toBeGreaterThanOrEqual(44);
		}
	});

	it('TC-UX-408 below lg the sticky chip bar never covers the focused field (WCAG 2.4.11)', async () => {
		await page.viewport(375, 700);
		await render(SectionNavHarness, { sections });
		const field = (n: number) =>
			page.getByTestId(`field-experiences-${n}`).element() as HTMLElement;
		const bar = nav().element().getBoundingClientRect();
		// The second field sits just under the stuck chip bar, still inside the viewport: the
		// browser sees it as visible, so moving focus to it does not scroll by itself.
		window.scrollBy(0, field(2).getBoundingClientRect().top - (bar.bottom - 24));
		await expect.poll(() => nav().element().getBoundingClientRect().top).toBe(bar.top);
		field(3).focus();
		await userEvent.keyboard('{Shift>}{Tab}{/Shift}');
		expect(document.activeElement).toBe(field(2));
		await expect
			.poll(
				() => {
					const box = field(2).getBoundingClientRect();
					return document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2);
				},
				{ message: 'the focused field is hidden behind the chip bar' }
			)
			.toBe(field(2));
	});
});
