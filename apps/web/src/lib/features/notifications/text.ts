import { STATUSES, statusLabel } from '#lib/features/applications/status.js';
import type { ApplicationStatus } from '#lib/features/applications/types.js';
import { formatDate, lastValidDay } from '#lib/features/billing/format.js';
import { getLocale } from '#lib/paraglide/runtime.js';
import type { Role } from '#lib/session.svelte.js';
import { m } from '#lib/paraglide/messages.js';
import type { Notification, NotificationType } from './types';

/** The title and body of a notification in the reader's language. */
export interface NotificationText {
	title: string;
	body: string | null;
}

function str(v: unknown): string | null {
	return typeof v === 'string' && v.trim() !== '' ? v : null;
}

const UUID = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

/** An id of the notification data, only when it is a uuid (it becomes part of a path). */
function uuid(v: unknown): string | null {
	return typeof v === 'string' && UUID.test(v) ? v : null;
}

const SLUG = /^[a-z0-9]+(?:-[a-z0-9]+)*$/;

/** The jobs of a job alert's data (S9): titles for the text, slugs for the link. */
function alertJobs(v: unknown): { title: string; slug: string | null }[] {
	if (!Array.isArray(v)) return [];
	return v.flatMap((j: unknown) => {
		if (typeof j !== 'object' || j === null) return [];
		const r = j as Record<string, unknown>;
		const title = str(r.title);
		const slug = typeof r.slug === 'string' && SLUG.test(r.slug) ? r.slug : null;
		return title ? [{ title, slug }] : [];
	});
}

/**
 * The job moderation notice of S17 (ADR-0029 §6, `data.kind` `job_moderated`): the job, the
 * moderation status (`flagged` or `rejected`) and the admin's reason. Kept in one place so the
 * kind can be renamed with the event.
 */
function jobModeratedText(n: Notification): NotificationText {
	const job = str(n.data.job_title) ?? '-';
	const reason = str(n.data.reason) ?? '-';
	switch (n.data.moderation_status) {
		case 'flagged':
			return {
				title: m.notif_job_flagged_title(),
				body: m.notif_job_flagged_body({ job, reason })
			};
		case 'rejected':
			return {
				title: m.notif_job_removed_title(),
				body: m.notif_job_removed_body({ job, reason })
			};
		default:
			return { title: n.title, body: n.body };
	}
}

function applicationStatus(v: unknown): ApplicationStatus | null {
	return STATUSES.find((s) => s === v) ?? null;
}

/**
 * Renders a notification by its `data.kind` so it follows the UI language; an unknown kind
 * falls back to the stored (Indonesian) title and body.
 */
export function notificationText(n: Notification): NotificationText {
	switch (str(n.data.kind)) {
		case 'welcome':
			return { title: m.notif_welcome_title(), body: m.notif_welcome_body() };
		case 'organization_verified':
			return { title: m.notif_org_verified_title(), body: m.notif_org_verified_body() };
		case 'organization_rejected': {
			const reason = str(n.data.reason);
			return {
				title: m.notif_org_rejected_title(),
				body: reason ? m.notif_org_rejected_reason({ reason }) : m.notif_org_rejected_body()
			};
		}
		case 'payment_completed': {
			const plan = str(n.data.plan_name);
			const count = typeof n.data.quantity === 'number' ? n.data.quantity : null;
			return {
				title: m.notif_payment_title(),
				body: plan
					? m.notif_payment_plan_body({ plan })
					: count !== null
						? m.notif_payment_credits_body({ count })
						: n.body
			};
		}
		case 'subscription_expiring': {
			const plan = str(n.data.plan_name) ?? '-';
			const date = formatDate(lastValidDay(str(n.data.end_date)), getLocale());
			return {
				title: m.notif_sub_expiring_title(),
				body: m.notif_sub_expiring_body({ plan, date })
			};
		}
		case 'subscription_expired':
			return {
				title: m.notif_sub_expired_title(),
				body: m.notif_sub_expired_body({ plan: str(n.data.plan_name) ?? '-' })
			};
		case 'application_submitted':
			return {
				title: m.notif_app_submitted_title(),
				body: m.notif_app_submitted_body({
					job: str(n.data.job_title) ?? '-',
					organization: str(n.data.organization_name) ?? '-'
				})
			};
		case 'application_received':
			return {
				title: m.notif_app_received_title(),
				body: m.notif_app_received_body({ job: str(n.data.job_title) ?? '-' })
			};
		case 'application_status_changed': {
			const status = applicationStatus(n.data.status);
			return {
				title: m.notif_app_status_title(),
				body: status
					? m.notif_app_status_body({
							job: str(n.data.job_title) ?? '-',
							organization: str(n.data.organization_name) ?? '-',
							status: statusLabel(status)
						})
					: n.body
			};
		}
		case 'job_alert': {
			const jobs = alertJobs(n.data.jobs);
			if (jobs.length === 0) return { title: n.title, body: n.body };
			return {
				title: m.notif_job_alert_title(),
				body: m.notif_job_alert_body({
					count: jobs.length,
					name: str(n.data.saved_search_name) ?? '-',
					jobs: jobs.map((j) => j.title).join(', ')
				})
			};
		}
		case 'message_unread': {
			const sender = str(n.data.sender_name);
			return {
				title: m.notif_message_unread_title(),
				body: sender ? m.notif_message_unread_body({ sender }) : m.notif_message_unread_body_anon()
			};
		}
		case 'job_moderated':
			return jobModeratedText(n);
		default:
			return { title: n.title, body: n.body };
	}
}

const TYPE_LABELS: Record<NotificationType, () => string> = {
	application_status: m.notif_type_application_status,
	job_alert: m.notif_type_job_alert,
	message: m.notif_type_message,
	system: m.notif_type_system,
	payment: m.notif_type_payment,
	organization_verified: m.notif_type_organization_verified
};

/** The label of a notification type. */
export function typeLabel(t: NotificationType): string {
	return TYPE_LABELS[t]();
}

/**
 * Where a notification leads, as an unlocalized app path, or null when it has no target.
 * Organization decisions open the organization page of the reader's area; application notices
 * open the seeker's application or the employer's applicant pipeline.
 */
export function notificationTarget(n: Notification, role: Role): string | null {
	switch (str(n.data.kind)) {
		case 'welcome':
			return role === 'seeker' ? '/seeker/profile' : role === 'admin' ? null : `/${role}`;
		case 'organization_verified':
		case 'organization_rejected':
			return role === 'employer' || role === 'campus' ? `/${role}/organization` : null;
		case 'payment_completed':
		case 'subscription_expiring':
		case 'subscription_expired':
			return role === 'employer' ? '/employer/billing' : null;
		case 'application_submitted':
		case 'application_status_changed': {
			const id = uuid(n.data.application_id);
			return role === 'seeker' && id ? `/seeker/applications/${id}` : null;
		}
		case 'application_received': {
			const id = uuid(n.data.job_id);
			return role === 'employer' && id ? `/employer/applicants/${id}` : null;
		}
		case 'job_alert': {
			if (role !== 'seeker') return null;
			const jobs = alertJobs(n.data.jobs);
			return jobs.length === 1 && jobs[0].slug ? `/jobs/${jobs[0].slug}` : '/seeker/saved/searches';
		}
		case 'message_unread': {
			const id = uuid(n.data.conversation_id);
			return (role === 'seeker' || role === 'employer') && id ? `/messages/${id}` : null;
		}
		case 'job_moderated': {
			const id = uuid(n.data.job_id);
			return (role === 'employer' || role === 'campus') && id ? `/${role}/jobs/${id}` : null;
		}
		default:
			return null;
	}
}

const UNITS: [Intl.RelativeTimeFormatUnit, number][] = [
	['year', 365 * 24 * 3600],
	['month', 30 * 24 * 3600],
	['week', 7 * 24 * 3600],
	['day', 24 * 3600],
	['hour', 3600],
	['minute', 60]
];

/** "5 menit lalu" / "5 minutes ago"; under a minute is "now". */
export function relativeTime(iso: string, locale: string, now: Date = new Date()): string {
	const seconds = Math.round((new Date(iso).getTime() - now.getTime()) / 1000);
	const rtf = new Intl.RelativeTimeFormat(locale === 'en' ? 'en' : 'id', { numeric: 'auto' });
	for (const [unit, size] of UNITS) {
		if (Math.abs(seconds) >= size) return rtf.format(Math.trunc(seconds / size), unit);
	}
	return rtf.format(0, 'second');
}

/** The bell badge: counts above 99 show as "99+". */
export function badgeCount(n: number): string {
	return n > 99 ? '99+' : String(n);
}
