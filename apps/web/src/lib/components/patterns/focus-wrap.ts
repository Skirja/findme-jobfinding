/** Elements that take part in sequential focus navigation. */
const TABBABLE = [
	'a[href]',
	'button:not(:disabled)',
	'input:not(:disabled):not([type="hidden"])',
	'select:not(:disabled)',
	'textarea:not(:disabled)',
	'[tabindex]',
	'[contenteditable="true"]'
].join(',');

/**
 * Keeps Tab and Shift+Tab inside modal content (dialog, sheet). An icon button's tooltip, once
 * open, registers its own non-trapping bits-ui focus scope, which pauses the modal's trap: Tab
 * from the last stop (or Shift+Tab from the first) would then leave the modal. The modal's own
 * trap runs first and marks the event handled whenever it is active, so this wraps only while it
 * is paused (TC-UX-202).
 */
export function wrapTab(event: KeyboardEvent & { currentTarget: EventTarget & HTMLElement }): void {
	if (event.key !== 'Tab' || event.defaultPrevented) return;
	if (event.altKey || event.ctrlKey || event.metaKey) return;
	const stops = [...event.currentTarget.querySelectorAll<HTMLElement>(TABBABLE)].filter(
		(el) => el.tabIndex >= 0 && el.getClientRects().length > 0
	);
	const first = stops[0];
	const last = stops.at(-1);
	if (!first || !last) return;
	if (document.activeElement !== (event.shiftKey ? first : last)) return;
	event.preventDefault();
	(event.shiftKey ? last : first).focus();
}
