import { flushSync } from 'svelte';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// TC-UX-205 (U2, T2, TDD §7.5): list pages keep their filter, sort and paging state in the URL
// query. `urlState` reads typed params with defaults (an invalid value falls back to its
// default), writes them with `goto` (replace by default, focus and scroll kept, push on
// request), drops params equal to their default, and keeps unrelated params and the hash.
// `backHref` takes a detail page back to the filtered list it came from.

const app = vi.hoisted(() => ({
	url: new URL('http://localhost/jobs'),
	goto: vi.fn(async () => {})
}));

vi.mock('$app/state', () => ({
	page: {
		get url() {
			return app.url;
		}
	}
}));
vi.mock('$app/navigation', () => ({ goto: app.goto }));

const { backHref, param, parseParams, urlState, withParams } = await import('./url-state.svelte');

const spec = {
	q: param.string('', { max: 20 }),
	page: param.number(1, { min: 1, integer: true }),
	status: param.enum(['open', 'closed', 'all'] as const, 'open'),
	remote: param.boolean(false)
};

function at(href: string) {
	app.url = new URL(href, 'http://localhost');
}

/** Creates the state the way a page does, inside a component-like effect scope. */
function mount<S extends Parameters<typeof urlState>[0]>(s: S) {
	let state!: ReturnType<typeof urlState<S>>;
	const destroy = $effect.root(() => {
		state = urlState(s);
	});
	flushSync();
	return { state, destroy };
}

beforeEach(() => {
	app.goto.mockClear();
	at('/jobs');
	try {
		sessionStorage.clear();
	} catch {
		// Storage can be unavailable; the helpers must cope, and so does the reset.
	}
});

afterEach(() => {
	vi.restoreAllMocks();
});

describe('TC-UX-205 urlState parsing', () => {
	it('TC-UX-205 reads typed values from the query', () => {
		const v = parseParams(spec, new URLSearchParams('q=golang&page=3&status=closed&remote=true'));
		expect(v).toEqual({ q: 'golang', page: 3, status: 'closed', remote: true });
	});

	it('TC-UX-205 uses the defaults when a param is missing or empty', () => {
		expect(parseParams(spec, new URLSearchParams(''))).toEqual({
			q: '',
			page: 1,
			status: 'open',
			remote: false
		});
		expect(parseParams(spec, new URLSearchParams('q=&page='))).toMatchObject({ q: '', page: 1 });
	});

	it('TC-UX-205 falls back to the default for an invalid value', () => {
		const v = parseParams(
			spec,
			new URLSearchParams('q=' + 'x'.repeat(21) + '&page=abc&status=deleted&remote=yes')
		);
		expect(v).toEqual({ q: '', page: 1, status: 'open', remote: false });
		expect(parseParams(spec, new URLSearchParams('page=0')).page).toBe(1);
		expect(parseParams(spec, new URLSearchParams('page=2.5')).page).toBe(1);
		expect(parseParams(spec, new URLSearchParams('page=1e3')).page).toBe(1);
		expect(parseParams(spec, new URLSearchParams('remote=false')).remote).toBe(false);
	});

	it('TC-UX-205 respects number bounds and decimals when allowed', () => {
		const s = { min: param.number(0, { min: 0, max: 10 }) };
		expect(parseParams(s, new URLSearchParams('min=2.5')).min).toBe(2.5);
		expect(parseParams(s, new URLSearchParams('min=11')).min).toBe(0);
		expect(parseParams(s, new URLSearchParams('min=-1')).min).toBe(0);
	});
});

describe('TC-UX-205 urlState serializing', () => {
	it('TC-UX-205 writes changed values and drops values equal to their default', () => {
		const url = new URL('http://localhost/jobs?q=go&page=4');
		const next = withParams(spec, url, { page: 1, status: 'closed' });
		expect(next.searchParams.get('q')).toBe('go');
		expect(next.searchParams.has('page')).toBe(false);
		expect(next.searchParams.get('status')).toBe('closed');
	});

	it('TC-UX-205 an undefined value resets the param to its default', () => {
		const url = new URL('http://localhost/jobs?q=go&remote=true');
		const next = withParams(spec, url, { remote: undefined });
		expect(next.search).toBe('?q=go');
	});

	it('TC-UX-205 keeps unrelated params and the hash', () => {
		const url = new URL('http://localhost/jobs?selected=abc&q=go#results');
		const next = withParams(spec, url, { q: 'rust', remote: true });
		expect(next.searchParams.get('selected')).toBe('abc');
		expect(next.searchParams.get('q')).toBe('rust');
		expect(next.searchParams.get('remote')).toBe('true');
		expect(next.hash).toBe('#results');
		expect(next.pathname).toBe('/jobs');
	});

	it('TC-UX-205 never mutates the URL it was given', () => {
		const url = new URL('http://localhost/jobs?q=go');
		withParams(spec, url, { q: 'rust' });
		expect(url.search).toBe('?q=go');
	});
});

describe('TC-UX-205 urlState navigation', () => {
	it('TC-UX-205 exposes the current values of the page URL', () => {
		at('/jobs?status=all&page=2');
		const { state, destroy } = mount(spec);
		expect(state.values).toEqual({ q: '', page: 2, status: 'all', remote: false });
		at('/jobs?status=closed');
		expect(state.values.status).toBe('closed');
		destroy();
	});

	it('TC-UX-205 replaces the history entry by default and keeps focus and scroll', async () => {
		at('/jobs?selected=abc#top');
		const { state, destroy } = mount(spec);
		await state.set({ q: 'design', page: 1 });
		expect(app.goto).toHaveBeenCalledTimes(1);
		expect(app.goto).toHaveBeenCalledWith('/jobs?selected=abc&q=design#top', {
			replace: true,
			reset: false
		});
		destroy();
	});

	it('TC-UX-205 pushes a history entry on request', async () => {
		const { state, destroy } = mount(spec);
		await state.set({ page: 2 }, { push: true });
		expect(app.goto).toHaveBeenCalledWith('/jobs?page=2', { replace: false, reset: false });
		destroy();
	});

	it('TC-UX-205 can push by default for the whole state', async () => {
		let state!: ReturnType<typeof urlState<typeof spec>>;
		const destroy = $effect.root(() => {
			state = urlState(spec, { push: true });
		});
		flushSync();
		await state.set({ status: 'all' });
		expect(app.goto).toHaveBeenCalledWith('/jobs?status=all', { replace: false, reset: false });
		destroy();
	});

	it('TC-UX-205 does not navigate when nothing changes', async () => {
		at('/jobs?q=go');
		const { state, destroy } = mount(spec);
		await state.set({ q: 'go', page: 1 });
		expect(app.goto).not.toHaveBeenCalled();
		destroy();
	});

	it('TC-UX-205 builds hrefs for crawlable links without navigating', () => {
		at('/jobs?q=go#list');
		const { state, destroy } = mount(spec);
		expect(state.href({ page: 3 })).toBe('/jobs?q=go&page=3#list');
		expect(state.href({ q: undefined })).toBe('/jobs#list');
		expect(app.goto).not.toHaveBeenCalled();
		destroy();
	});
});

describe('TC-UX-205 backHref', () => {
	it('TC-UX-205 returns the fallback when no list was visited', () => {
		expect(backHref('/jobs')).toBe('/jobs');
	});

	it('TC-UX-205 returns to the filtered list with its query', () => {
		at('/jobs?q=go&page=2');
		const { destroy } = mount(spec);
		destroy();
		at('/jobs/backend-engineer');
		expect(backHref('/jobs')).toBe('/jobs?q=go&page=2');
	});

	it('TC-UX-205 keeps the latest list URL, also after the filters are cleared', () => {
		at('/employer/jobs?status=closed');
		mount(spec).destroy();
		at('/employer/jobs');
		mount(spec).destroy();
		expect(backHref('/employer/jobs')).toBe('/employer/jobs');
	});

	it('TC-UX-205 only returns a list of the same path as the fallback', () => {
		at('/employer/jobs?status=closed');
		mount(spec).destroy();
		expect(backHref('/employer/applicants')).toBe('/employer/applicants');
		expect(backHref('/employer/jobs')).toBe('/employer/jobs?status=closed');
	});

	it('TC-UX-205 ignores a stored value that is not an in-app path of that list', () => {
		sessionStorage.setItem('findme:list:/jobs', '//evil.example/jobs?q=x');
		expect(backHref('/jobs')).toBe('/jobs');
		sessionStorage.setItem('findme:list:/jobs', '/admin/users?q=x');
		expect(backHref('/jobs')).toBe('/jobs');
	});

	it('TC-UX-205 falls back when storage is unavailable', () => {
		vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
			throw new Error('blocked');
		});
		vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
			throw new Error('blocked');
		});
		at('/jobs?q=go');
		expect(() => mount(spec).destroy()).not.toThrow();
		expect(backHref('/jobs')).toBe('/jobs');
	});
});
