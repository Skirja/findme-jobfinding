import { describe, expect, it } from 'vitest';
import { announcedPercent, recordingNotice } from './announce';

// TC-USER-211 (U4, seeker-19): progress is read out in steps, not on every tick. An upload is
// announced at each quarter and the recording timer only near its end, so a screen reader is
// not interrupted every second.

describe('TC-USER-211 announcedPercent', () => {
	it('TC-USER-211 rounds down to the last quarter reached', () => {
		expect(announcedPercent(0)).toBe(0);
		expect(announcedPercent(24)).toBe(0);
		expect(announcedPercent(25)).toBe(25);
		expect(announcedPercent(74.9)).toBe(50);
		expect(announcedPercent(99)).toBe(75);
		expect(announcedPercent(100)).toBe(100);
	});

	it('TC-USER-211 clamps values outside 0–100', () => {
		expect(announcedPercent(-5)).toBe(0);
		expect(announcedPercent(140)).toBe(100);
		expect(announcedPercent(Number.NaN)).toBe(0);
	});

	it('TC-USER-211 changes at most five times over a whole upload', () => {
		const seen = new Set<number>();
		for (let p = 0; p <= 100; p++) seen.add(announcedPercent(p));
		expect([...seen]).toEqual([0, 25, 50, 75, 100]);
	});
});

describe('TC-USER-211 recordingNotice', () => {
	it('TC-USER-211 speaks only at 30, 15, 10 and 5 seconds left', () => {
		const spoken: number[] = [];
		for (let s = 0; s <= 60; s++) {
			const notice = recordingNotice(s, 60);
			if (notice !== null) spoken.push(notice);
		}
		expect(spoken).toEqual([30, 15, 10, 5]);
	});

	it('TC-USER-211 a short limit skips the notices it never reaches', () => {
		expect(recordingNotice(0, 12)).toBeNull();
		expect(recordingNotice(2, 12)).toBe(10);
	});
});
