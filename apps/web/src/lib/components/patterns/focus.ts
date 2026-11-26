/** Where focus goes after an in-page change: a selector, an element, or a getter for one. */
export type FocusTarget = string | HTMLElement | null | undefined | (() => HTMLElement | null);

/** The element a focus target names now, or null when it is not on the page. */
export function resolveTarget(target: FocusTarget): HTMLElement | null {
	if (!target) return null;
	if (typeof target === 'string') return document.querySelector<HTMLElement>(target);
	if (typeof target === 'function') return target();
	return target;
}

function reducedMotion(): boolean {
	return globalThis.matchMedia?.('(prefers-reduced-motion: reduce)').matches ?? false;
}

/**
 * Moves focus to `target` and scrolls it into view. A heading or other non-focusable element is
 * made programmatically focusable (`tabindex="-1"`) so it does not join the tab order. Scrolling
 * is instant when the user prefers reduced motion.
 */
export function focusAndReveal(target: FocusTarget): boolean {
	const el = resolveTarget(target);
	if (!el) return false;
	if (el.tabIndex < 0 && !el.hasAttribute('tabindex')) el.setAttribute('tabindex', '-1');
	el.focus({ preventScroll: true });
	el.scrollIntoView({ behavior: reducedMotion() ? 'auto' : 'smooth', block: 'start' });
	return true;
}
