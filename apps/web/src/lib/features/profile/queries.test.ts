import { describe, expect, it } from 'vitest';
import { parseFinished } from './queries';
import type { Resume } from './types';

const resume = (id: string, parse_status: Resume['parse_status']) =>
	({ id, parse_status }) as Resume;

// TC-USER-208 (web): when a background parse finishes, the lists it may have changed refresh.
describe('parseFinished', () => {
	it('detects a pending resume that finished', () => {
		expect(parseFinished([resume('a', 'pending')], [resume('a', 'parsed')])).toBe(true);
		expect(parseFinished([resume('a', 'pending')], [resume('a', 'parse_failed')])).toBe(true);
	});
	it('ignores resumes that were never pending or are still pending', () => {
		expect(parseFinished(undefined, [resume('a', 'parsed')])).toBe(false);
		expect(parseFinished([resume('a', 'pending')], [resume('a', 'pending')])).toBe(false);
		expect(parseFinished([resume('a', 'parsed')], [resume('a', 'parsed')])).toBe(false);
	});
});
