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
 * Organization decisions open the organization page of the reader's area.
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
