<script lang="ts">
	import { resolve } from '$app/paths';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import RecommendationsWidget from '#lib/features/recommendations/RecommendationsWidget.svelte';
	import InvitationsWidget from '#lib/features/talent/InvitationsWidget.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.area_seeker_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<h1 class="text-3xl font-extrabold tracking-tight">{m.area_seeker_title()}</h1>
	<div class="flex flex-wrap gap-2">
		<a href={resolve(localized('/seeker/applications'))} class={buttonVariants()}>
			{m.apps_nav_my()}
		</a>
		<a href={resolve(localized('/seeker/saved'))} class={buttonVariants({ variant: 'outline' })}>
			{m.saved_nav_jobs()}
		</a>
		<a
			href={resolve(localized('/seeker/saved/searches'))}
			class={buttonVariants({ variant: 'outline' })}
		>
			{m.saved_nav_searches()}
		</a>
		<a
			href={resolve(localized('/seeker/recommendations'))}
			class={buttonVariants({ variant: 'outline' })}
		>
			{m.rec_nav()}
		</a>
		<a
			href={resolve(localized('/seeker/assessments'))}
			class={buttonVariants({ variant: 'outline' })}
		>
			{m.assess_nav()}
		</a>
		<a
			href={resolve(localized('/seeker/ai/resume'))}
			class={buttonVariants({ variant: 'outline' })}
		>
			{m.ai_nav_resume()}
		</a>
		<a
			href={resolve(localized('/seeker/ai/career'))}
			class={buttonVariants({ variant: 'outline' })}
		>
			{m.ai_nav_career()}
		</a>
		<a href={resolve(localized('/jobs'))} class={buttonVariants({ variant: 'outline' })}>
			{m.apps_find_jobs()}
		</a>
	</div>
	<InvitationsWidget />
	<RecommendationsWidget />
</div>
