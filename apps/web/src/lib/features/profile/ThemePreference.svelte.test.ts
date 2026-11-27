import { afterEach, describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import { setMode, userPrefersMode } from 'mode-watcher';

// design-system-22 (U7, ADR-0037 decision on the theme toggle): the top bar toggles light and
// dark only; "Sistem" lives in the settings. The seeker settings page and the notification
// preferences (the settings page of every other role) offer Terang / Gelap / Sistem, and
// choosing Sistem follows the device again.

vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
vi.mock('$app/navigation', () => ({
	afterNavigate: () => {},
	beforeNavigate: () => {},
	onNavigate: () => {},
	disableScrollHandling: () => {},
	goto: vi.fn(async () => {}),
	invalidate: vi.fn(async () => {}),
	invalidateAll: vi.fn(async () => {}),
	refreshAll: vi.fn(async () => {}),
	preloadCode: vi.fn(async () => {}),
	preloadData: vi.fn(async () => {}),
	pushState: vi.fn(),
	replaceState: vi.fn(),
	snapshot: {}
}));
vi.mock('#lib/features/profile/queries.js', () => ({
	createProfileQuery: () => ({ isPending: true, isError: false, data: undefined }),
	createUpdateProfile: () => ({ mutateAsync: vi.fn(), isPending: false })
}));
vi.mock('#lib/features/notifications/queries.js', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createPreferencesQuery: () => ({ isPending: true, isError: false, data: undefined })
}));
vi.mock('#lib/features/notifications/queries', async (importOriginal) => ({
	...(await importOriginal<object>()),
	createPreferencesQuery: () => ({ isPending: true, isError: false, data: undefined })
}));

const { default: Host } = await import('#lib/features/cms/Host.testing.svelte');
const { default: SeekerSettings } = await import('../../../routes/seeker/settings/+page.svelte');
const { default: NotificationPreferences } =
	await import('#lib/features/notifications/PreferencesPage.svelte');

const LABELS = { id: ['Terang', 'Gelap', 'Sistem'] };

afterEach(() => setMode('system'));

for (const [name, component] of [
	['seeker settings', SeekerSettings],
	['notification preferences', NotificationPreferences]
] as const) {
	describe(`design-system-22 theme choice on the ${name}`, () => {
		it('design-system-22 offers Terang, Gelap and Sistem; Sistem follows the device again', async () => {
			setMode('dark');
			render(Host, { props: { component } });
			for (const label of LABELS.id) {
				await expect.element(page.getByRole('radio', { name: label, exact: true })).toBeVisible();
			}
			await expect
				.element(page.getByRole('radio', { name: 'Gelap', exact: true }))
				.toHaveAttribute('aria-checked', 'true');
			await page.getByRole('radio', { name: 'Sistem', exact: true }).click();
			await expect.poll(() => userPrefersMode.current).toBe('system');
			await page.getByRole('radio', { name: 'Terang', exact: true }).click();
			await expect.poll(() => userPrefersMode.current).toBe('light');
		});
	});
}
