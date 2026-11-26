import { describe, expect, it } from 'vitest';
import { m } from '#lib/paraglide/messages.js';
import {
	cancelImpact,
	featureLabel,
	invoiceStatusVariant,
	paymentMethodLabel,
	planChangeImpact,
	premiumFeatures,
	retryPlan
} from './impact';
import type { InvoiceDetail, Plan, Subscription } from './types';

// U5 billing (employer-10, -11, -21, API §8): what a plan change and a cancellation do, said
// before the user confirms; a failed payment can be paid again; payment methods and invoice
// states read as words, each state with its own tone.

function plan(over: Partial<Plan>): Plan {
	return {
		id: '0192a3b4-0000-7000-8000-000000000001',
		name: 'Starter',
		slug: 'starter',
		price_idr: 299000,
		duration_days: 30,
		post_limit: 5,
		is_featured_allowed: false,
		is_sponsored_allowed: false,
		has_analytics: true,
		has_talent_pool: false,
		features: [],
		...over
	};
}

const starter = plan({});
const pro = plan({
	id: '0192a3b4-0000-7000-8000-000000000002',
	name: 'Pro',
	slug: 'pro',
	price_idr: 999000,
	post_limit: 20,
	is_featured_allowed: true,
	is_sponsored_allowed: true,
	has_talent_pool: true
});

function subscription(over: Partial<Subscription> = {}, of: Plan = starter): Subscription {
	return {
		id: '0192a3b4-0000-7000-8000-0000000000c1',
		plan: {
			id: of.id,
			name: of.name,
			slug: of.slug,
			is_featured_allowed: of.is_featured_allowed,
			is_sponsored_allowed: of.is_sponsored_allowed,
			has_analytics: of.has_analytics,
			has_talent_pool: of.has_talent_pool
		},
		status: 'active',
		start_date: '2026-11-10',
		end_date: '2026-12-10',
		posts_used: 2,
		posts_limit: of.post_limit,
		posts_remaining: of.post_limit - 2,
		...over
	};
}

describe('TC-PAY-502 (web, employer-11) plan change impact', () => {
	it('TC-PAY-502 compares the price, quota and features of an upgrade', () => {
		expect(planChangeImpact(subscription(), [starter, pro], pro)).toEqual({
			priceDiff: 700000,
			postsBefore: 5,
			postsAfter: 20,
			postsLeft: 3,
			gained: ['featured', 'sponsored', 'talent_pool'],
			lost: [],
			currentLastDay: '2026-12-09',
			trial: false
		});
	});

	it('TC-PAY-502 says what a downgrade loses', () => {
		const impact = planChangeImpact(subscription({}, pro), [starter, pro], starter);
		expect(impact.priceDiff).toBe(-700000);
		expect(impact.gained).toEqual([]);
		expect(impact.lost).toEqual(['featured', 'sponsored', 'talent_pool']);
		expect(impact.postsBefore).toBe(20);
		expect(impact.postsAfter).toBe(5);
	});

	it('TC-PAY-502 has no price difference for a trial or a plan no longer offered', () => {
		expect(planChangeImpact(subscription({ status: 'trial' }), [starter, pro], pro)).toMatchObject({
			priceDiff: null,
			trial: true
		});
		expect(planChangeImpact(subscription(), [pro], pro).priceDiff).toBeNull();
		expect(
			planChangeImpact(subscription({ end_date: null }), [starter, pro], pro).currentLastDay
		).toBeNull();
	});
});

describe('TC-PAY-511 (web, employer-11) cancellation impact', () => {
	it('TC-PAY-511 lists the premium features, the quota left and the last day given up', () => {
		expect(cancelImpact(subscription({}, pro))).toEqual({
			lost: ['analytics', 'featured', 'sponsored', 'talent_pool'],
			postsLeft: 18,
			lastDay: '2026-12-09',
			trial: false
		});
		expect(cancelImpact(subscription({ status: 'trial', posts_remaining: 3 }))).toEqual({
			lost: ['analytics'],
			postsLeft: 3,
			lastDay: '2026-12-09',
			trial: true
		});
	});

	it('TC-PAY-511 names every premium feature in the UI language', () => {
		expect(premiumFeatures(pro)).toEqual(['analytics', 'featured', 'sponsored', 'talent_pool']);
		expect(featureLabel('talent_pool')).toBe(m.billing_feature_talent_pool());
		expect(featureLabel('analytics')).toBe(m.billing_feature_analytics());
		expect(featureLabel('featured')).toBe(m.billing_feature_featured());
		expect(featureLabel('sponsored')).toBe(m.billing_feature_sponsored());
	});
});

describe('TC-PAY-510 (web, employer-21) payment methods and invoice states', () => {
	it('TC-PAY-510 translates every payment method of the contract in id and en', () => {
		const methods = ['qris', 'va', 'card', 'ewallet'] as const;
		for (const locale of ['id', 'en'] as const) {
			const labels = methods.map((x) => paymentMethodLabel(x, locale));
			expect(new Set(labels).size).toBe(methods.length);
			for (const [i, label] of labels.entries()) {
				// Never the raw enum value (QRIS is the scheme's own name, so it may stay upper case).
				expect(label).not.toBe(methods[i]);
				if (methods[i] !== 'qris') expect(label).not.toBe(methods[i].toUpperCase());
			}
		}
		expect(paymentMethodLabel('qris', 'id')).toBe('QRIS');
		expect(paymentMethodLabel('va', 'id')).toBe('Transfer virtual account');
		expect(paymentMethodLabel('va', 'en')).toBe('Virtual account transfer');
		expect(paymentMethodLabel('card', 'id')).toBe('Kartu kredit/debit');
		expect(paymentMethodLabel('card', 'en')).toBe('Credit or debit card');
		expect(paymentMethodLabel('ewallet', 'id')).toBe('Dompet digital');
		expect(paymentMethodLabel('ewallet', 'en')).toBe('E-wallet');
	});

	it('TC-PAY-510 gives paid, pending, failed and expired invoices their own tone', () => {
		const tones = (['paid', 'pending', 'failed', 'void'] as const).map(invoiceStatusVariant);
		expect(tones).toEqual(['success', 'warning', 'destructive', 'neutral']);
	});
});

describe('TC-PAY-520 (web, employer-10) paying a failed invoice again', () => {
	const invoice = (over: Partial<InvoiceDetail>): InvoiceDetail => ({
		id: '0192a3b4-0000-7000-8000-0000000000e1',
		invoice_number: 'INV-2026-000001',
		purpose: 'subscription',
		subscription: { id: '0192a3b4-0000-7000-8000-0000000000c9', plan_name: 'Pro' },
		post_purchase: null,
		amount_idr: 999000,
		currency: 'IDR',
		status: 'failed',
		checkout_url: null,
		due_date: '2026-11-27',
		paid_at: null,
		created_at: '2026-11-26T08:00:00Z',
		transactions: [],
		...over
	});

	it('TC-PAY-520 finds the offered plan of a failed subscription invoice by its name', () => {
		expect(retryPlan(invoice({}), [starter, pro])).toEqual(pro);
		expect(retryPlan(invoice({ subscription: { id: 'x', plan_name: 'Gone' } }), [pro])).toBeNull();
		expect(retryPlan(invoice({ purpose: 'post_purchase', subscription: null }), [pro])).toBeNull();
	});
});
