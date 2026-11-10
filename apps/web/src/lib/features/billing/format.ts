import { isApiError } from '#lib/api/errors.js';
import { m } from '#lib/paraglide/messages.js';
import type { InvoiceStatus, Plan, SubscriptionStatus } from './types';

function tag(locale: string): string {
	return locale === 'en' ? 'en-US' : 'id-ID';
}

/** "Rp 999.000" / "IDR 999,000" in the UI language; whole rupiah only. */
export function formatIDR(amount: number, locale: string): string {
	return new Intl.NumberFormat(tag(locale), {
		style: 'currency',
		currency: 'IDR',
		maximumFractionDigits: 0
	}).format(amount);
}

/** A calendar date of the API (`YYYY-MM-DD`), shown as a long date in UTC. */
export function formatDate(day: string | null | undefined, locale: string): string {
	if (!day) return '-';
	return new Intl.DateTimeFormat(tag(locale), { dateStyle: 'medium', timeZone: 'UTC' }).format(
		new Date(`${day}T00:00:00Z`)
	);
}

/**
 * The last valid day of a subscription: `end_date` is exclusive (API §8), so the day before.
 */
export function lastValidDay(end: string | null | undefined): string | null {
	if (!end) return null;
	const d = new Date(`${end}T00:00:00Z`);
	// A malformed value (event data is not typed) shows as unknown instead of throwing.
	if (Number.isNaN(d.getTime())) return null;
	d.setUTCDate(d.getUTCDate() - 1);
	return d.toISOString().slice(0, 10);
}

/** A timestamp of the API in the reader's time zone. */
export function formatDateTime(iso: string | null | undefined, locale: string): string {
	if (!iso) return '-';
	return new Intl.DateTimeFormat(tag(locale), { dateStyle: 'medium', timeStyle: 'short' }).format(
		new Date(iso)
	);
}

export function subscriptionStatusLabel(s: SubscriptionStatus): string {
	switch (s) {
		case 'trial':
			return m.billing_status_trial();
		case 'active':
			return m.billing_status_active();
		case 'pending':
			return m.billing_status_pending();
		case 'suspended':
			return m.billing_status_suspended();
		case 'expired':
			return m.billing_status_expired();
		default:
			return m.billing_status_cancelled();
	}
}

export function invoiceStatusLabel(s: InvoiceStatus): string {
	switch (s) {
		case 'paid':
			return m.billing_invoice_paid();
		case 'failed':
			return m.billing_invoice_failed();
		case 'void':
			return m.billing_invoice_void();
		default:
			return m.billing_invoice_pending();
	}
}

/** The feature lines of a plan, built from its limits and flags in the UI language. */
export function planFeatures(p: Plan): string[] {
	const out: string[] = [m.billing_feature_posts({ count: p.post_limit, days: p.duration_days })];
	if (p.has_analytics) out.push(m.billing_feature_analytics());
	if (p.is_featured_allowed) out.push(m.billing_feature_featured());
	if (p.is_sponsored_allowed) out.push(m.billing_feature_sponsored());
	if (p.has_talent_pool) out.push(m.billing_feature_talent_pool());
	return out;
}

/**
 * The checkout URL the browser may be sent to: only an absolute http(s) URL from the server.
 */
export function safeCheckoutUrl(raw: string): string | null {
	try {
		const u = new URL(raw);
		return u.protocol === 'https:' || u.protocol === 'http:' ? u.href : null;
	} catch {
		return null;
	}
}

/** A user-facing message for a failed payment call (API §15 codes). */
export function billingErrorMessage(err: unknown): string {
	if (!isApiError(err)) return m.billing_err_generic();
	switch (err.code) {
		case 'PAYMENT_GATEWAY_ERROR':
			return m.billing_err_gateway();
		case 'DUPLICATE_RESOURCE':
			return m.billing_err_trial_used();
		case 'INVALID_STATE':
			return m.billing_err_invalid_state();
		case 'IDEMPOTENCY_KEY_REUSED':
			return m.billing_err_generic();
		case 'FORBIDDEN':
			return m.billing_err_forbidden();
		case 'ORGANIZATION_NOT_FOUND':
			return m.billing_err_no_organization();
		case 'VALIDATION_FAILED':
			return m.billing_err_plan();
		case 'RATE_LIMITED':
			return err.retryAfter === null
				? m.billing_err_rate_limited_short()
				: m.billing_err_rate_limited({ seconds: err.retryAfter });
		default:
			return m.billing_err_generic();
	}
}
