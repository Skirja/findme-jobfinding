import { relativeTime } from '#lib/features/notifications/text.js';
import { m } from '#lib/paraglide/messages.js';
import type { Message, PresenceStatus } from './types';

type Locale = 'id' | 'en';

function asLocale(locale: string): Locale {
	return locale === 'en' ? 'en' : 'id';
}

function intlLocale(locale: string): string {
	return asLocale(locale) === 'en' ? 'en-US' : 'id-ID';
}

/** One day of the conversation, oldest message first (design doc §B.12, auth-comms-14). */
export interface DayGroup<T> {
	/** The local calendar day, `YYYY-M-D`. */
	key: string;
	/** The first message's time, for the separator label. */
	date: Date;
	items: T[];
}

function dayKey(d: Date): string {
	return `${d.getFullYear()}-${d.getMonth() + 1}-${d.getDate()}`;
}

/** Splits a list sorted oldest first into local days, keeping the order. */
export function groupByDay<T extends { sent_at: string }>(items: readonly T[]): DayGroup<T>[] {
	const days: DayGroup<T>[] = [];
	for (const item of items) {
		const date = new Date(item.sent_at);
		const key = dayKey(date);
		const last = days.at(-1);
		if (last && last.key === key) last.items.push(item);
		else days.push({ key, date, items: [item] });
	}
	return days;
}

function startOfDay(d: Date): number {
	return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

/** The day separator: "Hari ini", "Kemarin", a weekday within the week, else the date. */
export function dayLabel(date: Date, locale: string, now: Date = new Date()): string {
	const loc = asLocale(locale);
	const days = Math.round((startOfDay(now) - startOfDay(date)) / 86_400_000);
	if (days === 0) return m.chat_day_today({}, { locale: loc });
	if (days === 1) return m.chat_day_yesterday({}, { locale: loc });
	if (days > 1 && days < 7) {
		return new Intl.DateTimeFormat(intlLocale(loc), { weekday: 'long' }).format(date);
	}
	return new Intl.DateTimeFormat(intlLocale(loc), {
		day: 'numeric',
		month: 'long',
		...(date.getFullYear() === now.getFullYear() ? {} : { year: 'numeric' })
	}).format(date);
}

/** The time on a bubble ("09.05" / "9:05 PM"); the separator above it gives the day. */
export function timeOfDay(iso: string, locale: string): string {
	return new Intl.DateTimeFormat(intlLocale(locale), { timeStyle: 'short' }).format(new Date(iso));
}

/** Under a minute, "last seen" reads "just now" instead of "now". */
const JUST_NOW_MS = 60_000;

/**
 * The partner's presence in the header (FR-409): "Online" or "away" while connected, else when
 * they were last seen, or plain "Offline" when the server has no `last_seen`.
 */
export function lastSeenText(
	presence: PresenceStatus,
	lastSeen: string | null,
	locale: string,
	now: Date = new Date()
): string {
	const loc = asLocale(locale);
	if (presence === 'online') return m.chat_presence_online({}, { locale: loc });
	if (presence === 'away') return m.chat_presence_away({}, { locale: loc });
	if (!lastSeen) return m.chat_presence_offline({}, { locale: loc });
	if (now.getTime() - new Date(lastSeen).getTime() < JUST_NOW_MS) {
		return m.chat_last_seen_just_now({}, { locale: loc });
	}
	return m.chat_last_seen({ when: relativeTime(lastSeen, loc, now) }, { locale: loc });
}

/**
 * Whether a key press in the composer sends the message (auth-comms-08). On a coarse pointer
 * (a phone keyboard) Enter adds a new line and the Send button sends; elsewhere Enter sends and
 * Shift+Enter adds a new line. A key that finishes an IME composition never sends.
 */
export function enterSends(
	e: Pick<KeyboardEvent, 'key' | 'shiftKey' | 'isComposing'>,
	coarse: boolean
): boolean {
	return e.key === 'Enter' && !e.shiftKey && !e.isComposing && !coarse;
}

/** How close to the end the reader still counts as "at the bottom", in pixels. */
export const BOTTOM_THRESHOLD_PX = 64;

/** Whether a scroll container shows its end (auth-comms-07). */
export function isNearBottom(
	el: Pick<HTMLElement, 'scrollTop' | 'scrollHeight' | 'clientHeight'>,
	threshold = BOTTOM_THRESHOLD_PX
): boolean {
	return el.scrollHeight - el.scrollTop - el.clientHeight <= threshold;
}

/** The newest message from the other participant in a list sorted oldest first. */
export function newestIncoming(messages: readonly Message[], me: string): Message | null {
	return messages.findLast((x) => x.sender_id !== me) ?? null;
}
