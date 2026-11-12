import { createSubscriber } from 'svelte/reactivity';

/**
 * The current time as a reactive value: reading `now` in a template or `$derived` re-reads it
 * every `intervalMs` while something is listening, and the interval stops when nothing is.
 */
export function createClock(intervalMs = 1000) {
	const subscribe = createSubscriber((update) => {
		const t = setInterval(update, intervalMs);
		return () => clearInterval(t);
	});
	return {
		get now(): number {
			subscribe();
			return Date.now();
		}
	};
}
