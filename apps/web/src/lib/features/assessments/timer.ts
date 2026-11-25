import { m } from '#lib/paraglide/messages.js';

/**
 * The local deadline of a session (FR-632): the moment, on this device's clock, when its time
 * runs out. It is the time the response arrived plus the server's `remaining_seconds`, so the
 * device clock's offset from the server cancels out and only elapsed time counts. The time
 * left is capped at the time limit, and a value that is not a number counts as no time left;
 * the server enforces the limit anyway (ADR-0026 §3).
 */
export function localDeadline(
	remainingSeconds: number,
	limitMinutes: number,
	receivedAt: number
): number {
	const left = Number.isFinite(remainingSeconds) ? Math.max(remainingSeconds, 0) : 0;
	return receivedAt + Math.min(left, Math.max(limitMinutes, 0) * 60) * 1000;
}

/** Whole seconds left until a local deadline, rounded up and never below 0. */
export function secondsLeft(deadline: number, now: number): number {
	return Math.max(Math.ceil((deadline - now) / 1000), 0);
}

/** `mm:ss` of a number of seconds. */
export function formatCountdown(seconds: number): string {
	const s = Math.max(0, Math.floor(seconds));
	const mm = String(Math.floor(s / 60)).padStart(2, '0');
	const ss = String(s % 60).padStart(2, '0');
	return `${mm}:${ss}`;
}

/** Seconds left when the run warns that five minutes remain (seeker-20). */
export const FIVE_MINUTES_SECONDS = 5 * 60;
/** Seconds left when the run warns that the last minute started (seeker-20). */
export const LAST_MINUTE_SECONDS = 60;

/** A warning about the time left; colour is never its only signal. */
export type TimeWarning = 'five_minutes' | 'last_minute';

/**
 * The warning for the time left in a session of `limitSeconds`: the last minute, else the last
 * five minutes, else none. A threshold the whole test is not longer than is skipped (a
 * five-minute test does not warn from its first second), and once the time is up the time-up
 * message takes over.
 */
export function timeWarning(remaining: number, limitSeconds: number): TimeWarning | null {
	if (remaining <= 0) return null;
	if (remaining <= LAST_MINUTE_SECONDS && limitSeconds > LAST_MINUTE_SECONDS) return 'last_minute';
	if (remaining <= FIVE_MINUTES_SECONDS && limitSeconds > FIVE_MINUTES_SECONDS) {
		return 'five_minutes';
	}
	return null;
}

/** The visible text of a warning. */
export function timeWarningText(warning: TimeWarning): string {
	return warning === 'last_minute' ? m.assess_warn_last() : m.assess_warn_five();
}

/**
 * What the live region says for a warning: the warning itself and, in the last minute, that
 * the answers go out automatically. Empty without a warning.
 */
export function timeAnnouncement(warning: TimeWarning | null): string {
	if (warning === null) return '';
	if (warning === 'last_minute') return `${m.assess_warn_last()}. ${m.assess_warn_auto()}`;
	return `${m.assess_warn_five()}.`;
}

/** A duration in whole minutes for the intro, never 0 (seeker-12). */
export function durationMinutes(seconds: number): number {
	return Math.max(1, Math.round(seconds / 60));
}
