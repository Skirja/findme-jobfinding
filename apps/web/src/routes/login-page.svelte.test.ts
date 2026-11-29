import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';

// auth-comms-02 (U7): a new account through OAuth from the login page needs the age
// confirmation, which only the sign-up page asks for. When the callback returns to
// /login?error=age_confirmation_required, the message names the sign-up page and links to it,
// keeping where the visitor was going.

vi.mock('$app/state', async () => {
	const fixture = await import('#lib/components/shell/app-shell.testing.svelte.js');
	return {
		page: fixture.fakePage,
		navigating: fixture.fakeNavigating,
		updated: { current: false, check: async () => false }
	};
});
vi.mock('$app/paths', () => ({ resolve: (path: string) => path }));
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

const { visit } = await import('#lib/components/shell/app-shell.testing.svelte.js');
const { default: Host } = await import('#lib/features/cms/Host.testing.svelte');
const { default: LoginPage } = await import('./(auth)/login/+page.svelte');
const { m } = await import('#lib/paraglide/messages.js');

describe('auth-comms-02 OAuth age confirmation from the login page', () => {
	it('auth-comms-02 the age error links to sign-up with next, and its copy names the sign-up page', async () => {
		visit('/login?error=age_confirmation_required&next=%2Fjobs%2Fabc', '/(auth)/login');
		const { container } = await render(Host, { props: { component: LoginPage } });
		const alert = [...container.querySelectorAll('[role="alert"]')].find((a) =>
			a.textContent?.includes(m.auth_oauth_err_age_confirmation_required())
		);
		expect(alert).toBeDefined();
		const link = alert!.querySelector<HTMLAnchorElement>('a[href^="/register"]');
		expect(link).not.toBeNull();
		const url = new URL(link!.getAttribute('href')!, 'http://localhost');
		expect(url.pathname).toBe('/register');
		expect(url.searchParams.get('next')).toBe('/jobs/abc');
		expect(m.auth_oauth_err_age_confirmation_required({}, { locale: 'id' })).toMatch(/Daftar/);
		expect(m.auth_oauth_err_age_confirmation_required({}, { locale: 'en' })).toMatch(/sign-up/i);
	});

	it('auth-comms-02 other OAuth errors show no sign-up link in the alert', async () => {
		visit('/login?error=oauth_denied', '/(auth)/login');
		const { container } = await render(Host, { props: { component: LoginPage } });
		const alert = [...container.querySelectorAll('[role="alert"]')].find((a) =>
			a.textContent?.includes(m.auth_oauth_err_oauth_denied())
		);
		expect(alert).toBeDefined();
		expect(alert!.querySelector('a')).toBeNull();
	});
});
