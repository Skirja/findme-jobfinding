import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import {
	LAST_MINUTE_SECONDS,
	FIVE_MINUTES_SECONDS,
	durationMinutes,
	timeAnnouncement,
	timeWarning,
	timeWarningText
} from './timer';

// TC-UX-405 (U4, audit seeker-20, seeker-12): the time left is never told by colour alone. The
// run warns in text at five minutes and at the last minute (only when the test is longer than
// that), and the same words reach screen readers through a live region. The intro states the
// duration in whole minutes.

describe('TC-UX-405 timeWarning', () => {
	const limit = 15 * 60;

	it('TC-UX-405 is silent with more than five minutes left', () => {
		expect(timeWarning(limit, limit)).toBeNull();
		expect(timeWarning(FIVE_MINUTES_SECONDS + 1, limit)).toBeNull();
	});

	it('TC-UX-405 warns at five minutes and at the last minute', () => {
		expect(timeWarning(FIVE_MINUTES_SECONDS, limit)).toBe('five_minutes');
		expect(timeWarning(LAST_MINUTE_SECONDS + 1, limit)).toBe('five_minutes');
		expect(timeWarning(LAST_MINUTE_SECONDS, limit)).toBe('last_minute');
		expect(timeWarning(1, limit)).toBe('last_minute');
	});

	it('TC-UX-405 says nothing once the time is up (the time-up message takes over)', () => {
		expect(timeWarning(0, limit)).toBeNull();
	});

	it('TC-UX-405 skips a threshold the whole test is shorter than', () => {
		// A five-minute test would otherwise warn from its first second.
		expect(timeWarning(FIVE_MINUTES_SECONDS, FIVE_MINUTES_SECONDS)).toBeNull();
		expect(timeWarning(LAST_MINUTE_SECONDS, FIVE_MINUTES_SECONDS)).toBe('last_minute');
		expect(timeWarning(LAST_MINUTE_SECONDS, LAST_MINUTE_SECONDS)).toBeNull();
	});
});

describe('TC-UX-405 warning copy', () => {
	it('TC-UX-405 every warning has visible text', () => {
		expect(timeWarningText('five_minutes')).toBe(m.assess_warn_five());
		expect(timeWarningText('last_minute')).toBe(m.assess_warn_last());
	});

	it('TC-UX-405 the live region says the warning and, in the last minute, the auto-submit', () => {
		expect(timeAnnouncement('five_minutes')).toContain(m.assess_warn_five());
		const last = timeAnnouncement('last_minute');
		expect(last).toContain(m.assess_warn_last());
		expect(last).toContain(m.assess_warn_auto());
		expect(timeAnnouncement(null)).toBe('');
	});
});

describe('TC-UX-405 durationMinutes', () => {
	it('TC-UX-405 gives whole minutes, never zero', () => {
		expect(durationMinutes(900)).toBe(15);
		expect(durationMinutes(90)).toBe(2);
		expect(durationMinutes(20)).toBe(1);
		expect(durationMinutes(0)).toBe(1);
	});
});
