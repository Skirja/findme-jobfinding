<script lang="ts">
	import { statusTone } from '#lib/design/status-tone.js';
	import { onDestroy, tick } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import XIcon from '@lucide/svelte/icons/x';
	import { toast } from 'svelte-sonner';
	import {
		EmptyApplications,
		EmptyInbox,
		EmptySearch
	} from '#lib/components/illustrations/index.js';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import * as Tabs from '#lib/components/ui/tabs/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatLocalDate } from '#lib/features/jobs-manage/labels.js';
	import OrganizationPrompt from '#lib/features/organization/OrganizationPrompt.svelte';
	import { isNoOrganization } from '#lib/features/organization/queries.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { urlState } from '#lib/url-state.svelte.js';
	import { decisionErrorMessage } from './errors';
	import { statusLabel } from './labels';
	import { campusStudentsParams, STUDENT_TABS, type StudentTab } from './params';
	import {
		createCampusDashboardQuery,
		createCampusStudentsQuery,
		createDecideAffiliation
	} from './queries';
	import RejectForm from './RejectForm.svelte';
	import StudentDetail from './StudentDetail.svelte';
	import type { CampusStudent } from './types';

	/**
	 * The campus's student affiliations (FR-801, FR-803, design doc §B.13): a tablist of the
	 * verification queue (pending, oldest first), the verified and the rejected students and all
	 * of them, each with its total; a search by name or student number; and the open student's
	 * details with the evidence inline, in a pane from 1280px and in a sheet below. The tab, the
	 * search, the page and the open student live in the URL (campus-admin-04, -14, -20).
	 */
	const view = urlState(campusStudentsParams);
	const listDetail = new MediaQuery('min-width: 1280px');
	const students = createCampusStudentsQuery(() => ({
		status: view.values.status,
		q: view.values.q,
		page: view.values.page
	}));
	const dashboard = createCampusDashboardQuery();
	const decide = createDecideAffiliation();
	const locale = getLocale();

	const status = $derived(view.values.status);
	const items = $derived(students.data?.items ?? []);
	const totalPages = $derived(students.data?.meta.total_pages ?? 0);
	const noOrganization = $derived(students.isError && isNoOrganization(students.error));
	const selected = $derived(items.find((s) => s.id === view.values.selected));

	/** The total of each tab, from the dashboard counts (the list only knows its own tab). */
	const totals = $derived.by((): Record<StudentTab, number> | null => {
		const a = dashboard.data?.affiliations;
		if (!a) return null;
		return { ...a, all: a.pending + a.verified + a.rejected };
	});
	const fmt = new Intl.NumberFormat(locale);

	// The box follows the URL (Back, a link) and holds what is typed until it is written there.
	// It follows the search alone: another URL change (a tab written just before typing) lands
	// with the same `q` and leaves the typed text in place.
	const urlQuery = $derived(view.values.q);
	let typed = $derived(urlQuery);
	let timer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(timer));

	/**
	 * Where focus goes once a decision closed its dialog (and the sheet, when the decision closed
	 * it). The dialog would hand focus back to the "Verifikasi"/"Tolak" that opened it, which a
	 * decided request no longer has, so focus would fall to the page body. Cleared by the next
	 * request the user opens.
	 */
	let focusAfterClose: (() => HTMLElement | null) | null = null;

	function restoreFocus(e: Event) {
		const target = focusAfterClose?.();
		if (!target) return;
		e.preventDefault();
		target.focus();
	}

	let verifying = $state<CampusStudent | null>(null);
	let rejecting = $state<CampusStudent | null>(null);
	let dialogError = $state<string | null>(null);

	// A page past the end (a stale link, or fewer students since) shows the last page.
	$effect(() => {
		if (totalPages > 0 && view.values.page > totalPages) void view.set({ page: totalPages });
	});

	function tabLabel(t: StudentTab): string {
		return t === 'all' ? m.campus_tab_all() : statusLabel(t);
	}

	function chooseTab(value: string) {
		const tab = STUDENT_TABS.find((t) => t === value);
		if (!tab || tab === status) return;
		void view.set({ status: tab, page: undefined, selected: undefined });
	}

	function onSearch() {
		clearTimeout(timer);
		timer = setTimeout(() => {
			void view.set({ q: typed.trim() || undefined, page: undefined, selected: undefined });
		}, 300);
	}

	async function clearSearch() {
		clearTimeout(timer);
		typed = '';
		await view.set({ q: undefined, page: undefined, selected: undefined });
		document.getElementById('campus-students-search')?.focus();
	}

	/**
	 * Whether the open detail has its own history entry, pushed by "Tinjau" in this visit
	 * (§B.13: Back closes it). Closing it in the page then takes that entry back, so Back
	 * afterwards leaves the list instead of opening the detail again. A detail opened from a
	 * link has no entry of its own: closing it replaces the URL.
	 */
	let ownEntry = false;
	$effect(() => {
		if (!view.values.selected) ownEntry = false;
	});

	async function review(s: CampusStudent) {
		focusAfterClose = null;
		// Another student while one is open replaces the open one: one entry per detail visit.
		const push = !view.values.selected;
		await view.set({ selected: s.id }, { push });
		if (push) ownEntry = true;
		await tick();
		if (listDetail.current) document.getElementById('campus-student-detail')?.focus();
	}

	/** Drops `?selected`: back over the entry "Tinjau" pushed, else in place. */
	async function dropSelection() {
		if (!ownEntry) {
			await view.set({ selected: undefined });
			return;
		}
		ownEntry = false;
		await new Promise<void>((done) => {
			addEventListener('popstate', () => done(), { once: true });
			history.back();
		});
	}

	async function closeDetail() {
		const id = view.values.selected;
		if (!id) return;
		focusAfterClose = null;
		await dropSelection();
		await tick();
		document.querySelector<HTMLElement>(`[data-preview-id="${CSS.escape(id)}"]`)?.focus();
	}

	/**
	 * A decided request leaves the queue: its detail closes and focus goes to the list. On the
	 * other tabs it stays listed and its detail shows the new status once the list refetches;
	 * focus goes to that open detail, or to the student's "Tinjau" in the list.
	 */
	async function afterDecision(id: string) {
		if (status === 'pending') {
			focusAfterClose = () => document.getElementById('campus-students-results');
			if (view.values.selected === id) await dropSelection();
			return;
		}
		focusAfterClose = () => {
			if (view.values.selected === id) {
				const detail = document.getElementById(
					listDetail.current ? 'campus-student-detail' : 'campus-student-sheet'
				);
				if (detail) return detail;
			}
			return document.querySelector<HTMLElement>(`[data-preview-id="${CSS.escape(id)}"]`);
		};
	}

	async function confirmVerify() {
		const s = verifying;
		if (!s) return;
		dialogError = null;
		try {
			await decide.mutateAsync({ id: s.id, decision: 'verify' });
			toast.success(m.campus_verified_toast({ name: s.full_name }));
			verifying = null;
			await afterDecision(s.id);
		} catch (err) {
			dialogError = decisionErrorMessage(err);
		}
	}

	async function reject(reason: string) {
		const s = rejecting;
		if (!s) return;
		await decide.mutateAsync({ id: s.id, decision: 'reject', reason });
		toast.success(m.campus_rejected_toast({ name: s.full_name }));
		rejecting = null;
		await afterDecision(s.id);
	}

	function askVerify(s: CampusStudent) {
		focusAfterClose = null;
		dialogError = null;
		verifying = s;
	}

	function askReject(s: CampusStudent) {
		focusAfterClose = null;
		rejecting = s;
	}
</script>

<svelte:head>
	<title>{m.campus_students_title()} | FINDME</title>
</svelte:head>

{#snippet detailPane()}
	<section
		id="campus-student-detail"
		tabindex="-1"
		aria-label={m.campus_preview_label()}
		class="sticky top-[calc(var(--header-h)+1rem)] flex max-h-[calc(100dvh-var(--header-h)-2rem)] flex-col gap-4 overflow-y-auto rounded-shape-xl border border-outline-variant p-4 outline-none"
	>
		{#if view.values.selected}
			<div class="flex justify-end">
				<IconButton label={m.campus_preview_close()} onclick={closeDetail}>
					<XIcon aria-hidden="true" />
				</IconButton>
			</div>
			{#if selected}
				<StudentDetail
					student={selected}
					busy={decide.isPending}
					onVerify={askVerify}
					onReject={askReject}
				/>
			{:else}
				<Empty
					headingLevel={3}
					title={m.campus_preview_missing_title()}
					description={m.campus_preview_missing_body()}
				/>
			{/if}
		{:else}
			<Empty
				headingLevel={3}
				title={m.campus_preview_empty_title()}
				description={m.campus_preview_empty_body()}
			/>
		{/if}
	</section>
{/snippet}

{#snippet results()}
	{#if students.isPending}
		<Loading variant="list" rows={4} />
	{:else if students.isError}
		<ErrorState error={students.error} retry={() => students.refetch()} />
	{:else if items.length === 0}
		{#if view.values.q}
			<Empty
				title={m.campus_search_empty_title({ q: view.values.q })}
				description={m.campus_search_empty_body()}
			>
				{#snippet illustration()}<EmptySearch />{/snippet}
				{#snippet action()}
					<Button variant="outline" onclick={clearSearch}>{m.campus_search_reset()}</Button>
				{/snippet}
			</Empty>
		{:else if status === 'pending'}
			<Empty title={m.campus_queue_empty_title()} description={m.campus_queue_empty_body()}>
				{#snippet illustration()}<EmptyInbox />{/snippet}
			</Empty>
		{:else}
			<Empty title={m.campus_students_empty_title()} description={m.campus_students_empty_body()}>
				{#snippet illustration()}<EmptyApplications />{/snippet}
			</Empty>
		{/if}
	{:else}
		<ul
			class={[
				'flex flex-col divide-y divide-outline-variant rounded-shape-xl border border-outline-variant',
				students.isPlaceholderData && 'opacity-60'
			]}
			data-testid="campus-students"
		>
			{#each items as s (s.id)}
				{@const open = s.id === view.values.selected}
				<li
					class={[
						'flex flex-col gap-3 p-4 md:flex-row md:items-center md:gap-4',
						open && 'bg-secondary-container/60'
					]}
					data-testid="campus-student"
				>
					<div class="flex min-w-0 flex-1 flex-col gap-1">
						<div class="flex flex-wrap items-center gap-2">
							<span class="font-semibold break-words">{s.full_name}</span>
							<Badge variant={statusTone('affiliation', s.status)}>{statusLabel(s.status)}</Badge>
						</div>
						<p class="text-body-sm break-words text-on-surface-variant">
							{m.campus_student_number()}: {s.student_number}
							{#if s.academic_email}
								· {s.academic_email}
							{/if}
						</p>
						<p class="text-body-sm text-on-surface-variant">
							{m.campus_requested_at({ date: formatLocalDate(s.created_at, locale) })}
							{#if s.verified_at}
								· {m.campus_decided_at({ date: formatLocalDate(s.verified_at, locale) })}
							{/if}
						</p>
						{#if s.rejection_reason}
							<p class="text-body-sm break-words">{m.campus_reason()}: {s.rejection_reason}</p>
						{/if}
					</div>
					<div class="flex flex-wrap gap-2">
						<Button
							variant={open ? 'secondary' : 'outline'}
							size="sm"
							class="max-sm:min-h-11"
							aria-label={m.campus_review_for({ name: s.full_name })}
							aria-expanded={open}
							aria-controls={listDetail.current ? 'campus-student-detail' : undefined}
							data-preview-id={s.id}
							onclick={() => review(s)}
						>
							{m.campus_review()}
						</Button>
						{#if s.status === 'pending'}
							<Button
								size="sm"
								class="max-sm:min-h-11"
								disabled={decide.isPending}
								onclick={() => askVerify(s)}
							>
								{m.campus_verify()}
							</Button>
							<Button
								variant="destructive"
								size="sm"
								class="max-sm:min-h-11"
								disabled={decide.isPending}
								onclick={() => askReject(s)}
							>
								{m.campus_reject()}
							</Button>
						{/if}
					</div>
				</li>
			{/each}
		</ul>
		<Pager
			page={view.values.page}
			total={totalPages}
			focusTarget="#campus-students-results"
			href={(p) => view.href({ page: p, selected: undefined })}
			onchange={(p) => void view.set({ page: p, selected: undefined }, { push: true })}
		/>
	{/if}
{/snippet}

<div class="flex w-full flex-col gap-4">
	<PageHeader title={m.campus_students_title()} description={m.campus_students_subtitle()} />

	{#if noOrganization}
		<OrganizationPrompt area="campus" />
	{:else}
		<Tabs.Root value={status} onValueChange={chooseTab} class="gap-4">
			<div class="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
				<Tabs.List
					aria-label={m.campus_students_tabs()}
					class="max-w-full justify-start overflow-x-auto"
				>
					{#each STUDENT_TABS as t (t)}
						<Tabs.Trigger value={t} class="flex-none max-sm:min-h-11">
							{tabLabel(t)}
							{#if totals}
								<span
									class="rounded-shape-full bg-surface-container-highest px-2 text-label-md text-on-surface tabular-nums"
								>
									{fmt.format(totals[t])}
								</span>
							{/if}
						</Tabs.Trigger>
					{/each}
				</Tabs.List>
				<Input
					id="campus-students-search"
					type="search"
					class="max-sm:min-h-11 lg:max-w-xs"
					placeholder={m.campus_students_search()}
					aria-label={m.campus_students_search()}
					maxlength={100}
					bind:value={typed}
					oninput={onSearch}
				/>
			</div>

			{#each STUDENT_TABS as t (t)}
				<Tabs.Content value={t}>
					{#if status === t}
						<div
							class={[
								'grid gap-6',
								listDetail.current && 'grid-cols-[minmax(0,1fr)_minmax(0,26rem)] items-start'
							]}
						>
							<div
								id="campus-students-results"
								tabindex="-1"
								class="flex min-w-0 flex-col gap-4 outline-none"
							>
								{@render results()}
							</div>
							{#if listDetail.current}
								{@render detailPane()}
							{/if}
						</div>
					{/if}
				</Tabs.Content>
			{/each}
		</Tabs.Root>
	{/if}
</div>

<Sheet.Root
	open={!listDetail.current && selected !== undefined}
	onOpenChange={(open) => {
		if (!open) void closeDetail();
	}}
>
	<Sheet.Content
		id="campus-student-sheet"
		side="right"
		class="overflow-y-auto data-[side=right]:w-[calc(100%-2rem)] data-[side=right]:sm:max-w-md"
		onCloseAutoFocus={restoreFocus}
	>
		{#if selected}
			<Sheet.Header class="pr-14">
				<Sheet.Title class="break-words">{selected.full_name}</Sheet.Title>
				<Sheet.Description>{m.campus_preview_label()}</Sheet.Description>
			</Sheet.Header>
			<div class="px-4 pb-4">
				<StudentDetail
					student={selected}
					showName={false}
					busy={decide.isPending}
					onVerify={askVerify}
					onReject={askReject}
				/>
			</div>
		{/if}
	</Sheet.Content>
</Sheet.Root>

<Dialog.Root
	open={verifying !== null}
	onOpenChange={(open) => {
		if (!open) verifying = null;
	}}
>
	<Dialog.Content onCloseAutoFocus={restoreFocus}>
		<Dialog.Header>
			<Dialog.Title>{m.campus_verify_title()}</Dialog.Title>
			<Dialog.Description>
				{m.campus_verify_body({
					name: verifying?.full_name ?? '',
					number: verifying?.student_number ?? ''
				})}
			</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={dialogError} />
		<Dialog.Footer>
			<Button variant="outline" onclick={() => (verifying = null)}>{m.campus_cancel()}</Button>
			<Button disabled={decide.isPending} onclick={confirmVerify}>
				{decide.isPending ? m.campus_verifying() : m.campus_verify()}
			</Button>
		</Dialog.Footer>
	</Dialog.Content>
</Dialog.Root>

<Dialog.Root
	open={rejecting !== null}
	onOpenChange={(open) => {
		if (!open) rejecting = null;
	}}
>
	<Dialog.Content onCloseAutoFocus={restoreFocus}>
		<Dialog.Header>
			<Dialog.Title>{m.campus_reject_title()}</Dialog.Title>
			<Dialog.Description>
				{m.campus_reject_body({ name: rejecting?.full_name ?? '' })}
			</Dialog.Description>
		</Dialog.Header>
		{#if rejecting}
			{#key rejecting.id}
				<RejectForm onCancel={() => (rejecting = null)} onReject={reject} />
			{/key}
		{/if}
	</Dialog.Content>
</Dialog.Root>
