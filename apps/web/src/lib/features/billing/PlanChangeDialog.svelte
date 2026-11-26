<script lang="ts">
	import { tick } from 'svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { billingErrorMessage, formatDate, formatIDR } from './format';
	import { featureLabel, planChangeImpact } from './impact';
	import type { Plan, Subscription } from './types';

	/**
	 * The impact summary before a live plan is replaced (employer-11, API §8): the price and its
	 * difference to the current plan, what changes (post quota, premium features gained and
	 * lost) and when (the new plan starts once its payment is confirmed; the current one ends
	 * then, without a refund, and its unused quota goes). Confirming opens the checkout. Focus
	 * starts on "Batal" so a stray Enter never pays; a refused checkout keeps the dialog open.
	 */
	let {
		open = $bindable(false),
		current,
		plans,
		plan,
		onconfirm
	}: {
		open?: boolean;
		current: Subscription;
		/** The offered plans, for the current plan's price. */
		plans: Plan[];
		/** The plan to switch to. */
		plan: Plan;
		/** Starts the checkout; a rejection is shown in the dialog. */
		onconfirm: (plan: Plan) => Promise<unknown>;
	} = $props();

	const locale = $derived(getLocale());
	const impact = $derived(planChangeImpact(current, plans, plan));
	// Every opening starts clean: not pending, without the last failure.
	let pending = $derived.by(() => {
		void open;
		return false;
	});
	let failure: string | null = $derived.by(() => {
		void open;
		return null;
	});
	let cancelButton = $state<HTMLButtonElement | null>(null);

	async function confirm() {
		pending = true;
		failure = null;
		try {
			await onconfirm(plan);
		} catch (err) {
			failure = billingErrorMessage(err);
			pending = false;
			// Re-enabled on the next render: focus it then, not while it is still disabled.
			await tick();
			cancelButton?.focus();
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Content
		showCloseButton={false}
		class="max-h-[90dvh] overflow-y-auto rounded-shape-xl"
		interactOutsideBehavior={pending ? 'ignore' : 'close'}
		escapeKeydownBehavior={pending ? 'ignore' : 'close'}
		onOpenAutoFocus={(e) => {
			e.preventDefault();
			cancelButton?.focus();
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">
				{m.billing_change_title({ plan: plan.name })}
			</Dialog.Title>
			<Dialog.Description class="flex flex-col gap-1 text-body-md text-on-surface-variant">
				<span class="block text-title-md text-on-surface">
					{m.billing_change_price({
						price: formatIDR(plan.price_idr, locale),
						days: plan.duration_days
					})}
				</span>
				{#if impact.priceDiff !== null && impact.priceDiff > 0}
					<span class="block">
						{m.billing_change_diff_more({
							amount: formatIDR(impact.priceDiff, locale),
							plan: current.plan.name
						})}
					</span>
				{:else if impact.priceDiff !== null && impact.priceDiff < 0}
					<span class="block">
						{m.billing_change_diff_less({
							amount: formatIDR(-impact.priceDiff, locale),
							plan: current.plan.name
						})}
					</span>
				{:else if impact.priceDiff === 0}
					<span class="block">{m.billing_change_diff_same({ plan: current.plan.name })}</span>
				{:else if impact.trial}
					<span class="block">{m.billing_change_from_trial({ plan: current.plan.name })}</span>
				{/if}
			</Dialog.Description>
		</Dialog.Header>

		<section class="flex flex-col gap-2" aria-labelledby="plan-change-what">
			<h3 id="plan-change-what" class="text-title-sm text-on-surface">
				{m.billing_change_what()}
			</h3>
			<p class="text-body-md text-on-surface">
				{m.billing_change_posts({ before: impact.postsBefore, after: impact.postsAfter })}
			</p>
			{#if impact.gained.length > 0}
				<div class="flex flex-col gap-1">
					<p class="text-label-lg text-on-surface-variant">{m.billing_change_gained()}</p>
					<ul class="flex flex-col gap-1 pl-5 text-body-md text-on-surface">
						{#each impact.gained as f (f)}
							<li class="list-disc">{featureLabel(f)}</li>
						{/each}
					</ul>
				</div>
			{/if}
			{#if impact.lost.length > 0}
				<div class="flex flex-col gap-1">
					<p class="text-label-lg text-on-surface-variant">{m.billing_change_lost()}</p>
					<ul class="flex flex-col gap-1 pl-5 text-body-md text-on-surface">
						{#each impact.lost as f (f)}
							<li class="list-disc">{featureLabel(f)}</li>
						{/each}
					</ul>
				</div>
			{/if}
			{#if impact.gained.length === 0 && impact.lost.length === 0}
				<p class="text-body-md text-on-surface">{m.billing_change_same_features()}</p>
			{/if}
		</section>

		<section class="flex flex-col gap-2" aria-labelledby="plan-change-when">
			<h3 id="plan-change-when" class="text-title-sm text-on-surface">
				{m.billing_change_when()}
			</h3>
			<p class="text-body-md text-on-surface">
				{m.billing_change_when_next({ next: plan.name, days: plan.duration_days })}
				{impact.currentLastDay
					? m.billing_change_when_current({
							current: current.plan.name,
							date: formatDate(impact.currentLastDay, locale)
						})
					: m.billing_change_when_current_open({ current: current.plan.name })}
				{impact.postsLeft > 0
					? m.billing_change_when_posts({ count: impact.postsLeft, current: current.plan.name })
					: m.billing_change_when_no_posts({ current: current.plan.name })}
			</p>
		</section>

		{#if failure}
			<p
				role="alert"
				class="rounded-shape-sm bg-error-container px-3 py-2 text-body-md text-on-error-container"
			>
				{failure}
			</p>
		{/if}

		<Dialog.Footer>
			<Button
				variant="outline"
				bind:ref={cancelButton}
				disabled={pending}
				onclick={() => (open = false)}
			>
				{m.common_cancel()}
			</Button>
			<Button disabled={pending} onclick={confirm}>
				{pending ? m.billing_redirecting() : m.billing_change_confirm()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
