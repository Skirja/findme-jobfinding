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
