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
