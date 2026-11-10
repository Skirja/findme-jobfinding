<script lang="ts">
	import { resolve } from '$app/paths';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import Pager from '#lib/features/billing/Pager.svelte';
	import { placeLabel, salaryRange } from '#lib/features/job-search/format.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate, statusLabel } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { createSavedJobsQuery } from './queries';
	import SavedTabs from './SavedTabs.svelte';
	import SaveJobButton from './SaveJobButton.svelte';

	/** The seeker's saved jobs (FR-353): newest save first, paged, with each job's status. */
	let page = $state(1);
	const saved = createSavedJobsQuery(() => page);
	const locale = getLocale();
	const totalPages = $derived(saved.data?.meta.total_pages ?? 0);

	$effect(() => {
		if (totalPages > 0 && page > totalPages) page = totalPages;
	});
</script>

<svelte:head>
	<title>{m.saved_jobs_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.saved_jobs_title()}</h1>
		<p class="text-muted-foreground">{m.saved_jobs_subtitle()}</p>
	</div>
	<SavedTabs current="jobs" />

	{#if saved.isPending}
		<Loading rows={4} />
	{:else if saved.isError}
		<ErrorState error={saved.error} retry={() => saved.refetch()} />
	{:else if saved.data.items.length === 0}
		<Empty title={m.saved_jobs_empty_title()} description={m.saved_jobs_empty_body()}>
			{#snippet action()}
				<a href={resolve(localized('/jobs'))} class={buttonVariants()}>{m.apps_find_jobs()}</a>
			{/snippet}
		</Empty>
	{:else}
		<ul
			class={['flex flex-col divide-y rounded-xl border', saved.isPlaceholderData && 'opacity-60']}
			aria-label={m.saved_jobs_title()}
			data-testid="saved-jobs"
		>
			{#each saved.data.items as job (job.id)}
				{@const salary = salaryRange(job.salary_min, job.salary_max, job.currency, locale)}
				{@const place = placeLabel(job.location_city, job.location_province, job.is_remote)}
				<li
					class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:gap-4"
					data-testid="saved-job"
				>
					<OrgLogo url={job.organization.logo_url} name={job.organization.name} />
					<div class="flex min-w-0 flex-1 flex-col gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<a
								class="font-semibold break-words hover:underline"
								href={resolve(localized(`/jobs/${job.slug}`))}>{job.title}</a
							>
							{#if job.status !== 'active'}
								<Badge variant="secondary" data-testid="saved-job-status"
									>{statusLabel(job.status)}</Badge
								>
							{/if}
						</div>
						<p class="text-sm text-muted-foreground">
							{job.organization.name}{#if place}&nbsp;· {place}{/if}{#if salary}&nbsp;· {salary}{/if}
						</p>
						<p class="text-xs text-muted-foreground">
							{m.saved_saved_on({ date: formatLocalDate(job.saved_at, locale) })}
						</p>
					</div>
					<div class="self-start sm:self-center">
						<SaveJobButton jobId={job.id} title={job.title} saved />
					</div>
				</li>
			{/each}
		</ul>
		<Pager bind:page total={totalPages} />
	{/if}
</div>
