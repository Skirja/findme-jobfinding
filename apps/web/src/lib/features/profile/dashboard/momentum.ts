/** Length of the momentum window in days (UI-27, ADR-0038): a rolling count, never a streak. */
export const MOMENTUM_DAYS = 7;

const DAY_MS = 86_400_000;

/**
 * How many of the given timestamps fall inside the last {@link MOMENTUM_DAYS} days. The rows
 * come from one page of a list sorted newest first; when that page is full and every row on it
 * is recent, more may exist beyond it, so `atLeast` marks the count as a lower bound.
 */
export function countRecent(
	timestamps: readonly string[],
	opts: { now: Date; pageSize: number }
): { count: number; atLeast: boolean } {
	const since = opts.now.getTime() - MOMENTUM_DAYS * DAY_MS;
	const recent = timestamps.filter((t) => {
		const at = Date.parse(t);
		return Number.isFinite(at) && at >= since;
	}).length;
	return {
		count: recent,
		atLeast: recent > 0 && recent === timestamps.length && timestamps.length >= opts.pageSize
	};
}
