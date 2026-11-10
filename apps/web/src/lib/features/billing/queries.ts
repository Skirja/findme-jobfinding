import { createMutation, createQuery, useQueryClient } from '@tanstack/svelte-query';
import { api } from '#lib/api/index.js';
import type {
	InvoiceDetail,
	InvoicePage,
	Plan,
	PostCreditPricing,
	PostPurchaseCheckout,
	PurchasePage,
	SubscribeResult,
	Subscription,
	TrialResult
} from './types';

export const billingKeys = {
	all: ['billing'] as const,
	plans: ['billing', 'plans'] as const,
	pricing: ['billing', 'pricing'] as const,
	subscription: ['billing', 'subscription'] as const,
	invoices: (page: number) => ['billing', 'invoices', page] as const,
	invoice: (id: string) => ['billing', 'invoice', id] as const,
	purchases: (page: number) => ['billing', 'purchases', page] as const
};

/** Page size of the invoice and purchase lists. */
export const PER_PAGE = 10;

/**
 * The result page polls a pending invoice every 2 s for at most 2 minutes: the payment is
 * confirmed by the provider webhook, asynchronously (API §8.3).
 */
export const RESULT_POLL_MS = 2_000;
export const RESULT_POLL_LIMIT_MS = 120_000;

function data<T>(res: { data?: { data: T } }): T {
	if (!res.data) throw new Error('empty payment response');
	return res.data.data;
}

/** `GET /payment/plans`, public (FR-501). */
export function createPlansQuery() {
	return createQuery(() => ({
		queryKey: billingKeys.plans,
		queryFn: async (): Promise<Plan[]> => data(await api.GET('/payment/plans'))
	}));
}

/** `GET /payment/post-credits/pricing`, public (FR-519). */
export function createPricingQuery() {
	return createQuery(() => ({
		queryKey: billingKeys.pricing,
		queryFn: async (): Promise<PostCreditPricing> =>
			data(await api.GET('/payment/post-credits/pricing'))
	}));
}

/** The current subscription (null when there never was one) and the trial availability. */
export interface CurrentSubscription {
	subscription: Subscription | null;
	trialAvailable: boolean;
}

/** `GET /payment/subscription` (FR-508, FR-513, FR-518). */
export function createSubscriptionQuery() {
	return createQuery(() => ({
		queryKey: billingKeys.subscription,
		queryFn: async (): Promise<CurrentSubscription> => {
			const res = await api.GET('/payment/subscription');
			if (!res.data) throw new Error('empty payment response');
			return { subscription: res.data.data ?? null, trialAvailable: res.data.meta.trial_available };
		},
		refetchOnWindowFocus: true
	}));
}

/** `GET /payment/invoices` (FR-509). */
export function createInvoicesQuery(page: () => number) {
	return createQuery(() => {
		const p = page();
		return {
			queryKey: billingKeys.invoices(p),
			queryFn: async (): Promise<InvoicePage> => {
				const res = await api.GET('/payment/invoices', {
					params: { query: { page: p, per_page: PER_PAGE } }
				});
				if (!res.data) throw new Error('empty payment response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: InvoicePage | undefined) => prev
		};
	});
}

/** `GET /payment/post-purchases` (FR-519, FR-521). */
export function createPurchasesQuery(page: () => number) {
	return createQuery(() => {
		const p = page();
		return {
			queryKey: billingKeys.purchases(p),
			queryFn: async (): Promise<PurchasePage> => {
				const res = await api.GET('/payment/post-purchases', {
					params: { query: { page: p, per_page: PER_PAGE } }
				});
				if (!res.data) throw new Error('empty payment response');
				return { items: res.data.data, meta: res.data.meta };
			},
			placeholderData: (prev: PurchasePage | undefined) => prev
		};
	});
}

/**
 * `GET /payment/invoices/{id}` (FR-510). With `poll`, a pending invoice is refetched every
 * 2 s until it settles or the 2-minute limit of `since` passes.
 */
export function createInvoiceQuery(id: () => string, poll?: () => { since: number }) {
	return createQuery(() => {
		const invoiceId = id();
		const p = poll?.();
		return {
			queryKey: billingKeys.invoice(invoiceId),
			queryFn: async (): Promise<InvoiceDetail> =>
				data(
					await api.GET('/payment/invoices/{invoice_id}', {
						params: { path: { invoice_id: invoiceId } }
					})
				),
			enabled: invoiceId !== '',
			refetchInterval: (q: { state: { data?: InvoiceDetail } }) =>
				p && q.state.data?.status === 'pending' && Date.now() - p.since < RESULT_POLL_LIMIT_MS
					? RESULT_POLL_MS
					: false
		};
	});
}

/** Every billing change refreshes the whole billing cache. */
function billingMutation<V, R>(fn: (v: V) => Promise<R>) {
	const client = useQueryClient();
	return createMutation(() => ({
		mutationFn: fn,
		onSettled: () => client.invalidateQueries({ queryKey: billingKeys.all })
	}));
}

/** `POST /payment/subscribe` with an `Idempotency-Key` (FR-502, FR-503). */
export function createSubscribe() {
	return billingMutation(async (v: { planId: string; key: string }): Promise<SubscribeResult> =>
		data(
			await api.POST('/payment/subscribe', {
				params: { header: { 'Idempotency-Key': v.key } },
				body: { plan_id: v.planId }
			})
		)
	);
}

/** `POST /payment/trial` (FR-512, FR-513). */
export function createStartTrial() {
	return billingMutation(async (planId: string): Promise<TrialResult> =>
		data(await api.POST('/payment/trial', { body: { plan_id: planId } }))
	);
}

/** `POST /payment/subscription/cancel` (FR-511). */
export function createCancelSubscription() {
	return billingMutation(async (): Promise<Subscription> =>
		data(await api.POST('/payment/subscription/cancel'))
	);
}

/** `POST /payment/post-purchases` with an `Idempotency-Key` (FR-520). */
export function createPurchaseCredits() {
	return billingMutation(
		async (v: { quantity: number; key: string }): Promise<PostPurchaseCheckout> =>
			data(
				await api.POST('/payment/post-purchases', {
					params: { header: { 'Idempotency-Key': v.key } },
					body: { quantity: v.quantity }
				})
			)
	);
}
