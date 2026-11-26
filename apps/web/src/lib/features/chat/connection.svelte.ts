/** How long the live connection may be down before the views say so (auth-comms-06). */
export const DEGRADED_AFTER_MS = 2_000;

/**
 * Whether the live connection has been down for a while. A socket that is still connecting, or
 * reconnecting after a short drop, never flashes the "Mode cadangan" banner; the views keep
 * working over REST meanwhile (FR-405). Call it while a component initializes.
 */
export function degraded(
	live: () => boolean,
	delay = DEGRADED_AFTER_MS
): { readonly current: boolean } {
	let down = $state(false);
	// Only a change of the boolean restarts the delay: a socket that keeps retrying flips its
	// state between connecting and closed, and that must not hold the banner back forever.
	const up = $derived(live());
	$effect(() => {
		if (up) {
			down = false;
			return;
		}
		const timer = setTimeout(() => (down = true), delay);
		return () => clearTimeout(timer);
	});
	return {
		get current() {
			return down;
		}
	};
}
