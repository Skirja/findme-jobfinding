import { describe, expect, it } from 'vitest';
import { POLL_MS, WARMUP_MS, WARMUP_POLL_MS, bellPollMs, listQuery, sameFilter } from './queries';
import { preferencesPatch, preferencesSchema } from './schemas';
import { badgeCount, notificationTarget, notificationText, relativeTime } from './text';
import type { Notification } from './types';

function note(over: Partial<Notification> = {}): Notification {
	return {
		id: '0192a3b4-0000-7000-8000-000000000001',
		type: 'system',
		title: 'Judul tersimpan',
		body: 'Isi tersimpan',
		data: {},
		is_read: false,
		read_at: null,
		created_at: '2026-11-10T08:00:00Z',
		...over
	};
}

// TC-NOTIF-902 (web): the list filters map to the contract's query.
describe('listQuery', () => {
	it('sends no filter for all types and read states', () => {
		expect(listQuery({ read: 'all', type: null, page: 1, perPage: 20 })).toEqual({
			page: 1,
			per_page: 20
		});
	});
	it('maps unread, read and type', () => {
		expect(listQuery({ read: 'unread', type: 'payment', page: 2, perPage: 20 })).toEqual({
			is_read: false,
			type: 'payment',
			page: 2,
			per_page: 20
		});
		expect(listQuery({ read: 'read', type: null, page: 1, perPage: 5 }).is_read).toBe(true);
	});
});

// TC-NOTIF-902 (web): the bell polls fast right after a sign-in, then every 30 s.
describe('bellPollMs', () => {
	it('warms up for 30 s, then follows the 30 s poll', () => {
		expect(bellPollMs(0, 0)).toBe(WARMUP_POLL_MS);
		expect(bellPollMs(0, WARMUP_MS - 1)).toBe(WARMUP_POLL_MS);
		expect(bellPollMs(0, WARMUP_MS)).toBe(POLL_MS);
		expect(POLL_MS).toBe(30_000);
	});
});

describe('sameFilter', () => {
	const p = { read: 'unread' as const, type: null, page: 2, perPage: 20 };
	it('keeps the previous page only within the same filter', () => {
		expect(sameFilter({ ...p, page: 1 }, p)).toBe(true);
		expect(sameFilter({ ...p, read: 'all' }, p)).toBe(false);
		expect(sameFilter({ ...p, type: 'payment' }, p)).toBe(false);
		expect(sameFilter(undefined, p)).toBe(false);
	});
});

// TC-NOTIF-907 (web): the form mirrors NotificationPreferences and PATCHes only changes.
describe('preferences', () => {
	const all = {
		email_notifications: true,
		application_status: true,
		job_alerts: true,
		messages: true,
		system: true
	};
	it('requires the five booleans', () => {
		expect(preferencesSchema.safeParse(all).success).toBe(true);
		expect(preferencesSchema.safeParse({ ...all, system: 'no' }).success).toBe(false);
		expect(preferencesSchema.safeParse({ email_notifications: true }).success).toBe(false);
	});
	it('sends only the changed toggles, or nothing', () => {
		expect(preferencesPatch(all, { ...all, system: false, job_alerts: false })).toEqual({
			system: false,
			job_alerts: false
		});
		expect(preferencesPatch(all, all)).toBeNull();
	});
});

// TC-NOTIF-901 (web): known kinds render in the UI language; others use the stored text.
describe('notificationText', () => {
	it('renders known kinds from messages', () => {
		const t = notificationText(note({ data: { kind: 'welcome' } }));
		expect(t.title).not.toBe('Judul tersimpan');
		expect(t.title.length).toBeGreaterThan(0);
		const r = notificationText(
			note({
				type: 'organization_verified',
				data: { kind: 'organization_rejected', reason: 'NIM tidak valid' }
			})
		);
		expect(r.body).toContain('NIM tidak valid');
	});
	it('falls back to the stored text', () => {
		expect(notificationText(note({ data: { kind: 'later_kind' } }))).toEqual({
			title: 'Judul tersimpan',
			body: 'Isi tersimpan'
		});
	});
});

describe('notificationTarget', () => {
	it('opens the area of the reader', () => {
		const verified = note({
			type: 'organization_verified',
			data: { kind: 'organization_verified' }
		});
		expect(notificationTarget(verified, 'employer')).toBe('/employer/organization');
		expect(notificationTarget(verified, 'campus')).toBe('/campus/organization');
		expect(notificationTarget(verified, 'seeker')).toBeNull();
		expect(notificationTarget(note({ data: { kind: 'welcome' } }), 'seeker')).toBe(
			'/seeker/profile'
		);
		expect(notificationTarget(note({ data: { kind: 'welcome' } }), 'admin')).toBeNull();
		expect(notificationTarget(note(), 'seeker')).toBeNull();
	});
});

describe('badge and time', () => {
	it('caps the badge at 99+', () => {
		expect(badgeCount(7)).toBe('7');
		expect(badgeCount(120)).toBe('99+');
	});
	it('formats relative times per locale', () => {
		const now = new Date('2026-11-10T08:05:00Z');
		expect(relativeTime('2026-11-10T08:00:00Z', 'en', now)).toBe('5 minutes ago');
		expect(relativeTime('2026-11-10T08:00:00Z', 'id', now)).toBe('5 menit yang lalu');
		expect(relativeTime('2026-11-10T08:04:50Z', 'en', now)).toBe('now');
	});
});
