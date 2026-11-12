/**
 * Whole seconds left until the server's `expires_at` (FR-632), rounded up and never below 0.
 * The value is capped at the time limit, so a client clock behind the server's cannot show
 * more time than the session has; the server enforces the limit anyway (ADR-0026 §3).
 */
export function remainingSeconds(expiresAt: string, now: number, limitMinutes: number): number {
	const end = Date.parse(expiresAt);
	if (Number.isNaN(end)) return 0;
	const left = Math.ceil((end - now) / 1000);
	return Math.min(Math.max(left, 0), Math.max(limitMinutes, 0) * 60);
}

/** `mm:ss` of a number of seconds. */
export function formatCountdown(seconds: number): string {
	const s = Math.max(0, Math.floor(seconds));
	const mm = String(Math.floor(s / 60)).padStart(2, '0');
	const ss = String(s % 60).padStart(2, '0');
	return `${mm}:${ss}`;
}
