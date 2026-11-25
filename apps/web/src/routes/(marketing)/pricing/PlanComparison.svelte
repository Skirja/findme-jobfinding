<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import MinusIcon from '@lucide/svelte/icons/minus';
	import { formatIDR } from '#lib/features/billing/format.js';
	import type { Plan } from '#lib/features/billing/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';

	/**
	 * The feature comparison of the pricing page (UI-09): one column per plan, one row per
	 * limit or feature, all from `GET /payment/plans`. A narrow screen scrolls the table inside
	 * its own region, never the page.
	 */
	let { plans }: { plans: Plan[] } = $props();

	const locale = $derived(getLocale());

	// WCAG 2.1.1: the table scrolls sideways on a phone, so keyboard users must be able to
	// focus it to scroll (axe scrollable-region-focusable). Svelte's static check rejects a
	// tabindex on a non-interactive region, so it is set at runtime (ADR-0035 §9).
	const focusable = (el: HTMLElement) => {
		el.tabIndex = 0;
	};

	type Flag = 'is_featured_allowed' | 'is_sponsored_allowed' | 'has_talent_pool' | 'has_analytics';
	const flags: { key: Flag; label: () => string }[] = [
		{ key: 'is_featured_allowed', label: m.pricing_compare_featured },
		{ key: 'is_sponsored_allowed', label: m.pricing_compare_sponsored },
		{ key: 'has_talent_pool', label: m.pricing_compare_talent_pool },
		{ key: 'has_analytics', label: m.pricing_compare_analytics }
	];
</script>

<!-- `relative`: the sr-only cell texts are absolutely positioned; without a positioned scroll
     container they escape its clipping and widen the page at 320px. -->
<div
	class="relative overflow-x-auto rounded-shape-lg border border-outline-variant"
	role="region"
	aria-labelledby="pricing-compare-caption"
	data-testid="plan-comparison"
	{@attach focusable}
>
	<table class="w-full min-w-[32rem] border-collapse text-left text-body-md">
		<caption id="pricing-compare-caption" class="sr-only">{m.pricing_compare_caption()}</caption>
		<thead class="bg-surface-container-low text-on-surface">
			<tr>
				<th scope="col" class="p-3 text-label-lg">{m.pricing_compare_feature()}</th>
				{#each plans as plan (plan.id)}
					<th scope="col" class="p-3 text-title-sm">{plan.name}</th>
				{/each}
			</tr>
		</thead>
		<tbody class="divide-y divide-outline-variant">
			<tr>
				<th scope="row" class="p-3 font-medium">{m.pricing_compare_price()}</th>
				{#each plans as plan (plan.id)}
					<td class="p-3 tabular-nums">{formatIDR(plan.price_idr, locale)}</td>
				{/each}
			</tr>
			<tr>
				<th scope="row" class="p-3 font-medium">{m.pricing_compare_period()}</th>
				{#each plans as plan (plan.id)}
					<td class="p-3 tabular-nums">{m.pricing_compare_days({ days: plan.duration_days })}</td>
				{/each}
			</tr>
			<tr>
				<th scope="row" class="p-3 font-medium">{m.pricing_compare_posts()}</th>
				{#each plans as plan (plan.id)}
					<td class="p-3 tabular-nums">{plan.post_limit}</td>
				{/each}
			</tr>
			{#each flags as flag (flag.key)}
				<tr>
					<th scope="row" class="p-3 font-medium">{flag.label()}</th>
					{#each plans as plan (plan.id)}
						<td class="p-3">
							{#if plan[flag.key]}
								<CheckIcon class="size-5 text-primary" aria-hidden="true" />
								<span class="sr-only">{m.pricing_compare_yes()}</span>
							{:else}
								<MinusIcon class="size-5 text-on-surface-variant" aria-hidden="true" />
								<span class="sr-only">{m.pricing_compare_no()}</span>
							{/if}
						</td>
					{/each}
				</tr>
			{/each}
		</tbody>
	</table>
</div>
