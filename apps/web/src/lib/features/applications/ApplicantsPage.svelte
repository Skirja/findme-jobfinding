<script lang="ts">
	import { tick } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { EmptyApplications, EmptyJobs, NotFound } from '#lib/components/illustrations/index.js';
	import type { FocusTarget } from '#lib/components/patterns/focus.js';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { statusLabel as jobStatusLabel } from '#lib/features/jobs-manage/labels.js';
	import { createJobQuery } from '#lib/features/jobs-manage/queries.js';
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { backHref, urlState, type Patch } from '#lib/url-state.svelte.js';
	import ApplicantBoard from './ApplicantBoard.svelte';
	import ApplicantBulkBar from './ApplicantBulkBar.svelte';
	import ApplicantFilters from './ApplicantFilters.svelte';
	import ApplicantPreview from './ApplicantPreview.svelte';
	import ApplicantTable from './ApplicantTable.svelte';
	import type { BoardMove } from './board-motion';
	import { appsErrorMessage } from './errors';
	import { applicantsParams, NO_MIN_ATS } from './list-params';
	import { createApplicantsQuery, createBulkStatus, createUpdateStatus } from './queries';
	import { bulkFailedIds, commonTargets, statusLabel } from './status';
	import StatusConfirmDialog from './StatusConfirmDialog.svelte';
	import type { Applicant, ApplicantsFilter, TargetStatus } from './types';

	/**
	 * A job's applicant pipeline (FR-336…FR-340, design doc §B.10). Every filter, the page, the
	 * list or board view and the previewed applicant live in the URL (H-02); from 1280px the list
	 * is a list-detail layout with a preview pane. Every status change, one applicant or many,
	 * from the list, the pane or the board, goes through `StatusConfirmDialog`, which says the
	 * applicant gets an email (H-08, FR-338). Shared with the campus area (`area`).
	 */
	let { jobId, area = 'employer' }: { jobId: string; area?: JobArea } = $props();

	type Spec = typeof applicantsParams;
	type Pending = {
		ids: string[];
		count: number;
		name: string | null;
		status: TargetStatus;
		/** The one applicant's account was deleted: no email goes out (FR-338). */
		deleted: boolean;
		/** The one applicant of a single change. */
		applicant: Applicant | null;
		from: HTMLElement | null;
	};

	const view = urlState(applicantsParams);
	const listDetail = new MediaQuery('min-width: 1280px');
	const org = createMyOrganizationQuery();
	const job = createJobQuery(() => jobId);
	const update = createUpdateStatus();
	const bulk = createBulkStatus();

	const board = $derived(view.values.view === 'board');
	const status = $derived(view.values.status === 'all' ? null : view.values.status);
	const filter = $derived<Omit<ApplicantsFilter, 'status' | 'page'>>({
		sort: view.values.sort,
		skillId: view.values.skill || null,
		minAtsScore: view.values.min_ats === NO_MIN_ATS ? null : view.values.min_ats,
		badgeSkillId: view.values.badge || null
	});
	// The board runs one query per column instead, so the list query waits while it shows.
	const applicants = createApplicantsQuery(
		() => (board ? '' : jobId),
		() => ({ ...filter, status, page: view.values.page })
	);

	const items = $derived(applicants.data?.items ?? []);
	const totalPages = $derived(applicants.data?.meta.total_pages ?? 0);
	const previewId = $derived(listDetail.current && !board ? view.values.selected : '');
	// The preview pane sits beside a list with applicants only: an empty, failed or loading list
	// has no row to preview and takes the full width.
	const previewPane = $derived(
		listDetail.current && !applicants.isPending && !applicants.isError && items.length > 0
	);
	const filtered = $derived(
		status !== null ||
			filter.skillId !== null ||
			filter.badgeSkillId !== null ||
			filter.minAtsScore !== null
	);
	const busy = $derived(update.isPending || bulk.isPending);
	const jobsBack = $derived({ href: backHref(`/${area}/jobs`), label: m.jobs_back() });
	const notFound = $derived(
		(isApiError(job.error) && job.error.status === 404) ||
			(isApiError(applicants.error) && applicants.error.status === 404)
	);
	const forbidden = $derived(
		(isApiError(job.error) && job.error.status === 403) ||
			(isApiError(applicants.error) && applicants.error.status === 403)
	);

	const skills = $derived.by(() => {
		const j = job.data;
		if (!j) return [];
		return [...j.required_skills, ...j.nice_to_have_skills]
			.filter((s, i, all) => all.findIndex((o) => o.id === s.id) === i)
			.map((s) => ({ id: s.id, name: s.name ?? m.jobs_skill_unknown() }));
	});
	/**
	 * The badge filter's skills (FR-340): the job's skills, then any other skill a listed
	 * applicant holds a badge for, then the chosen one by the name the URL keeps with it: the
	 * board and an empty list name none, and the chosen skill must stay the select's value.
	 */
	const badgeSkills = $derived.by(() => {
		const out = [...skills];
		for (const a of items)
			for (const b of a.skill_badges)
				if (!out.some((s) => s.id === b.skill.id)) out.push({ id: b.skill.id, name: b.skill.name });
		const chosen = view.values.badge;
		if (chosen && !out.some((s) => s.id === chosen))
			out.push({ id: chosen, name: view.values.badge_name || m.jobs_skill_unknown() });
		return out;
	});

	let pending = $state<Pending | null>(null);

	type ListState = {
		/** The list the state belongs to (see `listGen`). */
		gen: number;
		/** The checked rows. */
		selected: string[];
		/** The rows a bulk change could not move. */
		failed: string[];
		/** Cards moved on the board, by id, until their columns refetch. */
		moved: Record<string, BoardMove>;
	};
	// Every change of the list starts with nothing selected and no failure, also one the page did
	// not make (Back/Forward, a link): the state only counts for the list it was made on. The list
	// is every URL value but the previewed applicant; each change of it is a new generation, so
	// going back to an earlier list starts clean too.
	const listKey = $derived(JSON.stringify({ ...view.values, selected: '' }));
	let seenKey = '';
	let generation = 0;
	const listGen = $derived.by(() => {
		if (listKey !== seenKey) {
			seenKey = listKey;
			generation += 1;
		}
		return generation;
	});
	let list = $state<ListState>({ gen: 0, selected: [], failed: [], moved: {} });
	const current = $derived<ListState>(
		list.gen === listGen ? list : { gen: listGen, selected: [], failed: [], moved: {} }
	);
	const selected = $derived(current.selected);
	const failed = $derived(current.failed);
	const moved = $derived(current.moved);

	function patchList(patch: Partial<Omit<ListState, 'gen'>>) {
		list = { ...current, ...patch, gen: listGen };
	}

	// The bulk toolbar counts and acts on the selected rows still on screen.
	const selectedItems = $derived(items.filter((a) => selected.includes(a.id)));
	const bulkTargets = $derived(commonTargets(selectedItems.map((a) => a.status)));

	// A page past the end (a stale link, or fewer applicants since) shows the last page.
	$effect(() => {
		if (totalPages > 0 && view.values.page > totalPages) void view.set({ page: totalPages });
	});

	function clearSelection() {
		patchList({ selected: [], failed: [] });
	}

	/** "Bersihkan pilihan" removes the toolbar it sits in: focus stays on the list. */
	function clearAndKeepFocus() {
		clearSelection();
		const selectAll = [...document.querySelectorAll<HTMLElement>('[data-select-all]')].find(
			(el) => el.getClientRects().length > 0
		);
		(selectAll ?? document.getElementById('applicants-list'))?.focus();
	}

	/** Writes to the URL; every change of the list starts with nothing selected. */
	function setParams(patch: Patch<Spec>, push = false) {
		patchList({ selected: [], failed: [], moved: {} });
		void view.set(patch, { push });
	}

	function nameOf(a: Applicant): string {
		return a.user.full_name ?? m.apps_deleted_account();
	}

	function askOne(a: Applicant, s: TargetStatus, from: HTMLElement | null) {
		pending = {
			ids: [a.id],
			count: 1,
			name: nameOf(a),
			status: s,
			deleted: a.user.full_name === null,
			applicant: a,
			from
		};
	}

	function askBulk(s: TargetStatus) {
		const ids = selectedItems.map((a) => a.id);
		if (ids.length === 0) return;
		pending = {
			ids,
			count: ids.length,
			name: null,
			status: s,
			deleted: false,
			applicant: null,
			from: null
		};
	}

	async function confirmChange(): Promise<string | null> {
		const p = pending;
		if (!p) return null;
		// Sent at: a column refetched after this already shows the move.
		const at = Date.now();
		try {
			if (p.applicant) {
				await update.mutateAsync({ id: p.applicant.id, status: p.status });
				if (board) {
					const applicant = { ...p.applicant, status: p.status };
					patchList({ moved: { ...moved, [applicant.id]: { applicant, at } } });
				}
				toast.success(
					m.apps_status_changed({ name: nameOf(p.applicant), status: statusLabel(p.status) })
				);
			} else {
				await bulk.mutateAsync({ ids: p.ids, status: p.status });
				toast.success(m.apps_bulk_done({ count: p.count, status: statusLabel(p.status) }));
				clearSelection();
			}
			return null;
		} catch (err) {
			if (!p.applicant) {
				const ids = bulkFailedIds(err, p.ids);
				patchList({ failed: ids });
				if (ids.length) return m.apps_bulk_failed({ count: ids.length });
			}
			return appsErrorMessage(err);
		}
	}

	/**
	 * After a confirmed change: the moved card in its new column on the board (the old one is
	 * still fading out, and inert), else that column's heading (the card is past the column's
	 * first page, or the column failed to load), else the board; in the list the control that
	 * asked when it is still there, else the list itself (the row left the filtered list), else
	 * the state that replaced it (the filtered list is now empty).
	 */
	function focusAfterChange(change: Pending): FocusTarget {
		const id = CSS.escape(change.ids[0]);
		if (board && change.applicant) {
			const column = `[data-board-column="${change.status}"]`;
			return () =>
				document.querySelector<HTMLElement>(`${column} [data-board-card="${id}"]`) ??
				document.getElementById(`board-column-${change.status}`) ??
				document.querySelector<HTMLElement>('[data-testid="applicant-board"]');
		}
		return () =>
			(change.from?.isConnected ? change.from : null) ??
			document.getElementById('applicants-list') ??
			document.querySelector<HTMLElement>('#applicants-results :is(h2, h3)') ??
			document.getElementById('applicants-results');
	}

	async function preview(a: Applicant) {
		await view.set({ selected: a.id }, { push: true });
		await tick();
		document.getElementById('applicant-preview')?.focus({ preventScroll: true });
	}

	async function closePreview() {
		const id = view.values.selected;
		await view.set({ selected: undefined }, { push: true });
		await tick();
		document.querySelector<HTMLElement>(`[data-preview-id="${CSS.escape(id)}"]`)?.focus();
	}
</script>

<svelte:head>
	<title>{m.apps_applicants_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-4">
	{#if job.data}
		{@const j = job.data}
		<PageHeader
			back={jobsBack}
			title={m.apps_applicants_for({ title: j.title })}
			description={`${jobStatusLabel(j.status)} · ${m.apps_applicants_total({ count: j.application_count })}`}
		/>
	{:else}
		<PageHeader back={jobsBack} title={m.apps_applicants_title()} />
	{/if}

	{#if org.isPending || job.isPending}
		<Loading variant="table" rows={8} />
	{:else if org.isError && isNoOrganization(org.error)}
		<Empty title={m.jobs_err_no_organization()}>
			{#snippet illustration()}<EmptyJobs />{/snippet}
			{#snippet action()}
				<a href={resolve(localized(`/${area}/organization`))} class={buttonVariants()}>
					{m.jobs_create_organization()}
				</a>
			{/snippet}
		</Empty>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if forbidden}
		<Forbidden />
	{:else if notFound}
		<Empty title={m.apps_job_not_found()}>
			{#snippet illustration()}<NotFound />{/snippet}
			{#snippet action()}
				<a href={resolve(jobsBack.href)} class={buttonVariants({ variant: 'outline' })}>
					{m.jobs_back()}
				</a>
			{/snippet}
		</Empty>
	{:else if job.isError}
		<ErrorState error={job.error} retry={() => job.refetch()} />
	{:else if job.data}
		<ApplicantFilters
			values={view.values}
			{skills}
			{badgeSkills}
			total={applicants.data?.meta.total ?? null}
			onchange={(patch) => setParams(patch)}
		/>

		{#if board}
			<ApplicantBoard
				{jobId}
				{area}
				{filter}
				{moved}
				{busy}
				seeAllHref={(s) => view.href({ view: undefined, status: s, page: undefined })}
				onMove={askOne}
			/>
		{:else}
			{#if selectedItems.length > 0}
				<ApplicantBulkBar
					count={selectedItems.length}
					targets={bulkTargets}
					{busy}
					onApply={askBulk}
					onClear={clearAndKeepFocus}
				/>
			{/if}
			{#if failed.length > 0}
				<p class="text-body-md text-destructive" role="alert" data-testid="bulk-failed">
					{m.apps_bulk_failed({ count: failed.length })}
				</p>
			{/if}

			<div
				class={[
					'grid gap-6',
					previewPane && 'grid-cols-[minmax(0,1fr)_minmax(0,26rem)] items-start'
				]}
			>
				<section
					id="applicants-results"
					class="flex min-w-0 flex-col gap-4"
					aria-label={m.apps_applicants_title()}
				>
					{#if applicants.isPending}
						<Loading variant="table" rows={6} />
					{:else if applicants.isError}
						<ErrorState error={applicants.error} retry={() => applicants.refetch()} />
					{:else if items.length === 0}
						<Empty
							title={filtered ? m.apps_empty_filtered() : m.apps_applicants_empty_title()}
							description={filtered ? m.apps_empty_filtered_body() : m.apps_applicants_empty_body()}
						>
							{#snippet illustration()}<EmptyApplications />{/snippet}
							{#snippet action()}
								{#if filtered}
									<a
										href={view.href({
											status: undefined,
											sort: undefined,
											skill: undefined,
											badge: undefined,
											badge_name: undefined,
											min_ats: undefined,
											page: undefined,
											selected: undefined
										})}
										class={buttonVariants({ variant: 'outline' })}
									>
										{m.apps_filters_reset()}
									</a>
								{/if}
							{/snippet}
						</Empty>
					{:else}
						<ApplicantTable
							{items}
							{jobId}
							{area}
							{busy}
							{selected}
							{failed}
							{previewId}
							compact={listDetail.current}
							dimmed={applicants.isPlaceholderData}
							onToggle={(id, on) =>
								patchList({
									selected: on ? [...selected, id] : selected.filter((x) => x !== id),
									failed: []
								})}
							onToggleAll={(on) =>
								patchList({ selected: on ? items.map((a) => a.id) : [], failed: [] })}
							onPreview={preview}
							onMove={askOne}
						/>
						<Pager
							page={view.values.page}
							total={totalPages}
							focusTarget="#applicants-list"
							href={(p) => view.href({ page: p, selected: undefined })}
							onchange={(p) => setParams({ page: p, selected: undefined }, true)}
						/>
					{/if}
				</section>

				{#if previewPane}
					<section
						id="applicant-preview"
						tabindex="-1"
						aria-label={m.apps_preview_applicant_label()}
						class="sticky top-[calc(var(--header-h)+1rem)] max-h-[calc(100dvh-var(--header-h)-2rem)] overflow-y-auto rounded-shape-xl border border-outline-variant p-4 outline-none"
					>
						{#if previewId}
							<ApplicantPreview
								applicant={items.find((a) => a.id === previewId)}
								{jobId}
								{area}
								{busy}
								onMove={askOne}
								onclose={closePreview}
							/>
						{:else}
							<Empty
								title={m.apps_preview_applicant_empty_title()}
								description={m.apps_preview_applicant_empty_body()}
							>
								{#snippet illustration()}<EmptyApplications />{/snippet}
							</Empty>
						{/if}
					</section>
				{/if}
			</div>
		{/if}
	{/if}
</div>

<StatusConfirmDialog
	bind:change={pending}
	onConfirm={confirmChange}
	focusAfter={focusAfterChange}
/>
