import { SvelteURL } from 'svelte/reactivity';

// Test-only stand-ins for `page` and `navigating` from $app/state (TC-UX-204): reactive objects
// with the fields the shell reads, so a test can put the shell on any route. Never import this
// from app code.
type FakePage = {
	url: URL;
	route: { id: string | null };
	params: Record<string, string>;
	status: number;
	error: null;
	data: Record<string, unknown>;
	form: null;
	state: Record<string, unknown>;
};

export const fakePage = $state<FakePage>({
	url: new SvelteURL('http://localhost/'),
	route: { id: '/(marketing)' },
	params: {},
	status: 200,
	error: null,
	data: {},
	form: null,
	state: {}
});

export const fakeNavigating = $state<{ from: null; to: null; type: null }>({
	from: null,
	to: null,
	type: null
});

/** Puts the fake page on `path` (unlocalized) with the given route ID. */
export function visit(path: string, routeId: string): void {
	fakePage.url = new SvelteURL(path, 'http://localhost');
	fakePage.route = { id: routeId };
}
