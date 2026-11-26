import { openCheckout } from './checkout';
import { safeCheckoutUrl } from './format';
import type { Plan, PostPurchaseCheckout, SubscribeResult } from './types';

type Mutation<V, R> = { mutateAsync(v: V): Promise<R> };

/** A checkout URL the server answered that the browser may not follow. */
export class UnsafeCheckoutError extends Error {
	constructor() {
		super('unsafe checkout url');
	}
}

function follow(raw: string) {
	const url = safeCheckoutUrl(raw);
	if (!url) throw new UnsafeCheckoutError();
	openCheckout(url);
}

/**
 * Subscribing to a plan, then the provider checkout (FR-502, FR-503). One `Idempotency-Key` per
 * intent, reused while the same plan is retried (API §8.3); a new plan gets a new key. A refusal
 * rejects with the API error, so the caller shows `billingErrorMessage`.
 */
export function subscribeFlow(
	subscribe: Mutation<{ planId: string; key: string }, SubscribeResult>
) {
	let intent: { planId: string; key: string } | null = null;
	return async (plan: Plan) => {
		if (intent?.planId !== plan.id) intent = { planId: plan.id, key: crypto.randomUUID() };
		const result = await subscribe.mutateAsync(intent);
		intent = null;
		follow(result.checkout_url);
	};
}

/** Buying post credits, then the provider checkout (FR-520), with the same key rule. */
export function purchaseFlow(
	purchase: Mutation<{ quantity: number; key: string }, PostPurchaseCheckout>
) {
	let intent: { quantity: number; key: string } | null = null;
	return async (quantity: number) => {
		if (intent?.quantity !== quantity) intent = { quantity, key: crypto.randomUUID() };
		const result = await purchase.mutateAsync(intent);
		intent = null;
		follow(result.checkout_url);
	};
}
