<script lang="ts">
	import { tick } from 'svelte';
	import { toast } from 'svelte-sonner';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { billingErrorMessage, formatDate } from './format';
	import { cancelImpact, featureLabel } from './impact';
	import { createCancelSubscription } from './queries';
	import type { Subscription } from './types';

	/**
	 * Cancelling the live subscription (FR-511, employer-11) says exactly what is lost and from
	 * when: the plan ends today instead of its last valid day, without a refund; its premium
	 * features and unused post quota go (a trial cannot be started again); bought post credits
	 * stay. Focus starts on "Tetap berlangganan"; a refusal keeps the dialog open and brings focus
	 * back there. A cancel ends the plan, which removes this dialog and its trigger from the
	 * current plan card: focus then moves to that card's heading (`#billing-current`).
	 */
	let { subscription }: { subscription: Subscription } = $props();

	const cancel = createCancelSubscription();
	const locale = $derived(getLocale());
	const impact = $derived(cancelImpact(subscription));
	let open = $state(false);
	// Every opening starts without the last failure.
	let failure: string | null = $derived.by(() => {
		void open;
		return null;
	});
	let keepButton = $state<HTMLButtonElement | null>(null);
	let trigger = $state<HTMLButtonElement | null>(null);
	// Its own flag: the mutation's clears only after the rejection reached this handler.
	let pending = $state(false);

	async function confirm() {
		failure = null;
		pending = true;
		try {
			await cancel.mutateAsync();
			pending = false;
			open = false;
			toast.success(m.billing_cancel_done());
			await tick();
			if (!trigger?.isConnected) focusAndReveal(() => document.getElementById('billing-current'));
		} catch (err) {
			pending = false;
			failure = billingErrorMessage(err);
			// Both buttons were disabled while it ran, so focus fell to the body.
			await tick();
			keepButton?.focus();
		}
	}
</script>

<Dialog.Root bind:open>
	<Dialog.Trigger>
		{#snippet child({ props })}
			<Button {...props} bind:ref={trigger} variant="outline">{m.billing_cancel()}</Button>
		{/snippet}
	</Dialog.Trigger>
	<Dialog.Content
		showCloseButton={false}
		class="max-h-[90dvh] overflow-y-auto rounded-shape-xl"
		interactOutsideBehavior={pending ? 'ignore' : 'close'}
		escapeKeydownBehavior={pending ? 'ignore' : 'close'}
		onOpenAutoFocus={(e) => {
			// Never start on the action: a stray Enter must not cancel the plan.
			e.preventDefault();
			keepButton?.focus();
		}}
	>
		<Dialog.Header>
			<Dialog.Title class="text-headline-sm">{m.billing_cancel_title()}</Dialog.Title>
			<Dialog.Description class="text-body-md text-on-surface-variant">
				{impact.lastDay
					? m.billing_cancel_when({
							plan: subscription.plan.name,
							date: formatDate(impact.lastDay, locale)
						})
					: m.billing_cancel_when_open({ plan: subscription.plan.name })}
			</Dialog.Description>
		</Dialog.Header>

		<section class="flex flex-col gap-2" aria-labelledby="cancel-lost">
			<h3 id="cancel-lost" class="text-title-sm text-on-surface">
				{m.billing_cancel_lost_title()}
			</h3>
			<ul class="flex flex-col gap-1 pl-5 text-body-md text-on-surface">
				{#each impact.lost as f (f)}
					<li class="list-disc">{featureLabel(f)}</li>
				{/each}
				{#if impact.postsLeft > 0}
					<li class="list-disc">{m.billing_cancel_lost_posts({ count: impact.postsLeft })}</li>
				{/if}
				{#if impact.trial}
					<li class="list-disc">{m.billing_cancel_lost_trial()}</li>
				{/if}
			</ul>
			<p class="text-body-md text-on-surface-variant">{m.billing_cancel_kept()}</p>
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
				bind:ref={keepButton}
				disabled={pending}
				onclick={() => (open = false)}
			>
				{m.billing_cancel_keep()}
			</Button>
			<Button variant="destructive" disabled={pending} onclick={confirm}>
				{pending ? m.billing_working() : m.billing_cancel_confirm()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>
