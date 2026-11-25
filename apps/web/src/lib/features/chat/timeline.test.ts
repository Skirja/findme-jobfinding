import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import {
	dayLabel,
	enterSends,
	groupByDay,
	isNearBottom,
	lastSeenText,
	newestIncoming,
	timeOfDay
} from './timeline';
import type { Message } from './types';

// TC-UX-406 (U4, design doc §B.12, audit auth-comms-08, -13, -14, -15; FR-409): the chat
// timeline groups messages by day with a separator, shows the time on every bubble, the header
// says when an offline partner was last seen, Enter only sends on a fine pointer, only a new
// incoming message is announced, and the view only follows new messages from the bottom.

const ME = '0192a3b4-0000-7000-8000-0000000000aa';
const YOU = '0192a3b4-0000-7000-8000-0000000000bb';

function msg(id: string, sender: string, sent: Date): Message {
	return {
		id,
		conversation_id: '0192a3b4-0000-7000-8000-000000000001',
		sender_id: sender,
		content: `pesan ${id}`,
		type: 'text',
		attachment: null,
		read_at: null,
		sent_at: sent.toISOString()
	};
}

/** A local time on a day relative to `now`. */
function at(now: Date, daysAgo: number, hour: number, minute = 0): Date {
	return new Date(now.getFullYear(), now.getMonth(), now.getDate() - daysAgo, hour, minute);
}

const NOW = new Date(2026, 10, 26, 15, 30);

describe('TC-UX-406 day separators', () => {
	it('TC-UX-406 groups messages by local day, oldest first, keeping their order', () => {
		const list = [
			msg('a', YOU, at(NOW, 3, 9)),
			msg('b', ME, at(NOW, 1, 23, 59)),
			msg('c', YOU, at(NOW, 0, 0, 1)),
			msg('d', ME, at(NOW, 0, 14))
		];
		const days = groupByDay(list);
		expect(days.map((d) => d.items.map((x) => x.id))).toEqual([['a'], ['b'], ['c', 'd']]);
		expect(new Set(days.map((d) => d.key)).size).toBe(3);
	});

	it('TC-UX-406 labels today, yesterday, this week and older days', () => {
		expect(dayLabel(at(NOW, 0, 8), 'id', NOW)).toBe(m.chat_day_today({}, { locale: 'id' }));
		expect(dayLabel(at(NOW, 1, 8), 'id', NOW)).toBe(m.chat_day_yesterday({}, { locale: 'id' }));
		expect(dayLabel(at(NOW, 1, 8), 'en', NOW)).toBe(m.chat_day_yesterday({}, { locale: 'en' }));
		// Within the week: the weekday name; the 26th of November 2026 is a Thursday.
		expect(dayLabel(at(NOW, 3, 8), 'id', NOW)).toBe('Senin');
		expect(dayLabel(at(NOW, 3, 8), 'en', NOW)).toBe('Monday');
		// Older: the date, with the year only when it is another year.
		expect(dayLabel(new Date(2026, 9, 2, 10), 'id', NOW)).toBe('2 Oktober');
		expect(dayLabel(new Date(2025, 9, 2, 10), 'en', NOW)).toBe('October 2, 2025');
	});

	it('TC-UX-406 every bubble shows its time of day', () => {
		expect(timeOfDay(at(NOW, 2, 9, 5).toISOString(), 'id')).toBe('09.05');
		expect(timeOfDay(at(NOW, 2, 21, 5).toISOString(), 'en')).toMatch(/^9:05\sPM$/);
	});
});

describe('TC-UX-406 last_seen (FR-409)', () => {
	it('TC-UX-406 an online or away partner shows the presence label', () => {
		expect(lastSeenText('online', null, 'id', NOW)).toBe(m.chat_presence_online());
		expect(lastSeenText('away', NOW.toISOString(), 'id', NOW)).toBe(m.chat_presence_away());
	});

	it('TC-UX-406 an offline partner shows when they were last seen', () => {
		const five = new Date(NOW.getTime() - 5 * 60_000).toISOString();
		expect(lastSeenText('offline', five, 'id', NOW)).toBe(
			m.chat_last_seen({ when: '5 menit yang lalu' }, { locale: 'id' })
		);
		expect(lastSeenText('offline', five, 'en', NOW)).toBe(
			m.chat_last_seen({ when: '5 minutes ago' }, { locale: 'en' })
		);
		const recent = new Date(NOW.getTime() - 20_000).toISOString();
		expect(lastSeenText('offline', recent, 'id', NOW)).toBe(
			m.chat_last_seen_just_now({}, { locale: 'id' })
		);
	});

	it('TC-UX-406 without a last_seen an offline partner is simply offline', () => {
		expect(lastSeenText('offline', null, 'id', NOW)).toBe(m.chat_presence_offline());
	});
});

describe('TC-UX-406 Enter key', () => {
	const enter = { key: 'Enter', shiftKey: false, isComposing: false };
	it('TC-UX-406 Enter sends on a fine pointer, Shift+Enter never does', () => {
		expect(enterSends(enter, false)).toBe(true);
		expect(enterSends({ ...enter, shiftKey: true }, false)).toBe(false);
		expect(enterSends({ ...enter, isComposing: true }, false)).toBe(false);
		expect(enterSends({ ...enter, key: 'a' }, false)).toBe(false);
	});
	it('TC-UX-406 Enter adds a new line on a coarse pointer (the Send button sends)', () => {
		expect(enterSends(enter, true)).toBe(false);
	});
});

describe('TC-UX-406 newest incoming message and smart scroll', () => {
	it('TC-UX-406 picks the newest message from the other participant', () => {
		const list = [
			msg('a', YOU, at(NOW, 0, 9)),
			msg('b', YOU, at(NOW, 0, 10)),
			msg('c', ME, at(NOW, 0, 11))
		];
		expect(newestIncoming(list, ME)?.id).toBe('b');
		expect(newestIncoming([msg('c', ME, NOW)], ME)).toBeNull();
	});

	it('TC-UX-406 the view counts as at the bottom within a small threshold', () => {
		expect(isNearBottom({ scrollTop: 600, scrollHeight: 1000, clientHeight: 400 })).toBe(true);
		expect(isNearBottom({ scrollTop: 560, scrollHeight: 1000, clientHeight: 400 })).toBe(true);
		expect(isNearBottom({ scrollTop: 100, scrollHeight: 1000, clientHeight: 400 })).toBe(false);
	});
});
