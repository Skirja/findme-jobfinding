import { describe, expect, it } from 'vitest';
import { ApiError } from '#lib/api/errors.js';
import { notificationTarget, notificationText } from '#lib/features/notifications/text.js';
import type { Notification } from '#lib/features/notifications/types.js';
import {
	billingErrorMessage,
	formatDate,
	formatIDR,
	lastValidDay,
	planFeatures,
	safeCheckoutUrl,
	subscriptionStatusLabel
} from './format';
import { billingKeys } from './queries';
import { creditsSchema } from './schemas';
import type { Plan } from './types';

const pro: Plan = {
	id: '0192a3b4-0000-7000-8000-000000000001',
	name: 'Pro',
	slug: 'pro',
	price_idr: 999000,
	duration_days: 30,
	post_limit: 20,
	is_featured_allowed: true,
	is_sponsored_allowed: true,
	has_analytics: true,
	has_talent_pool: true,
	features: ['ignored']
};

// TC-PAY-501 (web): plan cards show the IDR price and the localized features.
describe('plan display', () => {
	it('formats rupiah without decimals', () => {
		expect(formatIDR(999000, 'id').replace(/\s/g, ' ')).toBe('Rp 999.000');
		expect(formatIDR(999000, 'en')).toContain('999,000');
	});
	it('builds feature lines from the flags', () => {
		expect(planFeatures(pro)).toHaveLength(5);
		expect(
			planFeatures({ ...pro, is_featured_allowed: false, has_talent_pool: false })
		).toHaveLength(3);
	});
	it('shows the day before the exclusive end date as the last valid day', () => {
		expect(lastValidDay('2026-11-24')).toBe('2026-11-23');
		expect(lastValidDay('2026-03-01')).toBe('2026-02-28');
		expect(lastValidDay(null)).toBeNull();
		expect(lastValidDay('soon')).toBeNull();
	});
	it('formats API dates in UTC', () => {
		expect(formatDate('2026-07-31', 'en')).toContain('2026');
		expect(formatDate(null, 'en')).toBe('-');
	});
	it('labels the trial status', () => {
		expect(subscriptionStatusLabel('trial')).not.toBe(subscriptionStatusLabel('active'));
	});
});

// TC-PAY-503 (web): only an absolute http(s) checkout URL is followed.
describe('safeCheckoutUrl', () => {
	it('accepts http and https', () => {
		expect(safeCheckoutUrl('https://checkout.xendit.co/x')).toBe('https://checkout.xendit.co/x');
		expect(safeCheckoutUrl('http://localhost:8080/employer/billing/result?invoice_id=1')).toContain(
			'invoice_id=1'
		);
	});
	it('rejects scripts and relative values', () => {
		expect(safeCheckoutUrl('javascript:alert(1)')).toBeNull();
		expect(safeCheckoutUrl('/relative')).toBeNull();
	});
});

// TC-PAY-520 (web): the credit form mirrors PostPurchaseRequest (1..50).
describe('creditsSchema', () => {
	it.each([1, 50])('accepts %i', (quantity) => {
		expect(creditsSchema.safeParse({ quantity }).success).toBe(true);
	});
	it.each([0, 51, 1.5, null])('rejects %s', (quantity) => {
		expect(creditsSchema.safeParse({ quantity }).success).toBe(false);
	});
});

// TC-PAY-502 (web): server codes become user messages.
describe('billingErrorMessage', () => {
	it('distinguishes the documented codes', () => {
		const msg = (code: string) =>
			billingErrorMessage(new ApiError({ status: 409, code, message: 'x' }));
		expect(msg('DUPLICATE_RESOURCE')).not.toBe(msg('INVALID_STATE'));
		expect(msg('PAYMENT_GATEWAY_ERROR')).not.toBe(msg('UNKNOWN'));
		expect(billingErrorMessage(new Error('boom'))).toBe(msg('UNKNOWN'));
	});
	it('keys every list by page', () => {
		expect(billingKeys.invoices(2)).toEqual(['billing', 'invoices', 2]);
	});
});

function note(data: Record<string, unknown>): Notification {
	return {
		id: '0192a3b4-0000-7000-8000-000000000002',
		type: 'payment',
		title: 'stored',
		body: 'stored',
		data,
		is_read: false,
		read_at: null,
		created_at: '2026-11-10T08:00:00Z'
	};
}

// TC-PAY-516, TC-PAY-515 (web): billing notifications render in the UI language and open
// the billing dashboard.
describe('billing notifications', () => {
	it('renders payment and subscription kinds', () => {
		expect(notificationText(note({ kind: 'payment_completed', plan_name: 'Pro' })).body).toContain(
			'Pro'
		);
		expect(notificationText(note({ kind: 'payment_completed', quantity: 3 })).body).toContain('3');
		expect(
			notificationText(
				note({ kind: 'subscription_expiring', plan_name: 'Pro', end_date: '2026-11-17' })
			).body
		).toContain('2026');
		expect(
			notificationText(note({ kind: 'subscription_expired', plan_name: 'Pro' })).title
		).not.toBe('stored');
	});
	it('targets the billing page for employers only', () => {
		expect(notificationTarget(note({ kind: 'payment_completed' }), 'employer')).toBe(
			'/employer/billing'
		);
		expect(notificationTarget(note({ kind: 'subscription_expired' }), 'seeker')).toBeNull();
	});
});
