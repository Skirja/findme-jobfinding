import { describe, expect, it } from 'vitest';
import { MOMENTUM_DAYS, countRecent } from './momentum';

// UI-27 (ADR-0038 rule 3): the momentum card counts real activity of the last 7 days from the
// existing application list only. It is a rolling count, never a streak: no "days in a row",
// nothing lost by a quiet week. A full page whose last row is still recent is reported as "at
// least", so the card never understates nor invents a number.

const now = new Date('2026-11-26T12:00:00Z');
const daysAgo = (d: number) => new Date(now.getTime() - d * 86_400_000).toISOString();

describe('UI-27 momentum counts', () => {
	it('UI-27 counts the rows inside the 7-day window', () => {
		expect(MOMENTUM_DAYS).toBe(7);
		const rows = [daysAgo(0), daysAgo(3), daysAgo(6.9), daysAgo(7.1), daysAgo(30)];
		expect(countRecent(rows, { now, pageSize: 50 })).toEqual({ count: 3, atLeast: false });
	});

	it('UI-27 an empty list or a quiet week counts zero', () => {
		expect(countRecent([], { now, pageSize: 50 })).toEqual({ count: 0, atLeast: false });
		expect(countRecent([daysAgo(9)], { now, pageSize: 50 })).toEqual({
			count: 0,
			atLeast: false
		});
	});

	it('UI-27 a full page of recent rows is reported as a lower bound', () => {
		const rows = Array.from({ length: 3 }, (_, i) => daysAgo(i));
		expect(countRecent(rows, { now, pageSize: 3 })).toEqual({ count: 3, atLeast: true });
	});

	it('UI-27 ignores dates it cannot read', () => {
		expect(countRecent(['not a date', daysAgo(1)], { now, pageSize: 50 })).toEqual({
			count: 1,
			atLeast: false
		});
	});
});
