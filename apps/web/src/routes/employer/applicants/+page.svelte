<script lang="ts">
	import { resolve } from '$app/paths';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	// Applicants belong to one job: the pipeline opens from the job list (FR-336).
</script>

<svelte:head>
	<title>{m.apps_applicants_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-4">
	<PageHeader title={m.apps_applicants_title()} />
	<Empty title={m.apps_choose_job_title()} description={m.apps_choose_job_body()}>
		{#snippet action()}
			<a href={resolve(localized('/employer/jobs'))} class={buttonVariants()}>{m.jobs_nav()}</a>
		{/snippet}
	</Empty>
</div>
