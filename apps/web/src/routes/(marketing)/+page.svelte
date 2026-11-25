<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import ListChecksIcon from '@lucide/svelte/icons/list-checks';
	import SparklesIcon from '@lucide/svelte/icons/sparkles';
	import AwardIcon from '@lucide/svelte/icons/award';
	import MessagesSquareIcon from '@lucide/svelte/icons/messages-square';
	import GraduationCapIcon from '@lucide/svelte/icons/graduation-cap';
	import { resolve } from '$app/paths';
	import Meta from '#lib/components/seo/Meta.svelte';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	const features = [
		{ icon: SearchIcon, title: m.home_feature_search_title, body: m.home_feature_search_body },
		{ icon: ListChecksIcon, title: m.home_feature_apply_title, body: m.home_feature_apply_body },
		{ icon: SparklesIcon, title: m.home_feature_ai_title, body: m.home_feature_ai_body },
		{ icon: AwardIcon, title: m.home_feature_badge_title, body: m.home_feature_badge_body },
		{ icon: MessagesSquareIcon, title: m.home_feature_chat_title, body: m.home_feature_chat_body },
		{
			icon: GraduationCapIcon,
			title: m.home_feature_campus_title,
			body: m.home_feature_campus_body
		}
	];

	const audiences = [
		{ title: m.home_audience_seeker_title, body: m.home_audience_seeker_body },
		{ title: m.home_audience_employer_title, body: m.home_audience_employer_body },
		{ title: m.home_audience_campus_title, body: m.home_audience_campus_body }
	];
</script>

<Meta title={m.home_meta_title()} description={m.home_meta_description()} path="/" />

<section class="flex flex-col items-start gap-6 py-8 sm:py-16">
	<h1 class="max-w-3xl text-4xl font-extrabold tracking-tight sm:text-5xl">
		{m.home_hero_title()}
	</h1>
	<p class="max-w-2xl text-lg text-muted-foreground">{m.home_hero_subtitle()}</p>
	<div class="flex flex-wrap gap-3">
		<a href={resolve(localized('/login'))} class={buttonVariants({ size: 'lg' })}>
			{m.home_hero_cta()}
		</a>
		<a
			href={resolve(localized('/pricing'))}
			class={buttonVariants({ size: 'lg', variant: 'outline' })}
		>
			{m.home_hero_secondary()}
		</a>
	</div>
</section>

<section aria-labelledby="features" class="py-8">
	<h2 id="features" class="mb-6 text-2xl font-bold">{m.home_features_title()}</h2>
	<ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
		{#each features as feature (feature.title)}
			<li>
				<Card.Root class="h-full">
					<Card.Header>
						<feature.icon class="size-8 text-primary" aria-hidden="true" />
						<Card.Title><h3>{feature.title()}</h3></Card.Title>
						<Card.Description>{feature.body()}</Card.Description>
					</Card.Header>
				</Card.Root>
			</li>
		{/each}
	</ul>
</section>

<section aria-labelledby="audiences" class="py-8">
	<h2 id="audiences" class="mb-6 text-2xl font-bold">{m.home_audience_title()}</h2>
	<ul class="grid gap-4 sm:grid-cols-3">
		{#each audiences as audience (audience.title)}
			<li class="rounded-xl border-l-4 border-tertiary bg-surface-container-low p-5">
				<h3 class="font-semibold">{audience.title()}</h3>
				<p class="mt-1 text-sm text-muted-foreground">{audience.body()}</p>
			</li>
		{/each}
	</ul>
</section>
