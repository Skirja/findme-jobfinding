import { tick } from 'svelte';
import { toast } from 'svelte-sonner';
import { errorMessage } from '#lib/components/state/error-message.js';
import { m } from '#lib/paraglide/messages.js';
import { focusAndReveal, type FocusTarget } from './focus';

/** How long the user can take an action back before it is committed. */
export const UNDO_DELAY_MS = 5000;

export interface UndoOptions {
	/** What just happened, for example "Lowongan disembunyikan". */
	message: string;
	/** The undo button text; "Urungkan" by default. */
	undoLabel?: string;
	/** The undo window in milliseconds. */
	delay?: number;
	/**
	 * Restores what the UI hid optimistically when the user takes the action back. It may return
	 * where focus goes once the item is back (usually the restored item's heading or control):
	 * the control that started the action was often removed with the item.
	 */
	onundo?: () => FocusTarget | void;
	/** Handles a failed commit; by default a humane error toast is shown. */
	onerror?: (err: unknown) => void;
}

export interface UndoHandle {
	/** Takes the action back: the commit never runs. */
	undo: () => void;
	/** Commits now instead of waiting for the window to end. */
	flush: () => Promise<void>;
}

interface Pending {
	commit: () => unknown;
	options: UndoOptions;
	/** What is left of the undo window; it only runs down while the toaster is left alone. */
	remaining: number;
	startedAt: number;
	timer?: ReturnType<typeof setTimeout>;
	toastId?: string | number;
}

const TOASTER = '[data-sonner-toaster]';
/** How often a held window checks again whether the user has left the toaster. */
const RECHECK_MS = 250;
const pending = new Set<Pending>();
let listening = false;
let pointerInside = false;
let recheck: ReturnType<typeof setTimeout> | undefined;
/** Where keyboard focus was before it entered the toaster, so it can go back there. */
let returnFocus: HTMLElement | null = null;

function insideToaster(target: EventTarget | null): boolean {
	return target instanceof Element && target.closest(TOASTER) !== null;
}

/**
 * True while the pointer is over the toaster or keyboard focus is inside it. Focus is read live:
 * a toast removed while focused moves focus to the body without a `focusout`.
 */
function interacting(): boolean {
	const pointer = pointerInside && document.querySelector(TOASTER) !== null;
	return pointer || insideToaster(document.activeElement);
}

/** Runs the rest of the window, and lets sonner's own timer run the same length. */
function run(entry: Pending) {
	clearTimeout(entry.timer);
	entry.startedAt = Date.now();
	entry.timer = setTimeout(() => void commit(entry), entry.remaining);
	if (entry.toastId !== undefined) {
		toast(entry.options.message, { id: entry.toastId, duration: entry.remaining });
	}
}

/** Holds the window and keeps the toast (and its undo button) on screen. */
function hold(entry: Pending) {
	if (entry.timer === undefined) return;
	clearTimeout(entry.timer);
	entry.timer = undefined;
	entry.remaining = Math.max(0, entry.remaining - (Date.now() - entry.startedAt));
	if (entry.toastId !== undefined) {
		toast(entry.options.message, { id: entry.toastId, duration: Number.POSITIVE_INFINITY });
	}
}

/** Pauses every window while the user is in the toaster (WCAG 2.2.1) and resumes after. */
function syncPause() {
	clearTimeout(recheck);
	recheck = undefined;
	if (pending.size === 0) return;
	const paused = interacting();
	for (const entry of pending) {
		if (paused) hold(entry);
		else if (entry.timer === undefined) run(entry);
	}
	if (paused) recheck = setTimeout(syncPause, RECHECK_MS);
}

/**
 * Closing or leaving the document drops what is still pending: an action the user could still
 * undo is never run on unload (the safe direction). In-app navigation commits first instead,
 * through `flushPendingUndo()`. Pointer and focus moves in and out of the toaster pause and
 * resume the undo windows.
 */
function listen() {
	if (listening || typeof window === 'undefined') return;
	listening = true;
	window.addEventListener('pagehide', discardPendingUndo);
	document.addEventListener('pointerover', (e) => {
		pointerInside = insideToaster(e.target);
		syncPause();
	});
	document.addEventListener('pointerout', (e) => {
		if (insideToaster(e.relatedTarget)) return;
		pointerInside = false;
		syncPause();
	});
	document.addEventListener('focusin', (e) => {
		if (insideToaster(e.target) && !insideToaster(e.relatedTarget)) {
			returnFocus = e.relatedTarget instanceof HTMLElement ? e.relatedTarget : null;
		}
		syncPause();
	});
	document.addEventListener('focusout', (e) => {
		if (!insideToaster(e.relatedTarget)) queueMicrotask(syncPause);
	});
}

/**
 * Sonner removes a toast while its button still has focus, which drops focus to `<body>`
 * (WCAG 2.4.3). When focus is in the toaster, it goes back to where the user came from first.
 */
function leaveToaster() {
	if (!insideToaster(document.activeElement)) return;
	const back = returnFocus;
	returnFocus = null;
	if (back?.isConnected) back.focus({ preventScroll: true });
}

function settle(entry: Pending): boolean {
	if (!pending.has(entry)) return false;
	pending.delete(entry);
	clearTimeout(entry.timer);
	leaveToaster();
	if (entry.toastId !== undefined) toast.dismiss(entry.toastId);
	return true;
}

async function commit(entry: Pending): Promise<void> {
	if (!settle(entry)) return;
	try {
		await entry.commit();
	} catch (err) {
		if (entry.options.onerror) entry.options.onerror(err);
		else toast.error(errorMessage(err, { fallback: m.state_error_action() }));
	}
}

function undo(entry: Pending) {
	const fromToaster = insideToaster(document.activeElement);
	if (!settle(entry)) return;
	const target = entry.options.onundo?.();
	// The restored item renders on the next update; focus it then, when focus was in the toaster.
	if (target && fromToaster) void tick().then(() => focusAndReveal(target));
}

/**
 * Shows an undo toast and commits `commitFn` only after the undo window (5 s by default). The
 * window pauses while the pointer or keyboard focus is in the toaster, so the undo button never
 * disappears under the user. The caller hides the item optimistically and restores it in
 * `onundo`. Dismissing the toast accepts the action and commits it at once. Nothing reaches the
 * server until the commit, so there is no backend undo.
 */
export function undoToast(commitFn: () => unknown, options: UndoOptions): UndoHandle {
	listen();
	const delay = options.delay ?? UNDO_DELAY_MS;
	const entry: Pending = { commit: commitFn, options, remaining: delay, startedAt: Date.now() };
	pending.add(entry);
	entry.toastId = toast(options.message, {
		duration: interacting() ? Number.POSITIVE_INFINITY : delay,
		action: { label: options.undoLabel ?? m.common_undo(), onClick: () => undo(entry) },
		onAutoClose: () => void commit(entry),
		onDismiss: () => void commit(entry)
	});
	if (interacting()) syncPause();
	else entry.timer = setTimeout(() => void commit(entry), delay);
	return { undo: () => undo(entry), flush: () => commit(entry) };
}

/** Commits every pending action now; call it before in-app navigation (`beforeNavigate`). */
export async function flushPendingUndo(): Promise<void> {
	await Promise.all([...pending].map((entry) => commit(entry)));
}

/** Drops every pending action without running it (the document is being unloaded). */
export function discardPendingUndo(): void {
	for (const entry of [...pending]) settle(entry);
}

/** The number of actions still inside their undo window. */
export function pendingUndoCount(): number {
	return pending.size;
}
