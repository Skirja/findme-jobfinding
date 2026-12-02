import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../layout.css';
import { m } from '#lib/paraglide/messages.js';
import HelpHarness from './HelpHarness.testing.svelte';

// The page renders Meta.svelte, which builds absolute URLs from `page.url.origin`. In the
// Vitest browser iframe that origin is not always a valid base, so the test pins it like the
// other page tests do.
vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return { page: fixture.fakePage };
});

// TC-UX-701 (audit publik-04, 320 px): the links of the list of questions keep the same
// breathing room whether a question fits on one line or wraps, so two wrapped questions never
// run into each other.

describe('TC-UX-701 help list of questions', () => {
	it('TC-UX-701 every question link keeps space above and below its text at 320 px', async () => {
		await page.viewport(320, 800);
		render(HelpHarness);
		const nav = page.getByRole('navigation', { name: m.help_contents() });
		await expect.element(nav).toBeVisible();
		const links = nav.getByRole('link').elements();
		expect(links.length).toBeGreaterThan(1);
		let wrapped = 0;
		for (const link of links) {
			const box = link.getBoundingClientRect();
			const range = document.createRange();
			range.selectNodeContents(link);
			const text = range.getBoundingClientRect();
			const lineHeight = parseFloat(getComputedStyle(link).lineHeight);
			if (text.height > lineHeight * 1.5) wrapped++;
			expect(text.top - box.top, link.textContent ?? '').toBeGreaterThanOrEqual(8);
			expect(box.bottom - text.bottom, link.textContent ?? '').toBeGreaterThanOrEqual(8);
		}
		// The case of the audit: at 320 px some questions do wrap.
		expect(wrapped).toBeGreaterThan(0);
	});
});
