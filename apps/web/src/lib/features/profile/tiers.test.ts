import { describe, expect, it } from 'vitest';
import { TIERS, nextTier, tierOf, tierRank } from './tiers';

// TC-UX-401 (U4, UI-27, ADR-0038): the profile tier is derived on the client from
// `profile_completeness` alone. Mulai below 30, Berkembang from 30 to 60, Siap Melamar above 60
// (advice only, UC-04 revised: it never blocks applying), Bintang at 100.

describe('TC-UX-401 profile tiers', () => {
	it('TC-UX-401 maps the boundaries 0/29/30/60/61/99/100 to their tier', () => {
		expect(tierOf(0)).toBe('mulai');
		expect(tierOf(29)).toBe('mulai');
		expect(tierOf(30)).toBe('berkembang');
		expect(tierOf(60)).toBe('berkembang');
		expect(tierOf(61)).toBe('siap_melamar');
		expect(tierOf(99)).toBe('siap_melamar');
		expect(tierOf(100)).toBe('bintang');
	});

	it('TC-UX-401 clamps values outside 0..100 and treats a missing value as 0', () => {
		expect(tierOf(-5)).toBe('mulai');
		expect(tierOf(Number.NaN)).toBe('mulai');
		expect(tierOf(140)).toBe('bintang');
	});

	it('TC-UX-401 orders the tiers from Mulai to Bintang with one threshold each', () => {
		expect(TIERS.map((t) => t.id)).toEqual(['mulai', 'berkembang', 'siap_melamar', 'bintang']);
		expect(TIERS.map((t) => t.min)).toEqual([0, 30, 61, 100]);
		expect(tierRank('mulai')).toBeLessThan(tierRank('berkembang'));
		expect(tierRank('berkembang')).toBeLessThan(tierRank('siap_melamar'));
		expect(tierRank('siap_melamar')).toBeLessThan(tierRank('bintang'));
	});

	it('TC-UX-401 names the next tier and the points still missing, none at 100', () => {
		expect(nextTier(0)).toEqual({ id: 'berkembang', remaining: 30 });
		expect(nextTier(29)).toEqual({ id: 'berkembang', remaining: 1 });
		expect(nextTier(30)).toEqual({ id: 'siap_melamar', remaining: 31 });
		expect(nextTier(60)).toEqual({ id: 'siap_melamar', remaining: 1 });
		expect(nextTier(61)).toEqual({ id: 'bintang', remaining: 39 });
		expect(nextTier(100)).toBeNull();
	});
});
