import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

// TC-UX-206 (U2, T3, audit H-09/H-10): a form with unsaved changes never loses them silently.
// While the form is dirty, an in-app navigation is held and "Tinggalkan halaman ini?" asks
// first: "Batal" keeps the user on the page, "Tinggalkan" resumes the navigation.
// Closing or reloading the tab gets the browser's own prompt (beforeunload). A clean form
// never asks. Programmatic navigations (the language switch) ask through confirmLeave(). The
// guard is gone once its page is.

type Target = { url: URL; route: { id: string | null }; params: Record<string, string> };
type Nav = {
	type: 'link' | 'goto' | 'popstate' | 'form' | 'leave';
	from: Target | null;
	to: Target | null;
	willUnload: boolean;
	delta?: number;
	cancel: () => void;
};

const kit = vi.hoisted(() => {
	const kit = {
		callbacks: new Set<(nav: Nav) => void>(),
		/** onNavigate callbacks: SvelteKit runs them only for navigations nobody cancelled. */
		onNavigate: new Set<(nav: Nav) => void>(),
		/** Set by the test module: runs the callbacks of a goto() navigation. */
		onGoto: (url: string): unknown => url,
		// Like SvelteKit, goto() runs the beforeNavigate callbacks synchronously.
		goto: vi.fn(async (url: string) => {
			kit.onGoto(url);
		})
	};
	return kit;
});

vi.mock('$app/navigation', async () => {
	const { onMount } = await import('svelte');
	return {
		goto: kit.goto,
		// Like SvelteKit: active while the calling component is mounted.
		beforeNavigate: (cb: (nav: Nav) => void) =>
			onMount(() => {
				kit.callbacks.add(cb);
				return () => kit.callbacks.delete(cb);
			}),
		onNavigate: (cb: (nav: Nav) => void) =>
			onMount(() => {
				kit.onNavigate.add(cb);
				return () => kit.onNavigate.delete(cb);
			})
	};
});

const undo = vi.hoisted(() => ({ flushPendingUndo: vi.fn(async () => {}) }));
vi.mock('#lib/components/patterns/undo-toast.js', () => undo);
vi.mock('#lib/components/patterns/undo-toast', () => undo);

const { confirmLeave, flushOnNavigate } = await import('./unsaved.svelte');
const { m } = await import('#lib/paraglide/messages.js');
const { default: Fixture } = await import('./components/shell/unsaved.fixture.svelte');
const { default: FlushFixture } = await import('./components/shell/flush.fixture.svelte');

const ORIGIN = 'http://localhost';

let lastGoto: ReturnType<typeof navigate> | null = null;
kit.onGoto = (url) => (lastGoto = navigate(url, { type: 'goto' }));

function target(path: string, routeId: string | null): Target {
	return { url: new URL(path, ORIGIN), route: { id: routeId }, params: {} };
}

/** Runs the registered beforeNavigate callbacks the way SvelteKit does, with one shared object. */
function navigate(
	to: string,
	opts: { type?: Nav['type']; from?: string; routeId?: string | null; delta?: number } = {}
) {
	const cancel = vi.fn();
	const routeId = opts.routeId === undefined ? '/employer/jobs' : opts.routeId;
	const nav: Nav = {
		type: opts.type ?? 'link',
		from: target(opts.from ?? '/employer/jobs/new', '/employer/jobs/new'),
		to: target(to, routeId),
		willUnload: routeId === null,
		delta: opts.delta,
		cancel
	};
	let cancelled = false;
	cancel.mockImplementation(() => {
		cancelled = true;
	});
	// Like SvelteKit: every beforeNavigate callback runs, even after one of them cancelled; the
	// onNavigate callbacks run only when the navigation goes ahead inside the app.
	for (const cb of [...kit.callbacks]) cb(nav);
	if (!cancelled && !nav.willUnload && nav.type !== 'leave') {
		for (const cb of [...kit.onNavigate]) cb(nav);
	}
	return { cancel, nav };
}

function unload() {
	const event = new Event('beforeunload', { cancelable: true });
	window.dispatchEvent(event);
	return event;
}

const dialog = () => page.getByRole('dialog', { name: m.shell_unsaved_title() });
const stay = () => page.getByRole('button', { name: m.shell_unsaved_stay() });
const leave = () => page.getByRole('button', { name: m.shell_unsaved_leave() });

beforeEach(() => {
	kit.goto.mockClear();
	lastGoto = null;
	undo.flushPendingUndo.mockClear();
});

afterEach(() => {
	vi.restoreAllMocks();
});

describe('TC-UX-206 unsavedGuard', () => {
	it('TC-UX-206 a clean form lets every navigation through', async () => {
		await render(Fixture, { dirty: false });
		const { cancel } = navigate('/employer/jobs');
		expect(cancel).not.toHaveBeenCalled();
		await expect.element(dialog()).not.toBeInTheDocument();
		expect(unload().defaultPrevented).toBe(false);
	});

	it('TC-UX-206 a dirty form holds the navigation and asks first', async () => {
		await render(Fixture, { dirty: true });
		const { cancel } = navigate('/employer/jobs?status=open');
		expect(cancel).toHaveBeenCalledTimes(1);
		await expect.element(dialog()).toBeVisible();
		await expect.element(dialog()).toHaveTextContent(m.shell_unsaved_body());
		await expect.element(stay()).toHaveFocus();
		expect(kit.goto).not.toHaveBeenCalled();
	});

	it('TC-UX-206 "Batal" keeps the user on the page', async () => {
		await render(Fixture, { dirty: true });
		navigate('/employer/jobs');
		await stay().click();
		await expect.element(dialog()).not.toBeInTheDocument();
		expect(kit.goto).not.toHaveBeenCalled();
	});

	it('TC-UX-206 Escape is the same as staying', async () => {
		await render(Fixture, { dirty: true });
		navigate('/employer/jobs');
		await expect.element(dialog()).toBeVisible();
		await userEvent.keyboard('{Escape}');
		await expect.element(dialog()).not.toBeInTheDocument();
		expect(kit.goto).not.toHaveBeenCalled();
	});

	it('TC-UX-206 "Tinggalkan" resumes the held navigation with its query and hash', async () => {
		await render(Fixture, { dirty: true });
		navigate('/employer/jobs?status=open#list');
		await leave().click();
		await expect.element(dialog()).not.toBeInTheDocument();
		await vi.waitFor(() => expect(kit.goto).toHaveBeenCalledTimes(1));
		expect(kit.goto).toHaveBeenCalledWith('/employer/jobs?status=open#list');
		// The resumed navigation passes the guard once, without asking again.
		expect(lastGoto?.cancel).not.toHaveBeenCalled();
		const later = navigate('/employer/jobs');
		expect(later.cancel).toHaveBeenCalledTimes(1);
		await stay().click();
	});

	it('TC-UX-206 a held back/forward navigation resumes through the history', async () => {
		const go = vi.spyOn(history, 'go').mockImplementation(() => {});
		await render(Fixture, { dirty: true });
		const { cancel } = navigate('/employer/jobs', { type: 'popstate', delta: -1 });
		expect(cancel).toHaveBeenCalledTimes(1);
		await leave().click();
		await vi.waitFor(() => expect(go).toHaveBeenCalledWith(-1));
		expect(kit.goto).not.toHaveBeenCalled();
	});

	it('TC-UX-206 closing or reloading a dirty page gets the browser prompt', async () => {
		await render(Fixture, { dirty: true });
		expect(unload().defaultPrevented).toBe(true);
		// The tab is leaving: SvelteKit's `leave` navigation is left to the browser prompt.
		const { cancel } = navigate('/employer/jobs', { type: 'leave' });
		expect(cancel).not.toHaveBeenCalled();
		await expect.element(dialog()).not.toBeInTheDocument();
	});

	it('TC-UX-206 shows a page-specific message when given', async () => {
		await render(Fixture, { dirty: true, message: 'Draf lowongan belum disimpan.' });
		navigate('/employer/jobs');
		await expect.element(dialog()).toHaveTextContent('Draf lowongan belum disimpan.');
		await stay().click();
	});

	it('TC-UX-206 sameRouteOk lets query and hash changes of the same page through', async () => {
		await render(Fixture, { dirty: true, sameRouteOk: true });
		const same = navigate('/employer/jobs/new?step=2#salary', { routeId: '/employer/jobs/new' });
		expect(same.cancel).not.toHaveBeenCalled();
		const other = navigate('/employer/jobs');
		expect(other.cancel).toHaveBeenCalledTimes(1);
		await stay().click();
	});

	it('TC-UX-206 without sameRouteOk a query change of the same page asks too', async () => {
		await render(Fixture, { dirty: true });
		const same = navigate('/employer/jobs/new?step=2', { routeId: '/employer/jobs/new' });
		expect(same.cancel).toHaveBeenCalledTimes(1);
		await stay().click();
	});

	it('TC-UX-206 follows the dirty state as it changes', async () => {
		const { rerender } = await render(Fixture, { dirty: false });
		expect(navigate('/employer/jobs').cancel).not.toHaveBeenCalled();
		await rerender({ dirty: true });
		expect(navigate('/employer/jobs').cancel).toHaveBeenCalledTimes(1);
		await stay().click();
	});

	it('TC-UX-206 is unregistered when its page is destroyed', async () => {
		const screen = await render(Fixture, { dirty: true });
		await screen.unmount();
		expect(kit.callbacks.size).toBe(0);
		expect(unload().defaultPrevented).toBe(false);
		await expect(confirmLeave()).resolves.toBe(true);
	});
});

describe('TC-UX-206 confirmLeave', () => {
	it('TC-UX-206 resolves true at once when nothing is dirty', async () => {
		await render(Fixture, { dirty: false });
		await expect(confirmLeave()).resolves.toBe(true);
		await expect.element(dialog()).not.toBeInTheDocument();
	});

	it('TC-UX-206 asks first and resolves false on "Batal"', async () => {
		await render(Fixture, { dirty: true });
		const answer = confirmLeave();
		await expect.element(dialog()).toBeVisible();
		await stay().click();
		await expect(answer).resolves.toBe(false);
		expect(unload().defaultPrevented).toBe(true);
	});

	it('TC-UX-206 resolves true on "Tinggalkan" and lets the reload through once', async () => {
		await render(Fixture, { dirty: true });
		const answer = confirmLeave();
		await leave().click();
		await expect(answer).resolves.toBe(true);
		// The language switch reloads the page next: no second, native prompt.
		expect(unload().defaultPrevented).toBe(false);
		expect(unload().defaultPrevented).toBe(true);
	});
});

describe('TC-UX-206 flushOnNavigate', () => {
	it('TC-UX-206 commits pending undo actions before an in-app navigation', async () => {
		await render(FlushFixture);
		navigate('/employer/jobs');
		expect(undo.flushPendingUndo).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-206 a navigation the unsaved guard holds commits nothing; leaving then does', async () => {
		await render(FlushFixture);
		await render(Fixture, { dirty: true });
		const { cancel } = navigate('/employer/jobs');
		expect(cancel).toHaveBeenCalled();
		await expect.element(dialog()).toBeVisible();
		expect(undo.flushPendingUndo).not.toHaveBeenCalled();
		await stay().click();
		expect(undo.flushPendingUndo).not.toHaveBeenCalled();

		navigate('/employer/jobs');
		await leave().click();
		await expect.poll(() => kit.goto.mock.calls.length).toBe(1);
		expect(undo.flushPendingUndo).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-206 a query or hash change on the same page commits nothing', async () => {
		await render(FlushFixture);
		navigate('/employer/jobs?page=2', { from: '/employer/jobs' });
		navigate('/employer/jobs#top', { from: '/employer/jobs' });
		expect(undo.flushPendingUndo).not.toHaveBeenCalled();
		navigate('/employer/applicants', { from: '/employer/jobs' });
		expect(undo.flushPendingUndo).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-206 leaves pending undo actions alone when the document unloads', async () => {
		await render(FlushFixture);
		navigate('https://example.com/', { routeId: null });
		navigate('/employer/jobs', { type: 'leave' });
		expect(undo.flushPendingUndo).not.toHaveBeenCalled();
		expect(typeof flushOnNavigate).toBe('function');
	});
});
