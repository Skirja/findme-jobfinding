import { describe, expect, it, vi } from 'vitest';
import { emptyOrganizationFilter } from './params';

// U7 leftover from U6 (FR-708, design doc §B.14): the logos and photos of the organization
// verification queue are presigned for 5 minutes, so the queue is read again before they
// expire. The interval stops in a background tab; like the campus evidence (TC-UX-601), a tab
// that comes back after that reads the queue again at once instead of showing expired URLs.

// The options the page hands to TanStack, observed here without a component.
vi.mock('@tanstack/svelte-query', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createQuery: (options: () => unknown) => options()
}));

const { createPendingOrganizationsQuery, REVIEW_URL_REFRESH_MS } = await import('./queries');

describe('admin-org-queue-focus organization verification queue refresh', () => {
	it('admin-org-queue-focus refreshes before the presigned URLs expire and when the tab is back', () => {
		const options = createPendingOrganizationsQuery(() => emptyOrganizationFilter()) as unknown as {
			staleTime: number;
			refetchInterval: number;
			refetchOnWindowFocus: boolean;
		};
		expect(options.staleTime).toBe(REVIEW_URL_REFRESH_MS);
		expect(options.refetchInterval).toBe(REVIEW_URL_REFRESH_MS);
		expect(REVIEW_URL_REFRESH_MS).toBeLessThan(5 * 60_000);
		expect(options.refetchOnWindowFocus).toBe(true);
	});
});
