import { m } from '#lib/paraglide/messages.js';
import { lastValidDay } from './format';
import type {
	InvoiceDetail,
	InvoiceStatus,
	PaymentMethod,
	Plan,
	PlanRef,
	Subscription
} from './types';

/** The premium features a plan can switch on (FR-514), in the order the plan cards list them. */
export type PremiumFeature = 'analytics' | 'featured' | 'sponsored' | 'talent_pool';

/** The premium features of a plan. */
export function premiumFeatures(p: Plan | PlanRef): PremiumFeature[] {
	const out: PremiumFeature[] = [];
	if (p.has_analytics) out.push('analytics');
	if (p.is_featured_allowed) out.push('featured');
	if (p.is_sponsored_allowed) out.push('sponsored');
	if (p.has_talent_pool) out.push('talent_pool');
	return out;
}

export function featureLabel(f: PremiumFeature): string {
	switch (f) {
		case 'analytics':
			return m.billing_feature_analytics();
		case 'featured':
			return m.billing_feature_featured();
		case 'sponsored':
			return m.billing_feature_sponsored();
		default:
			return m.billing_feature_talent_pool();
	}
}

/** What replacing the live subscription with another plan does (employer-11, API §8). */
export interface PlanChangeImpact {
	/** New price minus the current plan's price; null for a trial or a plan no longer offered. */
	priceDiff: number | null;
	/** Job posts per period now and with the new plan. */
	postsBefore: number;
	postsAfter: number;
	/** The current period's unused posts, which end with the current plan. */
	postsLeft: number;
	gained: PremiumFeature[];
	lost: PremiumFeature[];
	/** The current plan's last valid day, given up when the new one starts; null without one. */
	currentLastDay: string | null;
	trial: boolean;
}

/**
 * The impact of subscribing to `next` while `current` is live. A captured subscription starts on
 * the day its payment is confirmed and replaces the live one at once, without a refund; its quota
 * is not carried over (API §8 "One live subscription").
 */
export function planChangeImpact(
	current: Subscription,
	plans: Plan[],
	next: Plan
): PlanChangeImpact {
	const trial = current.status === 'trial';
	const currentPlan = plans.find((p) => p.id === current.plan.id);
	const before = premiumFeatures(current.plan);
	const after = premiumFeatures(next);
	return {
		priceDiff: !trial && currentPlan ? next.price_idr - currentPlan.price_idr : null,
		postsBefore: current.posts_limit,
		postsAfter: next.post_limit,
		postsLeft: current.posts_remaining,
		gained: after.filter((f) => !before.includes(f)),
		lost: before.filter((f) => !after.includes(f)),
		currentLastDay: lastValidDay(current.end_date),
		trial
	};
}

/** What cancelling the live subscription gives up (employer-11, FR-511, FR-514). */
export interface CancelImpact {
	lost: PremiumFeature[];
	postsLeft: number;
	/** The last valid day the cancellation gives up; null for a plan without an end. */
	lastDay: string | null;
	/** A cancelled trial cannot be started again (FR-513). */
	trial: boolean;
}

/** Cancelling ends the plan at once, without a refund (API §8.6); bought credits stay. */
export function cancelImpact(s: Subscription): CancelImpact {
	return {
		lost: premiumFeatures(s.plan),
		postsLeft: s.posts_remaining,
		lastDay: lastValidDay(s.end_date),
		trial: s.status === 'trial'
	};
}

/** A payment method of the contract in words (employer-21), in the UI language or `locale`. */
export function paymentMethodLabel(method: PaymentMethod, locale?: 'id' | 'en'): string {
	const opts = locale ? { locale } : undefined;
	switch (method) {
		case 'qris':
			return m.billing_method_qris({}, opts);
		case 'va':
			return m.billing_method_va({}, opts);
		case 'card':
			return m.billing_method_card({}, opts);
		default:
			return m.billing_method_ewallet({}, opts);
	}
}

/** The badge tone of an invoice state: each state reads differently (employer-21, T11). */
export function invoiceStatusVariant(
	s: InvoiceStatus
): 'success' | 'warning' | 'destructive' | 'neutral' {
	switch (s) {
		case 'paid':
			return 'success';
		case 'pending':
			return 'warning';
		case 'failed':
			return 'destructive';
		default:
			return 'neutral';
	}
}

/** Whether an invoice can be paid again: its payment failed or expired (employer-10). */
export function canPayAgain(inv: Pick<InvoiceDetail, 'status'>): boolean {
	return inv.status === 'failed' || inv.status === 'void';
}

/**
 * The offered plan a failed subscription invoice was for. The invoice names its plan only by
 * name (`InvoiceSubscriptionRef`); a plan no longer offered under that name has no retry.
 */
export function retryPlan(inv: InvoiceDetail, plans: Plan[]): Plan | null {
	if (inv.purpose !== 'subscription' || !inv.subscription) return null;
	const name = inv.subscription.plan_name;
	return plans.find((p) => p.name === name) ?? null;
}
