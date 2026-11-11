<script lang="ts">
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { resolve } from '$app/paths';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { formatDate } from '#lib/features/billing/format.js';
	import { formatLocalDate } from './labels';
	import Pager from '#lib/features/billing/Pager.svelte';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import JobActions from './JobActions.svelte';
	import { employmentLabel, statusLabel, statusVariant } from './labels';
	import PublishDialog from './PublishDialog.svelte';
	import { createMyJobsQuery } from './queries';
	import type { JobArea, JobStatus, MyJobsMeta, MyJobsSort } from './types';

	/** My organization's jobs (FR-306): status tabs with counts, sort, paging and actions. */
	let { area = 'employer' }: { area?: JobArea } = $props();
	const org = createMyOrganizationQuery();
	let status = $state<JobStatus | null>(null);
	let sort = $state<MyJobsSort>('posted_at:desc');
	let page = $state(1);
	const jobs = createMyJobsQuery(() => ({ status, sort, page }));
	let publishing = $state<{ id: string; title: string } | null>(null);
	const locale = getLocale();

	const tabs: (JobStatus | null)[] = [null, 'draft', 'active', 'closed', 'expired'];
	// The counts do not depend on the filter, so the last known ones stay on the tabs while
	// another status or sort loads.
	let knownCounts: MyJobsMeta['status_counts'] | undefined;
	const counts = $derived.by(() => {
		const c = jobs.data?.meta.status_counts;
		if (c) knownCounts = c;
		return c ?? knownCounts;
	});
	const allCount = $derived(
		counts ? counts.draft + counts.active + counts.closed + counts.expired : 0
	);
	const totalPages = $derived(jobs.data?.meta.total_pages ?? 0);

	// A page past the end (after a delete) moves back to the last one.
	$effect(() => {
		if (totalPages > 0 && page > totalPages) page = totalPages;
	});

	function choose(s: JobStatus | null) {
		status = s;
		page = 1;
	}

	function tabLabel(s: JobStatus | null): string {
		return s === null ? m.jobs_tab_all() : statusLabel(s);
	}

	function tabCount(s: JobStatus | null): number {
		if (!counts) return 0;
		return s === null ? allCount : counts[s];
	}
</script>

<svelte:head>
	<title>{m.jobs_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-wrap items-end justify-between gap-3">
		<div class="flex flex-col gap-1">
			<h1 class="text-3xl font-extrabold tracking-tight">{m.jobs_title()}</h1>
			<p class="text-muted-foreground">{m.jobs_subtitle()}</p>
		</div>
		{#if org.isSuccess}
			<a href={resolve(localized(`/${area}/jobs/new`))} class={buttonVariants()}>
				<PlusIcon aria-hidden="true" />
				{m.jobs_new()}
			</a>
		{/if}
	</div>

	{#if org.isPending}
		<Loading rows={5} />
	{:else if org.isError && isNoOrganization(org.error)}
		<div class="flex flex-col items-start gap-3 rounded-xl border px-6 py-8">
			<p>{m.jobs_err_no_organization()}</p>
			<a
				href={resolve(localized(`/${area}/organization`))}
				class={buttonVariants({ variant: 'default' })}
			>
				{m.jobs_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
			<div
				class="flex gap-1 overflow-x-auto rounded-lg bg-muted p-1"
				role="group"
				aria-label={m.jobs_filter_status()}
			>
				{#each tabs as s (s ?? 'all')}
					<button
						type="button"
						class={[
							'shrink-0 rounded-md px-3 py-1.5 text-sm font-medium whitespace-nowrap',
							status === s ? 'bg-background shadow-sm' : 'text-muted-foreground'
						]}
						aria-pressed={status === s}
						onclick={() => choose(s)}
					>
						{tabLabel(s)}
						{#if counts}<span class="ml-1 text-xs text-muted-foreground">{tabCount(s)}</span>{/if}
					</button>
				{/each}
			</div>
			<label class="flex items-center gap-2 text-sm">
				<span class="shrink-0 text-muted-foreground">{m.jobs_sort()}</span>
				<select class={[selectClass, 'sm:w-52']} bind:value={sort} onchange={() => (page = 1)}>
					<option value="posted_at:desc">{m.jobs_sort_posted()}</option>
					<option value="application_count:desc">{m.jobs_sort_applications()}</option>
				</select>
			</label>
		</div>

		{#if jobs.isPending}
			<Loading rows={5} />
		{:else if jobs.isError}
			<ErrorState error={jobs.error} retry={() => jobs.refetch()} />
		{:else if jobs.data && jobs.data.items.length === 0}
			<Empty
				title={status === null ? m.jobs_empty_title() : m.jobs_empty_filtered()}
				description={status === null ? m.jobs_empty_body() : undefined}
			>
				{#snippet action()}
					{#if status === null}
						<a href={resolve(localized(`/${area}/jobs/new`))} class={buttonVariants()}>
							{m.jobs_new()}
						</a>
					{/if}
				{/snippet}
			</Empty>
		{:else if jobs.data}
			<ul class="flex flex-col divide-y rounded-xl border" aria-label={m.jobs_title()}>
				{#each jobs.data.items as j (j.id)}
					<li class="flex flex-col gap-2 p-4 sm:flex-row sm:items-center sm:gap-4">
						<div class="flex min-w-0 flex-1 flex-col gap-1">
							<div class="flex flex-wrap items-center gap-2">
								<a
									class="truncate font-semibold hover:underline"
									href={resolve(localized(`/${area}/jobs/${j.id}`))}>{j.title}</a
								>
								<Badge variant={statusVariant(j.status)}>{statusLabel(j.status)}</Badge>
								{#if j.is_featured}<Badge variant="outline">{m.jobs_badge_featured()}</Badge>{/if}
								{#if j.is_sponsored}<Badge variant="outline">{m.jobs_badge_sponsored()}</Badge>{/if}
							</div>
							<p class="text-sm text-muted-foreground">
								{employmentLabel(j.employment_type)} ·
								{j.is_remote ? m.jobs_remote() : (j.location_city ?? m.jobs_location_unset())}
								· {j.posted_at
									? m.jobs_posted_on({ date: formatLocalDate(j.posted_at, locale) })
									: m.jobs_not_posted()}
								{#if j.application_deadline}
									· {m.jobs_deadline_on({ date: formatDate(j.application_deadline, locale) })}
								{/if}
							</p>
						</div>
						<dl class="flex gap-4 text-sm">
							<div class="flex gap-1">
								<dt class="text-muted-foreground">{m.jobs_views()}</dt>
								<dd class="font-medium">{j.view_count}</dd>
							</div>
							<div class="flex gap-1">
								<dt class="text-muted-foreground">{m.jobs_applications()}</dt>
								<dd class="font-medium">{j.application_count}</dd>
							</div>
						</dl>
						{#if j.status !== 'draft'}
							<a
								class={buttonVariants({ variant: 'outline', size: 'sm' })}
								href={resolve(localized(`/${area}/applicants/${j.id}`))}
								data-testid="applicants-link"
							>
								{m.apps_applicants_link({ count: j.application_count })}
							</a>
						{/if}
						<JobActions
							job={j}
							{area}
							onPublish={() => (publishing = { id: j.id, title: j.title })}
						/>
					</li>
				{/each}
			</ul>
			<Pager bind:page total={totalPages} />
		{/if}
	{/if}
</div>

<PublishDialog bind:job={publishing} />
