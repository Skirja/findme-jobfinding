<script lang="ts">
	import Meta from '#lib/components/seo/Meta.svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import { m } from '#lib/paraglide/messages.js';

	// Static copy only. Plan cards with live prices are loaded client-side in slice S5.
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
