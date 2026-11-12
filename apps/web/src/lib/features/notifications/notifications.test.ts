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

// TC-JOB-338 (web): the S8 application notices render in the UI language and open the
// application or the applicant pipeline.
describe('application notifications', () => {
	const appId = '0192a3b4-0000-7000-8000-0000000000aa';
	const jobId = '0192a3b4-0000-7000-8000-0000000000bb';
	const data = {
		application_id: appId,
		job_id: jobId,
		job_title: 'Frontend Intern',
		organization_name: 'PT Maju'
	};

	it('renders submitted, received and status changed', () => {
		const sent = notificationText(
			note({ type: 'application_status', data: { ...data, kind: 'application_submitted' } })
		);
		expect(sent.title).not.toBe('Judul tersimpan');
		expect(sent.body).toContain('Frontend Intern');
		expect(sent.body).toContain('PT Maju');
		const received = notificationText(
			note({ type: 'application_status', data: { ...data, kind: 'application_received' } })
		);
		expect(received.body).toContain('Frontend Intern');
		const changed = notificationText(
			note({
				type: 'application_status',
				data: { ...data, kind: 'application_status_changed', status: 'interview' }
			})
		);
		expect(changed.body).toContain('Frontend Intern');
		expect(changed.body).not.toBe('Isi tersimpan');
	});

	it('keeps the stored body for an unknown status', () => {
		const t = notificationText(
			note({ data: { ...data, kind: 'application_status_changed', status: 'hired' } })
		);
		expect(t.body).toBe('Isi tersimpan');
	});

	it('links the seeker to the application and the owner to the applicants', () => {
		const sent = note({ data: { ...data, kind: 'application_submitted' } });
		expect(notificationTarget(sent, 'seeker')).toBe(`/seeker/applications/${appId}`);
		expect(notificationTarget(sent, 'employer')).toBeNull();
		const changed = note({ data: { ...data, kind: 'application_status_changed' } });
		expect(notificationTarget(changed, 'seeker')).toBe(`/seeker/applications/${appId}`);
		const received = note({ data: { ...data, kind: 'application_received' } });
		expect(notificationTarget(received, 'employer')).toBe(`/employer/applicants/${jobId}`);
		expect(notificationTarget(received, 'seeker')).toBeNull();
	});

	it('never builds a path from an id that is not a uuid', () => {
		const odd = note({ data: { kind: 'application_submitted', application_id: '../admin' } });
		expect(notificationTarget(odd, 'seeker')).toBeNull();
	});
});

// TC-ADMIN-713 (web): the employer's job moderation notice renders in the UI language and
// opens the job in the employer area.
describe('job moderation notification', () => {
	const jobId = '0192a3b4-0000-7000-8000-0000000000cc';
	const data = {
		kind: 'job_moderated',
		job_id: jobId,
		job_title: 'Frontend Intern',
		moderation_status: 'rejected',
		reason: 'Konten spam'
	};

	it('renders flagged and removed with the job and the reason', () => {
		const removed = notificationText(note({ data }));
		expect(removed.title).not.toBe('Judul tersimpan');
		expect(removed.body).toContain('Frontend Intern');
		expect(removed.body).toContain('Konten spam');
		const flagged = notificationText(note({ data: { ...data, moderation_status: 'flagged' } }));
		expect(flagged.title).not.toBe(removed.title);
		expect(flagged.body).toContain('Konten spam');
	});

	it('keeps the stored text for an unknown status', () => {
		expect(notificationText(note({ data: { ...data, moderation_status: 'approved' } }))).toEqual({
			title: 'Judul tersimpan',
			body: 'Isi tersimpan'
		});
	});

	it('links the employer to the job', () => {
		expect(notificationTarget(note({ data }), 'employer')).toBe(`/employer/jobs/${jobId}`);
		expect(notificationTarget(note({ data }), 'campus')).toBe(`/campus/jobs/${jobId}`);
		expect(notificationTarget(note({ data }), 'seeker')).toBeNull();
		expect(
			notificationTarget(note({ data: { ...data, job_id: '../x' } }), 'employer')
		).toBeNull();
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
