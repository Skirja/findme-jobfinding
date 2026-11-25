/**
 * Profile tiers of the seeker dashboard (UI-27, ADR-0038, design doc §B.6), derived on the client
 * from `profile_completeness` alone. The thresholds live only here.
 *
 * - Mulai: below 30 %
 * - Berkembang: 30–60 %
 * - Siap Melamar: above 60 %. Advice only: UC-04 (revised in U4) never blocks applying.
 * - Bintang: 100 %
 */
export type TierId = 'mulai' | 'berkembang' | 'siap_melamar' | 'bintang';

/** The tiers in rising order, each with the lowest whole percentage that reaches it. */
export const TIERS: readonly { readonly id: TierId; readonly min: number }[] = [
	{ id: 'mulai', min: 0 },
	{ id: 'berkembang', min: 30 },
	{ id: 'siap_melamar', min: 61 },
	{ id: 'bintang', min: 100 }
];

/** A percentage clamped to 0..100 and rounded; a missing or non-finite value counts as 0. */
export function clampPercent(value: number): number {
	return Math.round(Math.min(100, Math.max(0, Number.isFinite(value) ? value : 0)));
}

/** The tier of a completeness percentage. */
export function tierOf(completeness: number): TierId {
	const pct = clampPercent(completeness);
	let tier: TierId = 'mulai';
	for (const t of TIERS) if (pct >= t.min) tier = t.id;
	return tier;
}

/** The position of a tier, 0 for Mulai; a higher rank is a higher tier. */
export function tierRank(id: TierId): number {
	return TIERS.findIndex((t) => t.id === id);
}

/** The next tier and the percentage points still missing to reach it; null at Bintang. */
export function nextTier(completeness: number): { id: TierId; remaining: number } | null {
	const pct = clampPercent(completeness);
	const next = TIERS.find((t) => t.min > pct);
	return next ? { id: next.id, remaining: next.min - pct } : null;
}
