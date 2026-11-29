import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import '../../../../routes/layout.css';

// TC-UX-701 (U7 polish, employer-01 mobile): when "Lihat semua lowongan" wraps under the
// "Lowongan terbaru" title on a narrow screen it stays right-aligned, as on desktop, instead of
// starting a padded, off-grid line under the title.

vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));

const { default: RecentJobs } = await import('./RecentJobs.svelte');
const { m } = await import('#lib/paraglide/messages.js');

describe('TC-UX-701 recent jobs header', () => {
	it('TC-UX-701 on mobile "Lihat semua lowongan" keeps to the right edge of the card', async () => {
		await page.viewport(360, 800);
		render(RecentJobs, { props: { jobs: [], pending: false, error: null, retry: () => {} } });
		const link = page.getByRole('link', { name: m.employer_dash_recent_all() });
		await expect.element(link).toBeVisible();
		const header = link.element().parentElement as HTMLElement;
		const right = header.getBoundingClientRect().right;
		expect(Math.abs(link.element().getBoundingClientRect().right - right)).toBeLessThan(1);
	});
});
