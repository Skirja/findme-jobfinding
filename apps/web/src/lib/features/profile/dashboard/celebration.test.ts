import { describe, expect, it } from 'vitest';
import { createCompletenessTracker } from './celebration';

// TC-UX-402 (U4, UI-27, ADR-0038): the celebration belongs to a tier threshold the seeker crosses
// during this session. The first value seen is the baseline and never celebrates (no celebration
// on load); a higher tier celebrates once; growth inside a tier, a drop, and climbing back to a
// tier already celebrated do not. Every account has its own baseline.

describe('TC-UX-402 completeness tracker', () => {
	it('TC-UX-402 the first value is the baseline, even far into a tier', () => {
		const tracker = createCompletenessTracker();
		expect(tracker.observe('u1', 100)).toBeNull();
		expect(createCompletenessTracker().observe('u1', 45)).toBeNull();
	});

	it('TC-UX-402 crossing a threshold celebrates the new tier once', () => {
		const tracker = createCompletenessTracker();
		expect(tracker.observe('u1', 25)).toBeNull();
		expect(tracker.observe('u1', 29)).toBeNull();
		expect(tracker.observe('u1', 30)).toEqual({ from: 'mulai', to: 'berkembang', value: 30 });
		expect(tracker.observe('u1', 30)).toBeNull();
		expect(tracker.observe('u1', 45)).toBeNull();
	});

	it('TC-UX-402 a jump over several thresholds celebrates the highest tier reached', () => {
		const tracker = createCompletenessTracker();
		tracker.observe('u1', 20);
		expect(tracker.observe('u1', 70)).toEqual({ from: 'mulai', to: 'siap_melamar', value: 70 });
		expect(tracker.observe('u1', 100)).toEqual({
			from: 'siap_melamar',
			to: 'bintang',
			value: 100
		});
	});

	it('TC-UX-402 a drop never celebrates, and climbing back to a celebrated tier does not repeat it', () => {
		const tracker = createCompletenessTracker();
		tracker.observe('u1', 55);
		expect(tracker.observe('u1', 65)).not.toBeNull();
		expect(tracker.observe('u1', 50)).toBeNull();
		expect(tracker.observe('u1', 65)).toBeNull();
	});

	it('TC-UX-402 a tier above the baseline that was dropped below still celebrates when first reached', () => {
		const tracker = createCompletenessTracker();
		tracker.observe('u1', 65);
		expect(tracker.observe('u1', 25)).toBeNull();
		expect(tracker.observe('u1', 35)).toBeNull();
		expect(tracker.observe('u1', 100)).toEqual({ from: 'berkembang', to: 'bintang', value: 100 });
	});

	it('TC-UX-402 each account keeps its own baseline', () => {
		const tracker = createCompletenessTracker();
		tracker.observe('u1', 25);
		expect(tracker.observe('u2', 70)).toBeNull();
		expect(tracker.observe('u1', 35)).toEqual({ from: 'mulai', to: 'berkembang', value: 35 });
	});
});
