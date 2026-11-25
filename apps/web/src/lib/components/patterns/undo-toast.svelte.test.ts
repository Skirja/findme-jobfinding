import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

// TC-UX-110 (U1, T4, ADR-pattern undoToast): a reversible destructive action is committed only
// after the undo window (5 s). "Urungkan" cancels it, flushPendingUndo() (called on in-app
// navigation) commits it at once, and closing the tab before the window ends never runs it.

type ToastOptions = {
	id?: string | number;
	duration?: number;
	action?: { label: string; onClick: (e: MouseEvent) => void };
	onDismiss?: () => void;
	onAutoClose?: () => void;
};

const sonner = vi.hoisted(() => {
	let next = 0;
	const calls: { message: string; options: ToastOptions }[] = [];
	const toast = Object.assign(
		vi.fn((message: string, options: ToastOptions = {}) => {
			const id = options.id ?? ++next;
			calls.push({ message, options });
			return id;
		}),
		{ dismiss: vi.fn(), error: vi.fn() }
	);
	return { toast, calls };
});

vi.mock('svelte-sonner', () => ({ toast: sonner.toast }));

const { undoToast, flushPendingUndo, discardPendingUndo, pendingUndoCount, UNDO_DELAY_MS } =
	await import('./undo-toast');
const { m } = await import('#lib/paraglide/messages.js');

function lastToastWithAction() {
	const call = sonner.calls.findLast((c) => c.options.action);
	if (!call) throw new Error('no undo toast shown');
	return call;
}

function lastToast() {
	const call = sonner.calls.at(-1);
	if (!call) throw new Error('no toast shown');
	return call;
}

/** A stand-in for sonner's toaster list with one focusable action inside. */
function mountToaster() {
	const section = document.createElement('section');
	const list = document.createElement('ol');
	list.setAttribute('data-sonner-toaster', '');
	const button = document.createElement('button');
	button.textContent = m.common_undo();
	list.appendChild(button);
	section.appendChild(list);
	document.body.appendChild(section);
	return { button, remove: () => section.remove() };
}

/**
 * Moves keyboard focus as a focused browser window does. Other test files running at the same
 * time can hold the browser's focus; element.focus() then moves activeElement but fires no
 * focusout or focusin, which are what the undo window listens to. Those events are sent here
 * exactly as the browser would send them.
 */
function moveFocus(to: HTMLElement) {
	const from = document.activeElement instanceof HTMLElement ? document.activeElement : null;
	to.focus();
	if (document.hasFocus()) return;
	const before = from && from !== document.body ? from : null;
	before?.dispatchEvent(new FocusEvent('focusout', { bubbles: true, relatedTarget: to }));
	to.dispatchEvent(new FocusEvent('focusin', { bubbles: true, relatedTarget: before }));
}

/**
 * The real mouse of the shared test browser is not this file's user: other files running at the
 * same time, and layout changes under a resting cursor, send trusted pointerover/pointerout
 * events that would pause or resume the window at random. Only the pointer events the tests
 * dispatch themselves count.
 */
function stopRealPointer(e: Event) {
	if (e.isTrusted) e.stopImmediatePropagation();
}

beforeEach(() => {
	window.addEventListener('pointerover', stopRealPointer, true);
	window.addEventListener('pointerout', stopRealPointer, true);
	vi.useFakeTimers();
	sonner.calls.length = 0;
	sonner.toast.mockClear();
	sonner.toast.dismiss.mockClear();
	sonner.toast.error.mockClear();
});

afterEach(() => {
	// A failed test must not leave focus or a toaster behind for the next one.
	if (document.activeElement instanceof HTMLElement) document.activeElement.blur();
	for (const toaster of document.querySelectorAll('[data-sonner-toaster]'))
		toaster.parentElement?.remove();
	discardPendingUndo();
	vi.useRealTimers();
	window.removeEventListener('pointerover', stopRealPointer, true);
	window.removeEventListener('pointerout', stopRealPointer, true);
});

describe('TC-UX-110 undoToast', () => {
	it('TC-UX-110 waits 5 seconds before committing', async () => {
		expect(UNDO_DELAY_MS).toBe(5000);
		const commit = vi.fn();
		undoToast(commit, { message: 'Lowongan disembunyikan' });

		expect(lastToast().message).toBe('Lowongan disembunyikan');
		expect(lastToast().options.duration).toBe(5000);
		expect(lastToast().options.action?.label).toBe(m.common_undo());
		expect(pendingUndoCount()).toBe(1);

		await vi.advanceTimersByTimeAsync(4999);
		expect(commit).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(commit).toHaveBeenCalledTimes(1);
		expect(pendingUndoCount()).toBe(0);
		expect(sonner.toast.dismiss).toHaveBeenCalled();
	});

	it('TC-UX-110 "Urungkan" cancels the commit and runs onundo', async () => {
		const commit = vi.fn();
		const onundo = vi.fn();
		undoToast(commit, { message: 'Dihapus', onundo });

		lastToast().options.action?.onClick(new MouseEvent('click'));
		expect(onundo).toHaveBeenCalledTimes(1);
		expect(pendingUndoCount()).toBe(0);

		await vi.advanceTimersByTimeAsync(10_000);
		expect(commit).not.toHaveBeenCalled();
	});

	it('TC-UX-110 the handle can undo or flush a single action', async () => {
		const a = vi.fn();
		const b = vi.fn();
		const first = undoToast(a, { message: 'A' });
		const second = undoToast(b, { message: 'B' });

		first.undo();
		await second.flush();
		expect(a).not.toHaveBeenCalled();
		expect(b).toHaveBeenCalledTimes(1);

		await vi.advanceTimersByTimeAsync(10_000);
		expect(b).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-110 flushPendingUndo commits every pending action at once, exactly once', async () => {
		const a = vi.fn();
		const b = vi.fn(async () => {});
		undoToast(a, { message: 'A' });
		undoToast(b, { message: 'B' });

		await flushPendingUndo();
		expect(a).toHaveBeenCalledTimes(1);
		expect(b).toHaveBeenCalledTimes(1);
		expect(pendingUndoCount()).toBe(0);

		await vi.advanceTimersByTimeAsync(10_000);
		await flushPendingUndo();
		expect(a).toHaveBeenCalledTimes(1);
		expect(b).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-110 dismissing the toast accepts the action and commits it now', async () => {
		const commit = vi.fn();
		undoToast(commit, { message: 'A' });
		lastToast().options.onDismiss?.();
		await vi.advanceTimersByTimeAsync(0);
		expect(commit).toHaveBeenCalledTimes(1);
		await vi.advanceTimersByTimeAsync(10_000);
		expect(commit).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-110 closing the tab before the window ends never runs the action', async () => {
		const commit = vi.fn();
		undoToast(commit, { message: 'A' });

		// The page is being unloaded: the pending action is dropped, not committed.
		window.dispatchEvent(new Event('pagehide'));
		expect(pendingUndoCount()).toBe(0);

		await vi.advanceTimersByTimeAsync(10_000);
		await flushPendingUndo();
		expect(commit).not.toHaveBeenCalled();
	});

	it('TC-UX-110 the window pauses while the pointer is over the toaster (WCAG 2.2.1)', async () => {
		const toaster = mountToaster();
		const commit = vi.fn();
		undoToast(commit, { message: 'A' });
		const id = sonner.calls[0].options.id ?? sonner.toast.mock.results[0].value;

		await vi.advanceTimersByTimeAsync(3000);
		toaster.button.dispatchEvent(new PointerEvent('pointerover', { bubbles: true }));
		// Sonner's own timer is held too, so the toast and its undo button stay on screen.
		expect(lastToast().options).toMatchObject({ id, duration: Number.POSITIVE_INFINITY });

		await vi.advanceTimersByTimeAsync(20_000);
		expect(commit).not.toHaveBeenCalled();
		expect(sonner.toast.dismiss).not.toHaveBeenCalled();

		toaster.button.dispatchEvent(
			new PointerEvent('pointerout', { bubbles: true, relatedTarget: document.body })
		);
		expect(lastToast().options).toMatchObject({ id, duration: 2000 });
		await vi.advanceTimersByTimeAsync(1999);
		expect(commit).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(commit).toHaveBeenCalledTimes(1);
		toaster.remove();
	});

	it('TC-UX-110 the window pauses while keyboard focus is inside the toaster', async () => {
		const toaster = mountToaster();
		const outside = document.createElement('button');
		document.body.appendChild(outside);
		const commit = vi.fn();
		const onundo = vi.fn();
		const { undo } = undoToast(commit, { message: 'A', onundo });

		await vi.advanceTimersByTimeAsync(4000);
		moveFocus(toaster.button);
		await vi.advanceTimersByTimeAsync(20_000);
		expect(commit).not.toHaveBeenCalled();

		moveFocus(outside);
		await vi.advanceTimersByTimeAsync(999);
		expect(commit).not.toHaveBeenCalled();
		await vi.advanceTimersByTimeAsync(1);
		expect(commit).toHaveBeenCalledTimes(1);

		// A second action taken back while focused never commits.
		const later = vi.fn();
		undoToast(later, { message: 'B', onundo });
		moveFocus(toaster.button);
		await vi.advanceTimersByTimeAsync(20_000);
		const shown = sonner.calls.find((c) => c.message === 'B' && c.options.action);
		shown?.options.action?.onClick(new MouseEvent('click'));
		expect(later).not.toHaveBeenCalled();
		expect(onundo).toHaveBeenCalledTimes(1);
		undo();
		outside.remove();
		toaster.remove();
	});

	it('TC-UX-110 sonner closing the toast on its own timer commits once', async () => {
		const commit = vi.fn();
		undoToast(commit, { message: 'A' });
		lastToast().options.onAutoClose?.();
		lastToast().options.onDismiss?.();
		await vi.advanceTimersByTimeAsync(10_000);
		expect(commit).toHaveBeenCalledTimes(1);
	});

	it('TC-UX-110 a failed commit is reported in humane words, not thrown', async () => {
		const onerror = vi.fn();
		const err = new Error('pq: deadlock detected');
		undoToast(() => Promise.reject(err), { message: 'A', onerror });
		await vi.advanceTimersByTimeAsync(5000);
		expect(onerror).toHaveBeenCalledWith(err);

		// An action failed, not a page load: the fallback says so (glossary-id.md §4).
		undoToast(() => Promise.reject(err), { message: 'B' });
		await vi.advanceTimersByTimeAsync(5000);
		expect(sonner.toast.error).toHaveBeenCalledWith(m.state_error_action());
	});

	it('TC-UX-110 taking an action back from inside the toaster returns focus to where the user was', async () => {
		const toaster = mountToaster();
		const origin = document.createElement('button');
		origin.textContent = 'Hapus';
		document.body.appendChild(origin);
		moveFocus(origin);

		undoToast(vi.fn(), { message: 'A' });
		moveFocus(toaster.button);
		lastToastWithAction().options.action?.onClick(new MouseEvent('click'));

		// Sonner removes the focused toast; focus must not fall to <body>.
		expect(document.activeElement).toBe(origin);
		origin.remove();
		toaster.remove();
	});

	it('TC-UX-110 onundo can name where focus goes once the item is back', async () => {
		const toaster = mountToaster();
		const origin = document.createElement('button');
		document.body.appendChild(origin);
		moveFocus(origin);
		const restored = document.createElement('h3');
		restored.textContent = 'Frontend Intern';

		undoToast(vi.fn(), {
			message: 'A',
			onundo: () => {
				// The optimistically hidden item comes back; its old controls are gone.
				origin.remove();
				document.body.appendChild(restored);
				return restored;
			}
		});
		moveFocus(toaster.button);
		lastToastWithAction().options.action?.onClick(new MouseEvent('click'));

		await vi.waitFor(() => expect(document.activeElement).toBe(restored));
		restored.remove();
		toaster.remove();
	});
});
