<script lang="ts">
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { Progress } from '#lib/components/ui/progress/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import CancelSubscriptionDialog from './CancelSubscriptionDialog.svelte';
	import { formatDate, lastValidDay, subscriptionStatusLabel } from './format';
	import type { Subscription } from './types';

	/**
	 * The current plan with its post usage (FR-508, FR-518) and, for billing managers, the
	 * cancellation (FR-511). Null means the organization never subscribed.
	 */
	let { subscription, canManage }: { subscription: Subscription | null; canManage: boolean } =
		$props();

	const locale = $derived(getLocale());
	const live = $derived(
		subscription !== null && (subscription.status === 'active' || subscription.status === 'trial')
	);
	const unlimited = $derived(subscription?.plan.slug === 'campus-partnership');
</script>

<Card.Root>
	<Card.Header>
		<Card.Title
			><h2 id="billing-current" class="text-title-lg text-on-surface">
				{m.billing_current_title()}
			</h2></Card.Title
		>
		{#if !subscription}
			<Card.Description>{m.billing_current_none()}</Card.Description>
		{/if}
	</Card.Header>
	{#if subscription}
		{@const s = subscription}
		<Card.Content class="flex flex-col gap-4">
			<div class="flex flex-wrap items-center gap-2">
				<p class="text-title-md text-on-surface">{s.plan.name}</p>
				<Badge variant={live ? 'success' : 'neutral'}>{subscriptionStatusLabel(s.status)}</Badge>
			</div>
			{#if live}
				<dl class="grid gap-3 text-body-md sm:grid-cols-2">
					<div>
						<dt class="text-on-surface-variant">{m.billing_current_start()}</dt>
						<dd>{formatDate(s.start_date, locale)}</dd>
					</div>
					<div>
						<dt class="text-on-surface-variant">{m.billing_current_end()}</dt>
						<dd>
							{s.end_date
								? formatDate(lastValidDay(s.end_date), locale)
								: m.billing_current_no_end()}
						</dd>
					</div>
				</dl>
			{/if}
			{#if live && unlimited}
				<p class="text-body-md">{m.billing_usage_unlimited({ used: s.posts_used })}</p>
			{:else if live}
				<div class="flex flex-col gap-2">
					<div class="flex justify-between text-body-md">
						<span>{m.billing_usage_label()}</span>
						<span class="font-medium tabular-nums">
							{m.billing_usage_value({ used: s.posts_used, limit: s.posts_limit })}
						</span>
					</div>
					<Progress
						value={s.posts_used}
						max={Math.max(s.posts_limit, 1)}
						aria-label={m.billing_usage_label()}
					/>
					<p class="text-body-sm text-on-surface-variant">
						{m.billing_usage_remaining({ count: s.posts_remaining })}
					</p>
				</div>
			{/if}
			{#if !live}
				<p
					class="rounded-shape-md border border-outline-variant bg-surface-container px-4 py-3 text-body-md"
				>
					{m.billing_current_ended_note()}
				</p>
			{/if}
		</Card.Content>
		{#if live && canManage && !unlimited}
			<Card.Footer>
				<CancelSubscriptionDialog subscription={s} />
			</Card.Footer>
		{/if}
	{/if}
</Card.Root>
