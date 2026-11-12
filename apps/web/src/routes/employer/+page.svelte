<script lang="ts">
	import { resolve } from '$app/paths';
	import { Empty } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import OrganizationPrompt from '#lib/features/organization/OrganizationPrompt.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.area_employer_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<h1 class="text-3xl font-extrabold tracking-tight">{m.area_employer_title()}</h1>
	<OrganizationPrompt area="employer" />
	<div class="flex flex-wrap gap-2">
		<a href={resolve(localized('/employer/jobs'))} class={buttonVariants()}>
			{m.jobs_nav()}
		</a>
		<a
			href={resolve(localized('/employer/analytics'))}
			class={buttonVariants({ variant: 'outline' })}
		>
			{m.analytics_nav()}
		</a>
		<a href={resolve(localized('/employer/talent'))} class={buttonVariants({ variant: 'outline' })}>
			{m.talent_nav()}
		</a>
	</div>
	<Empty description={m.area_empty_body()} />
</div>
