<script lang="ts">
	import { resolve } from '$app/paths';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import Pager from '#lib/features/billing/Pager.svelte';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { createMyApplicationsQuery } from './queries';
	import StatusBadge from './StatusBadge.svelte';
	import StatusTabs from './StatusTabs.svelte';
	import type { ApplicationStatus, MyApplicationsSort } from './types';

	/** The seeker's application tracker (FR-334): status tabs, sort and paging. */
	let status = $state<ApplicationStatus | null>(null);
	let sort = $state<MyApplicationsSort>('applied_at:desc');
	let page = $state(1);
	const apps = createMyApplicationsQuery(() => ({ status, sort, page }));
	const locale = getLocale();
	const totalPages = $derived(apps.data?.meta.total_pages ?? 0);

	$effect(() => {
		if (totalPages > 0 && page > totalPages) page = totalPages;
	});

	function choose(s: ApplicationStatus | null) {
		status = s;
		page = 1;
	}
</script>

<svelte:head>
	<title>{m.apps_my_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.apps_my_title()}</h1>
		<p class="text-muted-foreground">{m.apps_my_subtitle()}</p>
	</div>

	<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
		<StatusTabs value={status} onChoose={choose} />
		<label class="flex items-center gap-2 text-sm">
			<span class="shrink-0 text-muted-foreground">{m.apps_sort()}</span>
			<select
				class={[selectClass, 'sm:w-52']}
				bind:value={sort}
				onchange={() => (page = 1)}
				data-testid="my-applications-sort"
			>
				<option value="applied_at:desc">{m.apps_sort_applied()}</option>
				<option value="status_updated_at:desc">{m.apps_sort_updated()}</option>
			</select>
		</label>
	</div>

	{#if apps.isPending}
		<Loading rows={5} />
	{:else if apps.isError}
		<ErrorState error={apps.error} retry={() => apps.refetch()} />
	{:else if apps.data.items.length === 0}
		<Empty
			title={status === null ? m.apps_my_empty_title() : m.apps_empty_filtered()}
			description={status === null ? m.apps_my_empty_body() : undefined}
		>
			{#snippet action()}
				{#if status === null}
					<a href={resolve(localized('/jobs'))} class={buttonVariants()}>{m.apps_find_jobs()}</a>
				{/if}
			{/snippet}
		</Empty>
	{:else}
		<ul
			class="flex flex-col divide-y rounded-xl border"
			aria-label={m.apps_my_title()}
			data-testid="my-applications"
		>
			{#each apps.data.items as a (a.id)}
				<li class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:gap-4">
					<OrgLogo url={a.job.organization.logo_url} name={a.job.organization.name} />
					<div class="flex min-w-0 flex-1 flex-col gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<a
								class="font-semibold break-words hover:underline"
								href={resolve(localized(`/jobs/${a.job.slug}`))}>{a.job.title}</a
							>
							<StatusBadge status={a.status} />
						</div>
						<p class="text-sm text-muted-foreground">
							{a.job.organization.name}
							{#if a.job.status !== 'active'}· {m.apps_job_no_longer_open()}{/if}
						</p>
						<p class="text-xs text-muted-foreground">
							{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })} ·
							{m.apps_updated_on({ date: formatLocalDate(a.status_updated_at, locale) })}
						</p>
					</div>
					<a
						href={resolve(localized(`/seeker/applications/${a.id}`))}
						class={[
							buttonVariants({ variant: 'outline', size: 'sm' }),
							'self-start sm:self-center'
						]}
						data-testid="application-detail-link"
					>
						{m.apps_view_detail()}
					</a>
				</li>
			{/each}
		</ul>
		<Pager bind:page total={totalPages} />
	{/if}
</div>
