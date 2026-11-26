<script lang="ts">
	import { resolve } from '$app/paths';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { billingErrorMessage } from './format';
	import { retryPlan } from './impact';
	import { purchaseFlow, subscribeFlow } from './pay';
	import PlanChangeDialog from './PlanChangeDialog.svelte';
	import {
		createPlansQuery,
		createPurchaseCredits,
		createSubscribe,
		createSubscriptionQuery
	} from './queries';
	import type { InvoiceDetail } from './types';

	/**
	 * "Coba bayar lagi" for a failed or expired invoice (employer-10): the same credits are bought
	 * again, or the same plan subscribed to again, each as a new checkout with a new key. Paying
	 * again for another plan than the live one shows the plan change impact first; a plan no
	 * longer offered (or already the live one) sends to the plans instead.
	 */
	let { invoice, primary = false }: { invoice: InvoiceDetail; primary?: boolean } = $props();

	const plans = createPlansQuery();
	const subscription = createSubscriptionQuery();
	const subscribe = createSubscribe();
	const purchase = createPurchaseCredits();
	const paySubscription = subscribeFlow(subscribe);
	const payCredits = purchaseFlow(purchase);

	let busy = $state(false);
	let error = $state<string | null>(null);
	let changeOpen = $state(false);

	const credits = $derived(invoice.purpose === 'post_purchase' ? invoice.post_purchase : null);
	const plan = $derived(retryPlan(invoice, plans.data ?? []));
	const current = $derived(subscription.data?.subscription ?? null);
	const live = $derived(current?.status === 'active' || current?.status === 'trial');
	const isLivePlan = $derived(live && plan !== null && current?.plan.id === plan.id);
	/** Whether this page can start the payment itself. */
	const retryable = $derived(credits !== null || (plan !== null && !isLivePlan));
	const variant = $derived(primary ? 'default' : 'outline');

	async function retry() {
		error = null;
		if (!credits && plan && live && current) {
			changeOpen = true;
			return;
		}
		busy = true;
		try {
			if (credits) await payCredits(credits.quantity);
			else if (plan) await paySubscription(plan);
			return;
		} catch (err) {
			error = billingErrorMessage(err);
		}
		busy = false;
	}
</script>

{#if retryable}
	<div class="flex flex-col items-center gap-2">
		<Button {variant} disabled={busy} onclick={retry}>
			{busy ? m.billing_redirecting() : m.billing_retry_pay()}
		</Button>
		{#if error}
			<p role="alert" class="text-body-md text-destructive">{error}</p>
		{/if}
	</div>
	{#if plan && current && live}
		<PlanChangeDialog
			bind:open={changeOpen}
			{current}
			plans={plans.data ?? []}
			{plan}
			onconfirm={paySubscription}
		/>
	{/if}
{:else if !plans.isPending}
	<a
		href={resolve(localized('/employer/billing#billing-plans'))}
		class={buttonVariants({ variant })}
	>
		{m.billing_retry_choose()}
	</a>
{/if}
