<script lang="ts">
	import { resolve } from '$app/paths';
	import { Empty } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	// Applicants belong to one job: the pipeline opens from the job list (FR-336).
</script>

<svelte:head>
	<title>{m.apps_applicants_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<h1 class="text-3xl font-extrabold tracking-tight">{m.apps_applicants_title()}</h1>
	<Empty title={m.apps_choose_job_title()} description={m.apps_choose_job_body()}>
		{#snippet action()}
			<a href={resolve(localized('/employer/jobs'))} class={buttonVariants()}>{m.jobs_nav()}</a>
		{/snippet}
	</Empty>
</div>
