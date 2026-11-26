<script lang="ts">
	import ArrowRightIcon from '@lucide/svelte/icons/arrow-right';
	import { resolve } from '$app/paths';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import PlanCards from '#lib/features/billing/PlanCards.svelte';
	import { formatIDR } from '#lib/features/billing/format.js';
	import { createPlansQuery, createPricingQuery } from '#lib/features/billing/queries.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';
	import PlanComparison from './PlanComparison.svelte';

	// The page is prerendered with the static copy; the plan cards, the comparison table and
	// the credit price come from the API in the browser (FR-501, FR-519, UI-09): no price is
	// written into the page. Every sign-up link preselects the employer role (public-12).
	const plans = createPlansQuery();
	const pricing = createPricingQuery();
	const locale = $derived(getLocale());
	const registerHref = $derived(
		resolve(`${localized('/register')}?role=employer` as LocalizedPath)
	);

	const options = [
		{ title: m.pricing_subscription_title, body: m.pricing_subscription_body },
		{ title: m.pricing_credits_title, body: m.pricing_credits_body },
		{ title: m.pricing_trial_title, body: m.pricing_trial_body },
		{ title: m.pricing_campus_title, body: m.pricing_campus_body }
	];
</script>

<Meta title={m.pricing_meta_title()} description={m.pricing_meta_description()} path="/pricing" />

<div class="flex flex-col gap-10">
	<header class="flex max-w-3xl flex-col gap-3">
		<h1 class="text-display-sm text-pretty text-on-surface">{m.pricing_title()}</h1>
		<p class="text-body-lg text-on-surface-variant">{m.pricing_lead()}</p>
	</header>

	<section class="flex flex-col gap-4" aria-labelledby="pricing-plans">
		<h2 id="pricing-plans" class="text-headline-sm text-on-surface">
			{m.pricing_plans_title()}
		</h2>
		<!-- Reserves the height of the cards while they load, so nothing below moves (CLS). -->
		<div class="min-h-72">
			{#if plans.isError}
				<ErrorState error={plans.error} retry={() => plans.refetch()} />
			{:else if plans.data && plans.data.length === 0}
				<p class="text-on-surface-variant">{m.billing_plans_empty()}</p>
			{:else if plans.data}
				<PlanCards plans={plans.data}>
					{#snippet actions(plan)}
						<a href={registerHref} class={buttonVariants({ variant: 'default' }) + ' w-full'}>
							{m.pricing_plan_cta({ name: plan.name })}
						</a>
					{/snippet}
				</PlanCards>
			{:else}
				<Loading rows={3} />
			{/if}
		</div>
		{#if pricing.data}
			<p class="text-body-md">
				{m.pricing_credit_price({ price: formatIDR(pricing.data.unit_price_idr, locale) })}
			</p>
		{/if}
	</section>

	{#if plans.data && plans.data.length > 0}
		<section class="flex flex-col gap-4" aria-labelledby="pricing-compare">
			<h2 id="pricing-compare" class="text-headline-sm text-on-surface">
				{m.pricing_compare_title()}
			</h2>
			<p class="text-body-sm text-on-surface-variant sm:hidden">{m.pricing_compare_scroll()}</p>
			<PlanComparison plans={plans.data} />
		</section>
	{/if}

	<ul class="grid gap-4 sm:grid-cols-2">
		{#each options as option (option.title)}
			<li>
				<Card.Root class="h-full">
					<Card.Header>
						<Card.Title><h2>{option.title()}</h2></Card.Title>
						<Card.Description>{option.body()}</Card.Description>
					</Card.Header>
				</Card.Root>
			</li>
		{/each}
	</ul>

	<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
		<p class="text-body-sm text-on-surface-variant">{m.pricing_payment_note()}</p>
		<a href={registerHref} class={buttonVariants({ size: 'lg' }) + ' self-start'}>
			{m.pricing_cta()}
			<ArrowRightIcon aria-hidden="true" />
		</a>
	</div>
</div>
