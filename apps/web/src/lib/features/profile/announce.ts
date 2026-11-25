/**
 * What the live regions of the profile uploads say (seeker-19): progress in steps rather than on
 * every tick, so a screen reader is not interrupted all the time.
 */

const QUARTER = 25;
const NOTICES = new Set([30, 15, 10, 5]);

/** The upload percentage to announce: the last quarter reached (0, 25, 50, 75 or 100). */
export function announcedPercent(percent: number): number {
	const value = Number.isFinite(percent) ? Math.min(100, Math.max(0, percent)) : 0;
	return Math.floor(value / QUARTER) * QUARTER;
}

/** The seconds left to announce while recording (at 30, 15, 10 and 5 left), else null. */
export function recordingNotice(elapsed: number, max: number): number | null {
	const left = max - elapsed;
	return NOTICES.has(left) ? left : null;
}
