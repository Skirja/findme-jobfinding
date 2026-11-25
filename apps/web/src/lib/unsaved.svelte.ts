import { beforeNavigate, goto, onNavigate, type BeforeNavigate } from '$app/navigation';
import type { ResolvedPathname } from '$app/types';
import { onMount } from 'svelte';
import { on } from 'svelte/events';
import { flushPendingUndo } from '#lib/components/patterns/undo-toast.js';
import { m } from '#lib/paraglide/messages.js';

export interface UnsavedOptions {
	/** What is lost, for example "Draf lowongan belum disimpan."; a general sentence by default. */
	message?: string;
	/** Let navigations that only change the query or hash of this same page through. */
	sameRouteOk?: boolean;
}

interface Guard {
	isDirty: () => boolean;
	opts: UnsavedOptions;
}

/** The guards of the pages on screen, in mount order (plain data: no UI reads it). */
let guards: Guard[] = [];
/** After "Tinggalkan", the next navigation (or unload) passes once without asking again. */
let released = false;
/** The navigation that used the release; every guard lets that same navigation through. */
let passed: BeforeNavigate | null = null;
let stopUnload: (() => void) | null = null;

let prompt = $state<{ message: string } | null>(null);
let pending: Promise<boolean> | null = null;
let answer: ((leave: boolean) => void) | null = null;

function messageOf(guard: Guard): string {
	return guard.opts.message ?? m.shell_unsaved_body();
}

/** Opens the leave dialog; a question already open is answered for every caller at once. */
function ask(message: string): Promise<boolean> {
	if (pending) return pending;
	prompt = { message };
	pending = new Promise<boolean>((resolve) => (answer = resolve));
	return pending;
}

function respond(leave: boolean) {
	const resolve = answer;
	prompt = null;
	pending = null;
	answer = null;
	if (leave) released = true;
	resolve?.(leave);
}

/**
 * The open "Tinggalkan halaman ini?" question, rendered by `UnsavedDialog` (mounted once by the
 * app shell). `respond(true)` leaves, `respond(false)` stays.
 */
export const leavePrompt = {
	get open(): boolean {
		return prompt !== null;
	},
	get message(): string {
		return prompt?.message ?? '';
	},
	respond
};

function blocks(guard: Guard, nav: BeforeNavigate): boolean {
	if (!guard.isDirty()) return false;
	const samePage = nav.from?.url.pathname === nav.to?.url.pathname;
	return !(guard.opts.sameRouteOk && samePage);
}

function firstDirty(): Guard | undefined {
	return guards.find((g) => g.isDirty());
}

/** The browser's own prompt when a dirty page is closed or reloaded. */
function onUnload(event: BeforeUnloadEvent) {
	if (released) {
		released = false;
		return;
	}
	if (!firstDirty()) return;
	event.preventDefault();
	event.returnValue = '';
}

function register(guard: Guard) {
	guards = [...guards, guard];
	stopUnload ??= on(window, 'beforeunload', onUnload);
}

function unregister(guard: Guard) {
	guards = guards.filter((g) => g !== guard);
	if (guards.length > 0) return;
	stopUnload?.();
	stopUnload = null;
	released = false;
	passed = null;
	// Nothing is left to protect: a question still open is answered as staying.
	if (pending) respond(false);
}

/** Runs a navigation the guard held, once the user chose to leave. */
function resume(nav: BeforeNavigate) {
	const to = nav.to;
	if (!to) return;
	if (nav.type === 'popstate') {
		// SvelteKit already moved the history back when the navigation was cancelled.
		history.go(nav.delta);
	} else if (nav.willUnload || to.route.id === null) {
		location.href = to.url.href;
	} else {
		// A client-side navigation stays on this origin: its path, query and hash are in-app.
		const target = (to.url.pathname + to.url.search + to.url.hash) as ResolvedPathname;
		// The release is spent by this navigation; clear it even when the navigation fails.
		const spent = () => {
			released = false;
		};
		void goto(target).then(spent, spent);
	}
}

/**
 * Protects unsaved changes on the calling page (T3). While `isDirty()` is true, an in-app
 * navigation is held and the shared dialog asks "Tinggalkan halaman ini?": "Tinggalkan" resumes
 * it, "Batal" (or Escape) stays. Closing or reloading the tab gets the browser's own
 * prompt. Call it while the page component initializes; the guard ends with the component.
 */
export function unsavedGuard(isDirty: () => boolean, opts: UnsavedOptions = {}): void {
	const guard: Guard = { isDirty, opts };

	beforeNavigate((nav) => {
		// Leaving the document is the browser prompt's job (beforeunload).
		if (nav.type === 'leave' || !nav.to || nav === passed) return;
		const blocker = guards.find((g) => blocks(g, nav));
		if (!blocker) return;
		if (released) {
			released = false;
			passed = nav;
			return;
		}
		if (blocker !== guard) return;
		nav.cancel();
		void ask(messageOf(guard)).then((leave) => {
			if (leave) resume(nav);
		});
	});

	onMount(() => {
		register(guard);
		return () => unregister(guard);
	});
}

/**
 * Asks before a programmatic navigation that bypasses the router, such as the language switch
 * (which reloads the page). Resolves `true` at once when nothing is dirty; after "Tinggalkan"
 * the next navigation or reload passes without a second prompt.
 */
export function confirmLeave(): Promise<boolean> {
	const dirty = firstDirty();
	if (!dirty) return Promise.resolve(true);
	return ask(messageOf(dirty));
}

/**
 * Commits every action still inside its undo window before an in-app navigation to another
 * page, so leaving a page never loses it (TC-UX-110). It runs in `onNavigate`, which SvelteKit
 * calls only for navigations that go ahead: one the unsaved guard holds, or one the user then
 * cancels, commits nothing, and neither does a query or hash change on the same page (a
 * `urlState` write). Unloading the document drops pending actions instead (`pagehide` in
 * `undo-toast.ts`). Call it once, while the root layout initializes.
 */
export function flushOnNavigate(): void {
	onNavigate((nav) => {
		if (nav.willUnload || nav.from?.url.pathname === nav.to?.url.pathname) return;
		void flushPendingUndo();
	});
}
