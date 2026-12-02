<script lang="ts">
	import { tick } from 'svelte';
	import { SvelteSet } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { EmptySaved } from '#lib/components/illustrations/index.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import { undoToast } from '#lib/components/patterns/undo-toast.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { placeLabel, salaryRange } from '#lib/features/job-search/format.js';
	import OrgLogo from '#lib/features/job-search/OrgLogo.svelte';
	import { formatLocalDate, statusLabel } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import { saveErrorMessage } from './errors';
	import { createSavedJobsQuery, createToggleSaved } from './queries';
	import SavedTabs from './SavedTabs.svelte';
	import SaveJobButton from './SaveJobButton.svelte';
	import type { SavedJobItem } from './types';

	/**
	 * The seeker's saved jobs (FR-353): newest save first, paged, with each job's status. The page
	 * lives in the URL (`?page=`, seeker-08). Removing a job (FR-352) hides it at once and offers
	 * "Urungkan" for 5 s; the removal is sent only when that window ends (seeker-18).
	 */
	const view = urlState({ page: param.number(1, { min: 1, integer: true }) });
	const saved = createSavedJobsQuery(() => view.values.page);
	const toggle = createToggleSaved();
	const locale = getLocale();
	/** Before the place and the salary: the no-break space keeps the dot off a line start. */
	const SEP = '\u00a0· ';
	const totalPages = $derived(saved.data?.meta.total_pages ?? 0);
	/** Jobs removed in this visit, hidden while they can still be taken back. */
	const removed = new SvelteSet<string>();
	const visible = $derived(saved.data?.items.filter((j) => !removed.has(j.id)) ?? []);

	// A page past the end (a stale link, or fewer saved jobs since) shows the last page.
	$effect(() => {
		if (totalPages > 0 && view.values.page > totalPages) void view.set({ page: totalPages });
	});

	function titleLink(id: string | undefined): HTMLElement | null {
		if (!id) return null;
		return document.querySelector<HTMLElement>(`[data-saved-id="${CSS.escape(id)}"] a`);
	}

	async function remove(job: SavedJobItem) {
		const at = visible.findIndex((j) => j.id === job.id);
		// The button goes away with the row: focus moves on to the next job, or the one before.
		const neighbour = visible[at + 1]?.id ?? visible[at - 1]?.id;
		removed.add(job.id);
		undoToast(() => toggle.mutateAsync({ jobId: job.id, save: false }), {
			message: m.saved_removed_toast(),
			onundo: () => {
				removed.delete(job.id);
				return () => titleLink(job.id);
			},
			onerror: (err) => {
				removed.delete(job.id);
				toast.error(saveErrorMessage(err));
			}
		});
		await tick();
		focusAndReveal(() => titleLink(neighbour) ?? document.querySelector<HTMLElement>('h1'));
	}
</script>

<svelte:head>
	<title>{m.saved_jobs_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-5xl flex-col gap-4">
	<PageHeader title={m.saved_jobs_title()} description={m.saved_jobs_subtitle()} />
	<SavedTabs current="jobs" />

	{#if saved.isPending}
		<Loading variant="list" rows={4} />
	{:else if saved.isError}
		<ErrorState error={saved.error} retry={() => saved.refetch()} />
	{:else if visible.length === 0 && totalPages <= 1}
		<Empty title={m.saved_jobs_empty_title()} description={m.saved_jobs_empty_body()}>
			{#snippet illustration()}<EmptySaved />{/snippet}
			{#snippet action()}
				<a href={resolve(localized('/jobs'))} class={buttonVariants()}>{m.apps_find_jobs()}</a>
			{/snippet}
		</Empty>
	{:else}
		<ul
			id="saved-jobs-list"
			class={[
				'flex flex-col divide-y divide-outline-variant rounded-shape-lg border border-outline-variant outline-none',
				saved.isPlaceholderData && 'opacity-60'
			]}
			aria-label={m.saved_jobs_title()}
			data-testid="saved-jobs"
		>
			{#each visible as job (job.id)}
				{@const salary = salaryRange(job.salary_min, job.salary_max, job.currency, locale)}
				{@const place = placeLabel(job.location_city, job.location_province, job.is_remote)}
				<li
					class="flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:gap-4"
					data-testid="saved-job"
					data-saved-id={job.id}
				>
					<OrgLogo url={job.organization.logo_url} name={job.organization.name} decorative />
					<div class="flex min-w-0 flex-1 flex-col gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<a
								class="text-title-md break-words text-on-surface hover:underline"
								href={resolve(localized(`/jobs/${job.slug}`))}>{job.title}</a
							>
							{#if job.status !== 'active'}
								<Badge variant="secondary" data-testid="saved-job-status"
									>{statusLabel(job.status)}</Badge
								>
							{/if}
						</div>
						<p class="text-body-md text-on-surface-variant">
							{job.organization.name}{place ? SEP + place : ''}{salary ? SEP + salary : ''}
						</p>
						<p class="text-body-sm text-on-surface-variant">
							{m.saved_saved_on({ date: formatLocalDate(job.saved_at, locale) })}
						</p>
					</div>
					<div class="self-start sm:self-center">
						<SaveJobButton jobId={job.id} title={job.title} saved onunsave={() => remove(job)} />
					</div>
				</li>
			{/each}
		</ul>
		<Pager
			page={view.values.page}
			total={totalPages}
			focusTarget="#saved-jobs-list"
			href={(p) => view.href({ page: p })}
			onchange={(p) => view.set({ page: p }, { push: true })}
		/>
	{/if}
</div>
