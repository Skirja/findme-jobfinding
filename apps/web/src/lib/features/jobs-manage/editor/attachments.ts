import type { Attachment } from 'svelte/attachments';
import { on } from 'svelte/events';

/**
 * Keeps Enter inside a picker (employer-06): Enter in one of its text fields never submits the
 * surrounding job form (the browser's implicit submission). Its buttons keep Enter.
 */
export const keepEnter: Attachment<HTMLElement> = (node) =>
	on(node, 'keydown', (event) => {
		if (event.key === 'Enter' && event.target instanceof HTMLInputElement) event.preventDefault();
	});

/**
 * Lets the keyboard focus a region that scrolls on its own and has nothing focusable inside (the
 * inert live preview), so it can be scrolled without a pointer (WCAG 2.1.1, axe
 * scrollable-region-focusable). Svelte's static a11y_no_noninteractive_tabindex check rejects a
 * tabindex on a non-interactive element, so it is set at runtime (ADR-0035 §9).
 */
export const scrollFocusable: Attachment<HTMLElement> = (node) => {
	node.tabIndex = 0;
};

/**
 * Reserves the height of a bar stuck to the bottom of the viewport in the document's scroll
 * padding, next to the bottom navigation and the FAB (layout.css), so a field focused under it
 * scrolls into view instead (WCAG 2.4.11).
 */
export const clearStickyBar: Attachment<HTMLElement> = (node) => {
	const root = document.documentElement;
	const apply = () => {
		const height = Math.ceil(node.getBoundingClientRect().height);
		root.style.scrollPaddingBottom = `calc(var(--bottom-bar-h) + var(--fab-clearance, 16px) + ${height}px)`;
	};
	apply();
	const observer = new ResizeObserver(apply);
	observer.observe(node);
	return () => {
		observer.disconnect();
		root.style.removeProperty('scroll-padding-bottom');
	};
};

/**
 * The toaster sits at the bottom right, where a save bar is stuck: while the bar is shown it
 * gets the bar's height and the FAB clearance under it as `--cta-bar-h`, so the toast of a save
 * never covers the save buttons (the job editor, the CMS editor and a job's sticky CTA bar).
 */
export const liftToasts: Attachment<HTMLElement> = (bar) => {
	const root = document.documentElement;
	const write = () => {
		const height = Math.ceil(bar.getBoundingClientRect().height);
		root.style.setProperty('--cta-bar-h', `calc(var(--fab-clearance, 0px) + ${height}px)`);
	};
	write();
	const observer = new ResizeObserver(write);
	observer.observe(bar);
	return () => {
		observer.disconnect();
		root.style.removeProperty('--cta-bar-h');
	};
};
