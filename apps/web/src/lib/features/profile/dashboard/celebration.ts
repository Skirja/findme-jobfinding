import { tierOf, tierRank, type TierId } from '../tiers';

/** A tier threshold crossed while the app was open. */
export interface Crossing {
	from: TierId;
	to: TierId;
	value: number;
}

export interface CompletenessTracker {
	/**
	 * Records the latest completeness of an account and returns the crossing to celebrate, if
	 * any (TC-UX-402, ADR-0038 rule 4). The first value seen for an account is its baseline and
	 * never celebrates, so loading the dashboard is not a moment. A tier celebrates once per
	 * session: only when it is higher than every tier seen so far, so growing inside a tier, a
	 * drop, and climbing back after a drop stay quiet.
	 */
	observe(owner: string, completeness: number): Crossing | null;
}

export function createCompletenessTracker(): CompletenessTracker {
	const seen = new Map<string, { last: TierId; highest: number }>();
	return {
		observe(owner, completeness) {
			const tier = tierOf(completeness);
			const rank = tierRank(tier);
			const prev = seen.get(owner);
			if (!prev) {
				seen.set(owner, { last: tier, highest: rank });
				return null;
			}
			const crossed = rank > prev.highest;
			seen.set(owner, { last: tier, highest: Math.max(prev.highest, rank) });
			return crossed ? { from: prev.last, to: tier, value: completeness } : null;
		}
	};
}

/**
 * The tracker of this browser tab: kept in memory only, so a reload starts a new session with a
 * new baseline, and nothing about it reaches storage or the server.
 */
export const sessionTracker = createCompletenessTracker();
