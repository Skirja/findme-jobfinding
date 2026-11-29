<script lang="ts">
	import type { Snippet } from 'svelte';
	import CheckIcon from '@lucide/svelte/icons/check';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import { formatIDR, planFeatures } from './format';
	import type { Plan } from './types';

	/**
	 * The plan cards of the pricing page and the billing dashboard (FR-501). `actions` renders the
	 * buttons of one plan; the pricing page passes none.
	 */
	let {
		plans,
		currentSlug = null,
		actions
	}: { plans: Plan[]; currentSlug?: string | null; actions?: Snippet<[Plan]> } = $props();

	const locale = $derived(getLocale());
</script>

<ul class="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
	{#each plans as plan (plan.id)}
		<li>
			<Card.Root class="flex h-full flex-col">
				<Card.Header>
					<div class="flex items-center justify-between gap-2">
						<Card.Title><h3 class="text-title-md">{plan.name}</h3></Card.Title>
						{#if plan.slug === currentSlug}
							<Badge variant="secondary">{m.billing_plan_current()}</Badge>
						{/if}
					</div>
					<p class="text-2xl font-extrabold tracking-tight">
						{formatIDR(plan.price_idr, locale)}
						<span class="text-sm font-normal text-muted-foreground">
							{m.billing_plan_period({ days: plan.duration_days })}
						</span>
					</p>
				</Card.Header>
				<Card.Content class="flex-1">
					<ul class="flex flex-col gap-2 text-sm">
						{#each planFeatures(plan) as feature (feature)}
							<li class="flex items-start gap-2">
								<CheckIcon class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
								<span>{feature}</span>
							</li>
						{/each}
					</ul>
				</Card.Content>
				{#if actions}
					<Card.Footer class="flex flex-wrap gap-2 not-has-[*]:hidden"
						>{@render actions(plan)}</Card.Footer
					>
				{/if}
			</Card.Root>
		</li>
	{/each}
</ul>
