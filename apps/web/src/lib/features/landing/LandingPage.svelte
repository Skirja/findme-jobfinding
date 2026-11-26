<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import ListChecksIcon from '@lucide/svelte/icons/list-checks';
	import SparklesIcon from '@lucide/svelte/icons/sparkles';
	import AwardIcon from '@lucide/svelte/icons/award';
	import MessagesSquareIcon from '@lucide/svelte/icons/messages-square';
	import GraduationCapIcon from '@lucide/svelte/icons/graduation-cap';
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import AudienceCards from './AudienceCards.svelte';
	import FeaturedJobs from './FeaturedJobs.svelte';
	import HeroMosaic from './HeroMosaic.svelte';
	import HeroSearch from './HeroSearch.svelte';
	import HowItWorks from './HowItWorks.svelte';

	/**
	 * The landing page (UI-01, design §B.3). Everything above the featured jobs is static and
	 * prerendered; the hero text is the LCP element. Testimonials stay out until real content
	 * exists (owner decision F.4).
	 */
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
</script>

<div class="flex flex-col gap-16 sm:gap-20">
	<section
		class="grid items-center gap-8 md:grid-cols-[minmax(0,1fr)_minmax(0,18rem)] lg:grid-cols-[minmax(0,1fr)_minmax(0,24rem)]"
	>
		<div class="flex min-w-0 flex-col items-start gap-6">
			<h1 class="max-w-3xl text-display-hero text-balance">{m.home_hero_title()}</h1>
			<p class="max-w-2xl text-lg text-on-surface-variant">{m.home_hero_subtitle()}</p>
			<HeroSearch />
		</div>
		<HeroMosaic class="hidden md:block" />
	</section>

	<AudienceCards />

	<HowItWorks />

	<FeaturedJobs />

	<section aria-labelledby="home-features" class="flex flex-col gap-6">
		<h2 id="home-features" class="text-title-lg text-balance sm:text-headline-sm">
			{m.home_features_title()}
		</h2>
		<ul class="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
			{#each features as feature (feature.title)}
				<li class="flex flex-col gap-2 rounded-shape-lg bg-surface-container-low p-5">
					<feature.icon class="size-6 text-primary" aria-hidden="true" />
					<h3 class="text-title-md">{feature.title()}</h3>
					<p class="text-body-md text-on-surface-variant">{feature.body()}</p>
				</li>
			{/each}
		</ul>
	</section>

	<section
		aria-labelledby="home-cta"
		class="flex flex-col items-start gap-4 rounded-shape-xl bg-surface-container p-6 sm:p-10"
	>
		<h2 id="home-cta" class="text-headline-sm text-balance">{m.home_cta_title()}</h2>
		<p class="max-w-2xl text-body-lg text-on-surface-variant">{m.home_cta_body()}</p>
		<div class="flex flex-wrap gap-3">
			<a href={resolve(localized('/register'))} class={buttonVariants({ size: 'lg' })}>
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
</div>
