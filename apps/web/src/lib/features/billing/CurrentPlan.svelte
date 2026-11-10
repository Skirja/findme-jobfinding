<script lang="ts">
	import { toast } from 'svelte-sonner';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { billingErrorMessage, formatDate, lastValidDay, subscriptionStatusLabel } from './format';
	import { createCancelSubscription } from './queries';
	import type { Subscription } from './types';

	/**
	 * The current plan with its post usage (FR-508, FR-518) and, for billing managers, the
	 * cancellation (FR-511). Null means the organization never subscribed.
	 */
	let { subscription, canManage }: { subscription: Subscription | null; canManage: boolean } =
		$props();

	const cancel = createCancelSubscription();
	const locale = $derived(getLocale());
	let confirming = $state(false);
	let error = $state<string | null>(null);

	const live = $derived(
		subscription !== null && (subscription.status === 'active' || subscription.status === 'trial')
	);
	const unlimited = $derived(subscription?.plan.slug === 'campus-partnership');

	async function confirmCancel() {
		error = null;
		try {
			await cancel.mutateAsync();
			confirming = false;
			toast.success(m.billing_cancel_done());
		} catch (err) {
			error = billingErrorMessage(err);
		}
	}
</script>

<Card.Root>
	<Card.Header>
		<Card.Title><h2 class="text-xl font-bold">{m.billing_current_title()}</h2></Card.Title>
		{#if !subscription}
			<Card.Description>{m.billing_current_none()}</Card.Description>
		{/if}
	</Card.Header>
	{#if subscription}
		{@const s = subscription}
		<Card.Content class="flex flex-col gap-4">
			<div class="flex flex-wrap items-center gap-2">
				<p class="text-lg font-semibold">{s.plan.name}</p>
				<Badge variant={live ? 'default' : 'secondary'}>{subscriptionStatusLabel(s.status)}</Badge>
			</div>
			{#if live}
				<dl class="grid gap-3 text-sm sm:grid-cols-2">
					<div>
						<dt class="text-muted-foreground">{m.billing_current_start()}</dt>
						<dd>{formatDate(s.start_date, locale)}</dd>
					</div>
					<div>
						<dt class="text-muted-foreground">{m.billing_current_end()}</dt>
						<dd>
							{s.end_date
								? formatDate(lastValidDay(s.end_date), locale)
								: m.billing_current_no_end()}
						</dd>
					</div>
				</dl>
			{/if}
			{#if live && unlimited}
				<p class="text-sm">{m.billing_usage_unlimited({ used: s.posts_used })}</p>
			{:else if live}
				<div class="flex flex-col gap-2">
					<div class="flex justify-between text-sm">
						<span>{m.billing_usage_label()}</span>
						<span class="font-medium">
							{m.billing_usage_value({ used: s.posts_used, limit: s.posts_limit })}
						</span>
					</div>
					<Progress
						value={s.posts_used}
						max={Math.max(s.posts_limit, 1)}
						aria-label={m.billing_usage_label()}
					/>
					<p class="text-xs text-muted-foreground">
						{m.billing_usage_remaining({ count: s.posts_remaining })}
					</p>
				</div>
			{/if}
			{#if !live}
				<p class="rounded-lg border bg-muted/50 px-4 py-3 text-sm">
					{m.billing_current_ended_note()}
				</p>
			{/if}
		</Card.Content>
		{#if live && canManage && !unlimited}
			<Card.Footer>
				<Dialog.Root bind:open={confirming}>
					<Dialog.Trigger>
						{#snippet child({ props })}
							<Button {...props} variant="outline">{m.billing_cancel()}</Button>
						{/snippet}
					</Dialog.Trigger>
					<Dialog.Content>
						<Dialog.Header>
							<Dialog.Title>{m.billing_cancel_title()}</Dialog.Title>
							<Dialog.Description>{m.billing_cancel_body()}</Dialog.Description>
						</Dialog.Header>
						<FormAlert message={error} />
						<Dialog.Footer>
							<Button variant="outline" onclick={() => (confirming = false)}>
								{m.billing_cancel_keep()}
							</Button>
							<Button variant="destructive" disabled={cancel.isPending} onclick={confirmCancel}>
								{cancel.isPending ? m.billing_working() : m.billing_cancel_confirm()}
							</Button>
						</Dialog.Footer>
					</Dialog.Content>
				</Dialog.Root>
			</Card.Footer>
		{/if}
	{/if}
</Card.Root>
