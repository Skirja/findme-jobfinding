<script lang="ts">
	import { resolve } from '$app/paths';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import PlanCards from '#lib/features/billing/PlanCards.svelte';
	import { formatIDR } from '#lib/features/billing/format.js';
	import { createPlansQuery, createPricingQuery } from '#lib/features/billing/queries.js';
	import { localized } from '#lib/nav.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { m } from '#lib/paraglide/messages.js';

	// The page is prerendered with the static copy; plan cards and the credit price are loaded
	// in the browser (FR-501, FR-519).
	const plans = createPlansQuery();
	const pricing = createPricingQuery();
	const locale = $derived(getLocale());

	const options = [
		{ title: m.pricing_subscription_title, body: m.pricing_subscription_body },
		{ title: m.pricing_credits_title, body: m.pricing_credits_body },
		{ title: m.pricing_trial_title, body: m.pricing_trial_body },
		{ title: m.pricing_campus_title, body: m.pricing_campus_body }
	];
</script>

<Meta title={m.pricing_meta_title()} description={m.pricing_meta_description()} path="/pricing" />

<div class="flex flex-col gap-8">
	<header class="flex max-w-3xl flex-col gap-3">
		<h1 class="text-4xl font-extrabold tracking-tight">{m.pricing_title()}</h1>
		<p class="text-lg text-muted-foreground">{m.pricing_lead()}</p>
	</header>

	<section class="flex flex-col gap-4" aria-labelledby="pricing-plans">
		<h2 id="pricing-plans" class="text-2xl font-bold">{m.pricing_plans_title()}</h2>
		{#if plans.isError}
			<ErrorState error={plans.error} retry={() => plans.refetch()} />
		{:else if plans.data && plans.data.length === 0}
			<p class="text-muted-foreground">{m.billing_plans_empty()}</p>
		{:else if plans.data}
			<PlanCards plans={plans.data} />
		{:else}
			<Loading rows={3} />
		{/if}
		{#if pricing.data}
			<p class="text-sm">
				{m.pricing_credit_price({ price: formatIDR(pricing.data.unit_price_idr, locale) })}
			</p>
		{/if}
		<a
			href={resolve(localized('/register'))}
			class={buttonVariants({ variant: 'default' }) + ' self-start'}
		>
			{m.pricing_cta()}
		</a>
	</section>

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
	<p class="text-sm text-muted-foreground">{m.pricing_payment_note()}</p>
</div>
