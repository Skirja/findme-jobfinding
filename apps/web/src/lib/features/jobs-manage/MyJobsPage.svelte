<script lang="ts">
	import PlusIcon from '@lucide/svelte/icons/plus';
	import { resolve } from '$app/paths';
	import { toast } from 'svelte-sonner';
	import ConfirmAction from '#lib/components/patterns/ConfirmAction.svelte';
	import { EmptyJobs } from '#lib/components/illustrations/index.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { formatDate } from '#lib/features/billing/format.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { urlState } from '#lib/url-state.svelte.js';
	import JobActions from './JobActions.svelte';
	import JobStatusTabs from './JobStatusTabs.svelte';
	import { employmentLabel, formatLocalDate, statusLabel, statusVariant } from './labels';
	import { myJobsParams } from './list-params';
	import PublishDialog from './PublishDialog.svelte';
	import { createCloseJob, createDeleteJob, createMyJobsQuery } from './queries';
	import type { JobArea, JobStatus, MyJobsMeta, MyJobsSort } from './types';

	/**
	 * My organization's jobs (FR-306): status tabs with counts, sort, paging and actions. The tab,
	 * sort and page live in the URL query (H-02, TDD §7.5), so a reload, a shared link and the back
	 * button keep them, and the editor's back link returns to this filtered list.
	 */
	let { area = 'employer' }: { area?: JobArea } = $props();
	const view = urlState(myJobsParams);
	const status = $derived(view.values.status === 'all' ? null : view.values.status);
	const org = createMyOrganizationQuery();
	const jobs = createMyJobsQuery(() => ({
		status,
		sort: view.values.sort,
		page: view.values.page
	}));
	let publishing = $state<{ id: string; title: string } | null>(null);
	// Close and delete are confirmed here, outside the rows: a row can go away with its job (a
	// delete, or a close in the "Aktif" tab) while its dialog still hands focus on.
	const closeJob = createCloseJob();
	const remove = createDeleteJob();
	let asked = $state<{ id: string; title: string }>({ id: '', title: '' });
	let confirmClose = $state(false);
	let confirmDelete = $state(false);
	const locale = getLocale();
	const newHref = $derived(resolve(localized(`/${area}/jobs/new`)));
	const sortOptions = $derived([
		{ value: 'posted_at:desc', label: m.jobs_sort_posted() },
		{ value: 'application_count:desc', label: m.jobs_sort_applications() }
	]);

	// The counts do not depend on the filter, so the last known ones stay on the tabs while
	// another status or sort loads.
	let knownCounts: MyJobsMeta['status_counts'] | undefined;
	const counts = $derived.by(() => {
		const c = jobs.data?.meta.status_counts;
		if (c) knownCounts = c;
		return c ?? knownCounts;
	});
	const totalPages = $derived(jobs.data?.meta.total_pages ?? 0);

	// A page past the end (a stale link, or a delete) shows the last page.
	$effect(() => {
		if (totalPages > 0 && view.values.page > totalPages) void view.set({ page: totalPages });
	});

	/** A status tab is a place in the list: it adds a history entry, so Back returns to it (H-02). */
	function choose(s: JobStatus | null) {
		void view.set({ status: s ?? 'all', page: undefined }, { push: true });
	}

	function sortBy(e: Event & { currentTarget: HTMLSelectElement }) {
		void view.set({ sort: e.currentTarget.value as MyJobsSort, page: undefined });
	}

	function ask(job: { id: string; title: string }, action: 'close' | 'delete') {
		asked = { id: job.id, title: job.title };
		if (action === 'close') confirmClose = true;
		else confirmDelete = true;
	}

	/**
	 * After an action on a row: its actions button when the row is still listed, else the list,
	 * else the state that replaced it (no job left in this tab).
	 */
	function focusAfterRow(id: string): () => HTMLElement | null {
		return () =>
			document.querySelector<HTMLElement>(`[data-job-actions="${CSS.escape(id)}"]`) ??
			document.getElementById('my-jobs-list') ??
			document.querySelector<HTMLElement>('#my-jobs-results :is(h2, h3)');
	}

	async function doClose() {
		await closeJob.mutateAsync(asked.id);
		toast.success(m.jobs_closed());
	}

	async function doDelete() {
		await remove.mutateAsync(asked.id);
		toast.success(m.jobs_deleted());
	}
</script>

<svelte:head>
	<title>{m.jobs_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-4">
	<PageHeader title={m.jobs_title()} description={m.jobs_subtitle()}>
		{#snippet actions()}
			{#if org.isSuccess}
				<a href={newHref} class={buttonVariants()}>
					<PlusIcon aria-hidden="true" />
					{m.jobs_new()}
				</a>
			{/if}
		{/snippet}
	</PageHeader>

	{#if org.isPending}
		<Loading variant="list" rows={5} />
	{:else if org.isError && isNoOrganization(org.error)}
		<div
			class="flex flex-col items-start gap-3 rounded-shape-lg border border-outline-variant px-6 py-8"
		>
			<p class="text-body-lg text-on-surface">{m.jobs_err_no_organization()}</p>
			<a href={resolve(localized(`/${area}/organization`))} class={buttonVariants()}>
				{m.jobs_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else}
		<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
			<JobStatusTabs value={status} {counts} onChoose={choose} />
			<label class="flex items-center gap-2 text-body-md">
				<span class="shrink-0 text-on-surface-variant">{m.jobs_sort()}</span>
				<NativeSelect
					class="sm:w-52"
					value={view.values.sort}
					options={sortOptions}
					onchange={sortBy}
				/>
			</label>
		</div>

		<div id="my-jobs-results" class="flex flex-col gap-4">
			{#if jobs.isPending}
				<Loading variant="list" rows={5} />
			{:else if jobs.isError}
				<ErrorState error={jobs.error} retry={() => jobs.refetch()} />
			{:else if jobs.data.items.length === 0}
				<Empty
					title={status === null ? m.jobs_empty_title() : m.jobs_empty_filtered()}
					description={status === null ? m.jobs_empty_body() : undefined}
				>
					{#snippet illustration()}<EmptyJobs />{/snippet}
					{#snippet action()}
						{#if status === null}
							<a href={newHref} class={buttonVariants()}>{m.jobs_new()}</a>
						{:else}
							<a
								href={view.href({ status: undefined, page: undefined })}
								class={buttonVariants({ variant: 'outline' })}
							>
								{m.jobs_empty_filtered_reset()}
							</a>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<ul
					id="my-jobs-list"
					class={[
						'flex flex-col divide-y divide-outline-variant rounded-shape-lg border border-outline-variant outline-none',
						jobs.isPlaceholderData && 'opacity-60'
					]}
					aria-label={m.jobs_title()}
					data-testid="my-jobs"
				>
					{#each jobs.data.items as j (j.id)}
						<li class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:gap-4">
							<div class="flex min-w-0 flex-1 flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<a
										class="inline-block max-w-full text-title-md break-words text-on-surface hover:underline"
										href={resolve(localized(`/${area}/jobs/${j.id}`))}>{j.title}</a
									>
									<Badge variant={statusVariant(j.status)}>{statusLabel(j.status)}</Badge>
									{#if j.is_featured}<Badge variant="outline">{m.jobs_badge_featured()}</Badge>{/if}
									{#if j.is_sponsored}<Badge variant="outline">{m.jobs_badge_sponsored()}</Badge
										>{/if}
								</div>
								<p class="text-body-md text-on-surface-variant">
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
							<dl class="flex gap-4 text-body-md">
								<div class="flex gap-1">
									<dt class="text-on-surface-variant">{m.jobs_views()}</dt>
									<dd class="font-medium tabular-nums">{j.view_count}</dd>
								</div>
								<div class="flex gap-1">
									<dt class="text-on-surface-variant">{m.jobs_applications()}</dt>
									<dd class="font-medium tabular-nums">{j.application_count}</dd>
								</div>
							</dl>
							<div class="flex items-center gap-2 self-start sm:self-center">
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
									onAsk={(action) => ask(j, action)}
								/>
							</div>
						</li>
					{/each}
				</ul>
				<Pager
					page={view.values.page}
					total={totalPages}
					focusTarget="#my-jobs-list"
					href={(p) => view.href({ page: p })}
					onchange={(p) => view.set({ page: p }, { push: true })}
				/>
			{/if}
		</div>
	{/if}
</div>

<PublishDialog bind:job={publishing} {area} focusAfter={(j) => focusAfterRow(j.id)} />
<ConfirmAction
	bind:open={confirmClose}
	title={m.jobs_close_title()}
	objectName={asked.title}
	description={m.jobs_close_body({ title: asked.title })}
	confirmLabel={m.jobs_close()}
	onconfirm={doClose}
	focusAfter={() => focusAfterRow(asked.id)}
/>
<ConfirmAction
	bind:open={confirmDelete}
	title={m.jobs_delete_title()}
	objectName={asked.title}
	description={m.jobs_delete_body({ title: asked.title })}
	confirmLabel={m.jobs_delete()}
	pendingLabel={m.common_deleting()}
	variant="destructive"
	onconfirm={doDelete}
	focusAfter={() => focusAfterRow(asked.id)}
/>
