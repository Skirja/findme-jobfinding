<script lang="ts">
	import type { JobArea } from '#lib/features/jobs-manage/types.js';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { toast } from 'svelte-sonner';
	import { resolve } from '$app/paths';
	import { isApiError } from '#lib/api/errors.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import * as Avatar from '#lib/components/ui/avatar/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import Pager from '#lib/features/billing/Pager.svelte';
	import {
		formatLocalDate,
		statusLabel as jobStatusLabel
	} from '#lib/features/jobs-manage/labels.js';
	import { createJobQuery } from '#lib/features/jobs-manage/queries.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import { initialsOf, selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import ApplicantStatusMenu from './ApplicantStatusMenu.svelte';
	import { appsErrorMessage } from './errors';
	import { validScore } from './params';
	import { createApplicantsQuery, createBulkStatus, createUpdateStatus } from './queries';
	import ResumeButton from './ResumeButton.svelte';
	import StartChatButton from '#lib/features/chat/StartChatButton.svelte';
	import { bulkFailedIds, commonTargets, isFinal, statusLabel } from './status';
	import StatusBadge from './StatusBadge.svelte';
	import StatusConfirmDialog from './StatusConfirmDialog.svelte';
	import StatusTabs from './StatusTabs.svelte';
	import type { Applicant, ApplicantsSort, ApplicationStatus, TargetStatus } from './types';

	/**
	 * A job's applicant pipeline (FR-336, FR-337, FR-339): filters, per-applicant status changes
	 * with only the valid targets, and bulk changes of the selected applicants (all or nothing).
	 */
	let { jobId, area = 'employer' }: { jobId: string; area?: JobArea } = $props();

	const org = createMyOrganizationQuery();
	const job = createJobQuery(() => jobId);
	let status = $state<ApplicationStatus | null>(null);
	let sort = $state<ApplicantsSort>('applied_at:desc');
	let skillId = $state('');
	let minScoreInput = $state<number | null>(null);
	let minAtsScore = $state<number | null>(null);
	let badgeSkillId = $state('');
	let page = $state(1);
	const applicants = createApplicantsQuery(
		() => jobId,
		() => ({
			status,
			sort,
			skillId: skillId || null,
			minAtsScore,
			badgeSkillId: badgeSkillId || null,
			page
		})
	);
	const update = createUpdateStatus();
	const bulk = createBulkStatus();
	const locale = getLocale();
	const jobsHref = $derived(resolve(localized(`/${area}/jobs`)));

	let selected = $state<string[]>([]);
	let failed = $state<string[]>([]);
	let expanded = $state<string[]>([]);
	let bulkTarget = $state<TargetStatus | ''>('');
	let pending = $state<{
		ids: string[];
		count: number;
		name: string | null;
		status: TargetStatus;
	} | null>(null);

	const items = $derived(applicants.data?.items ?? []);
	const totalPages = $derived(applicants.data?.meta.total_pages ?? 0);
	const skills = $derived.by(() => {
		const j = job.data;
		if (!j) return [];
		const seen: Record<string, true> = {};
		return [...j.required_skills, ...j.nice_to_have_skills].filter((s) => {
			if (seen[s.id]) return false;
			seen[s.id] = true;
			return true;
		});
	});
	/**
	 * The badge filter's skills (FR-340): the job's skills, then any other skill a listed
	 * applicant holds a badge for. The chosen one stays an option while it filters the list.
	 */
	const badgeSkills = $derived.by(() => {
		const out: { id: string; name: string | null }[] = [];
		const byId: Record<string, { id: string; name: string | null }> = {};
		const add = (id: string, name: string | null) => {
			const known = byId[id];
			if (known) {
				// A name carried by a badge replaces a job skill whose name is unknown.
				known.name ??= name;
				return;
			}
			byId[id] = { id, name };
			out.push(byId[id]);
		};
		for (const s of skills) add(s.id, s.name ?? null);
		for (const a of items) for (const b of a.skill_badges) add(b.skill.id, b.skill.name);
		return out.map((s) => ({ id: s.id, name: s.name ?? m.jobs_skill_unknown() }));
	});
	const scoreInvalid = $derived(minScoreInput !== null && !validScore(minScoreInput));
	// The bulk bar counts and acts on the selected rows still on screen: a row that left the
	// filtered list after a change is no longer part of the choice.
	const selectedItems = $derived(items.filter((a) => selected.includes(a.id)));

	const bulkTargets = $derived(commonTargets(selectedItems.map((a) => a.status)));
	const allSelected = $derived(items.length > 0 && items.every((a) => selected.includes(a.id)));
	const someSelected = $derived(selectedItems.length > 0 && !allSelected);
	const notFound = $derived(
		(isApiError(job.error) && job.error.status === 404) ||
			(isApiError(applicants.error) && applicants.error.status === 404)
	);

	$effect(() => {
		if (totalPages > 0 && page > totalPages) page = totalPages;
	});

	/** Every filter change starts at page 1 with nothing selected. */
	function refilter() {
		page = 1;
		clearSelection();
	}

	function clearSelection() {
		selected = [];
		failed = [];
		bulkTarget = '';
	}

	function chooseStatus(s: ApplicationStatus | null) {
		status = s;
		refilter();
	}

	function applyScore() {
		if (minScoreInput === null || validScore(minScoreInput)) {
			minAtsScore = minScoreInput;
			refilter();
		}
	}

	function toggle(id: string, on: boolean) {
		selected = on ? [...selected, id] : selected.filter((x) => x !== id);
		failed = [];
		bulkTarget = '';
	}

	function toggleAll(on: boolean) {
		selected = on ? items.map((a) => a.id) : [];
		failed = [];
		bulkTarget = '';
	}

	function toggleLetter(id: string) {
		expanded = expanded.includes(id) ? expanded.filter((x) => x !== id) : [...expanded, id];
	}

	function nameOf(a: Applicant): string {
		return a.user.full_name ?? m.apps_deleted_account();
	}

	function setPage(p: number) {
		page = p;
		clearSelection();
	}

	async function changeOne(a: Applicant, s: TargetStatus) {
		if (isFinal(s)) {
			pending = { ids: [a.id], count: 1, name: nameOf(a), status: s };
			return;
		}
		try {
			await update.mutateAsync({ id: a.id, status: s });
			toast.success(m.apps_status_changed({ name: nameOf(a), status: statusLabel(s) }));
		} catch (err) {
			toast.error(appsErrorMessage(err));
		}
	}

	function askBulk() {
		// Only rows still on screen: one that left the filtered list after a change is not
		// part of the choice the bulk targets were computed for.
		const ids = selectedItems.map((a) => a.id);
		if (bulkTarget === '' || ids.length === 0) return;
		pending = { ids, count: ids.length, name: null, status: bulkTarget };
	}

	async function confirmChange(): Promise<string | null> {
		const p = pending;
		if (!p) return null;
		try {
			if (p.name !== null) {
				await update.mutateAsync({ id: p.ids[0], status: p.status });
				toast.success(m.apps_status_changed({ name: p.name, status: statusLabel(p.status) }));
			} else {
				await bulk.mutateAsync({ ids: p.ids, status: p.status });
				toast.success(m.apps_bulk_done({ count: p.count, status: statusLabel(p.status) }));
				clearSelection();
			}
			return null;
		} catch (err) {
			if (p.name === null) {
				failed = bulkFailedIds(err, p.ids);
				if (failed.length) return m.apps_bulk_failed({ count: failed.length });
			}
			return appsErrorMessage(err);
		}
	}
</script>

<svelte:head>
	<title>{m.apps_applicants_title()} | FINDME</title>
</svelte:head>

<div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
	<a href={jobsHref} class="flex items-center gap-1 text-sm text-muted-foreground hover:underline">
		<ArrowLeftIcon class="size-4" aria-hidden="true" />
		{m.jobs_back()}
	</a>

	{#if org.isPending || job.isPending}
		<Loading rows={8} />
	{:else if org.isError && isNoOrganization(org.error)}
		<div class="flex flex-col items-start gap-3 rounded-xl border px-6 py-8">
			<p>{m.jobs_err_no_organization()}</p>
			<a href={resolve(localized(`/${area}/organization`))} class={buttonVariants()}>
				{m.jobs_create_organization()}
			</a>
		</div>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if notFound}
		<Empty title={m.apps_job_not_found()}>
			{#snippet action()}
				<a href={jobsHref} class={buttonVariants({ variant: 'outline' })}>{m.jobs_back()}</a>
			{/snippet}
		</Empty>
	{:else if job.isError}
		<ErrorState error={job.error} retry={() => job.refetch()} />
	{:else if job.data}
		{@const j = job.data}
		<div class="flex flex-col gap-1">
			<h1 class="text-3xl font-extrabold tracking-tight break-words">
				{m.apps_applicants_for({ title: j.title })}
			</h1>
			<p class="text-sm text-muted-foreground">
				{jobStatusLabel(j.status)} · {m.apps_applicants_total({ count: j.application_count })}
			</p>
		</div>

		<div class="flex flex-col gap-3">
			<StatusTabs value={status} onChoose={chooseStatus} />
			<div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
				<label class="flex flex-col gap-1 text-sm">
					<span class="text-muted-foreground">{m.apps_sort()}</span>
					<select
						class={selectClass}
						bind:value={sort}
						onchange={refilter}
						data-testid="applicants-sort"
					>
						<option value="applied_at:desc">{m.apps_sort_newest()}</option>
						<option value="ats_score:desc">{m.apps_sort_ats()}</option>
					</select>
				</label>
				<label class="flex flex-col gap-1 text-sm">
					<span class="text-muted-foreground">{m.apps_filter_skill()}</span>
					<select
						class={selectClass}
						bind:value={skillId}
						onchange={refilter}
						data-testid="applicants-skill"
					>
						<option value="">{m.apps_filter_skill_any()}</option>
						{#each skills as s (s.id)}
							<option value={s.id}>{s.name ?? m.jobs_skill_unknown()}</option>
						{/each}
					</select>
				</label>
				<label class="flex flex-col gap-1 text-sm">
					<span class="text-muted-foreground">{m.apps_filter_badge()}</span>
					<select
						class={selectClass}
						bind:value={badgeSkillId}
						onchange={refilter}
						data-testid="applicants-badge-skill"
					>
						<option value="">{m.apps_filter_badge_any()}</option>
						{#each badgeSkills as s (s.id)}
							<option value={s.id}>{s.name}</option>
						{/each}
					</select>
				</label>
				<label class="flex flex-col gap-1 text-sm">
					<span class="text-muted-foreground">{m.apps_filter_min_ats()}</span>
					<Input
						type="number"
						min={0}
						max={100}
						step={1}
						inputmode="numeric"
						placeholder="0–100"
						bind:value={minScoreInput}
						onchange={applyScore}
						aria-invalid={scoreInvalid}
						aria-describedby="min-ats-help"
						data-testid="applicants-min-ats"
					/>
					<span
						id="min-ats-help"
						class={['text-xs', scoreInvalid ? 'text-destructive' : 'text-muted-foreground']}
					>
						{scoreInvalid ? m.apps_v_min_ats() : m.apps_filter_min_ats_hint()}
					</span>
				</label>
			</div>
		</div>

		{#if selectedItems.length > 0}
			<div
				class="sticky top-16 z-10 flex flex-col gap-2 rounded-xl border bg-background p-3 shadow-sm sm:flex-row sm:items-center"
				data-testid="bulk-bar"
				aria-live="polite"
			>
				<span class="text-sm font-medium">{m.apps_selected({ count: selectedItems.length })}</span>
				<div class="flex flex-1 flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
					{#if bulkTargets.length === 0}
						<span class="text-sm text-muted-foreground">{m.apps_bulk_no_common()}</span>
					{:else}
						<select
							class={[selectClass, 'sm:w-52']}
							bind:value={bulkTarget}
							aria-label={m.apps_bulk_status()}
							data-testid="bulk-status"
						>
							<option value="">{m.apps_bulk_choose()}</option>
							{#each bulkTargets as t (t)}
								<option value={t}>{statusLabel(t)}</option>
							{/each}
						</select>
						<Button
							size="sm"
							disabled={bulkTarget === '' || bulk.isPending}
							onclick={askBulk}
							data-testid="bulk-apply"
						>
							{m.apps_bulk_apply()}
						</Button>
					{/if}
					<Button size="sm" variant="ghost" onclick={clearSelection}>{m.apps_bulk_clear()}</Button>
				</div>
			</div>
		{/if}

		{#if failed.length > 0}
			<p class="text-sm text-destructive" role="alert" data-testid="bulk-failed">
				{m.apps_bulk_failed({ count: failed.length })}
			</p>
		{/if}

		{#if applicants.isPending}
			<Loading rows={6} />
		{:else if applicants.isError}
			<ErrorState error={applicants.error} retry={() => applicants.refetch()} />
		{:else if items.length === 0}
			<Empty
				title={status === null && !skillId && !badgeSkillId && minAtsScore === null
					? m.apps_applicants_empty_title()
					: m.apps_empty_filtered()}
				description={status === null && !skillId && !badgeSkillId && minAtsScore === null
					? m.apps_applicants_empty_body()
					: undefined}
			/>
		{:else}
			<Table.Root class="block md:table" data-testid="applicants-table">
				<Table.Header class="hidden md:table-header-group">
					<Table.Row>
						<Table.Head class="w-8">
							<Checkbox
								checked={allSelected}
								indeterminate={someSelected}
								onCheckedChange={(v) => toggleAll(v === true)}
								aria-label={m.apps_select_all()}
								data-testid="select-all"
							/>
						</Table.Head>
						<Table.Head>{m.apps_col_applicant()}</Table.Head>
						<Table.Head>{m.apps_col_ats()}</Table.Head>
						<Table.Head>{m.apps_col_skills()}</Table.Head>
						<Table.Head>{m.apps_col_status()}</Table.Head>
						<Table.Head>{m.apps_col_applied()}</Table.Head>
						<Table.Head class="text-right">{m.apps_col_actions()}</Table.Head>
					</Table.Row>
				</Table.Header>
				<Table.Body class="flex flex-col gap-3 md:table-row-group">
					<tr class="md:hidden">
						<td class="flex items-center gap-2 px-1 text-sm">
							<Checkbox
								checked={allSelected}
								indeterminate={someSelected}
								onCheckedChange={(v) => toggleAll(v === true)}
								aria-label={m.apps_select_all()}
							/>
							{m.apps_select_all()}
						</td>
					</tr>
					{#each items as a (a.id)}
						{@const name = nameOf(a)}
						{@const isFailed = failed.includes(a.id)}
						<Table.Row
							class={[
								'flex flex-col gap-2 rounded-xl border p-3 md:table-row md:rounded-none md:border-x-0 md:p-0',
								isFailed && 'bg-destructive/5'
							]}
							data-testid="applicant-row"
							data-application-id={a.id}
							data-failed={isFailed ? 'true' : undefined}
							data-state={selected.includes(a.id) ? 'selected' : undefined}
						>
							<Table.Cell class="p-0 md:p-2">
								<Checkbox
									checked={selected.includes(a.id)}
									onCheckedChange={(v) => toggle(a.id, v === true)}
									aria-label={m.apps_select_one({ name })}
									data-testid="applicant-select"
								/>
							</Table.Cell>
							<Table.Cell class="p-0 whitespace-normal md:p-2">
								<div class="flex items-center gap-3">
									<Avatar.Root class="size-9">
										{#if a.user.avatar_url}
											<Avatar.Image src={a.user.avatar_url} alt="" />
										{/if}
										<Avatar.Fallback
											>{a.user.full_name ? initialsOf(a.user.full_name) : '?'}</Avatar.Fallback
										>
									</Avatar.Root>
									<div class="flex min-w-0 flex-col">
										{#if a.user.full_name}
											<a
												href={resolve(localized(`/${area}/applicants/${jobId}/${a.user.id}`))}
												class="font-medium break-words hover:underline"
												aria-label={m.apps_view_profile_of({ name })}
												data-testid="applicant-name">{name}</a
											>
										{:else}
											<span
												class="font-medium break-words text-muted-foreground italic"
												data-testid="applicant-name">{name}</span
											>
										{/if}
										{#if a.user.headline}
											<span class="text-xs break-words text-muted-foreground"
												>{a.user.headline}</span
											>
										{/if}
										<span class="text-xs text-muted-foreground">
											{a.user.location_city ?? m.apps_city_unknown()}
											{#if a.user.profile_completeness !== null}
												· {m.apps_completeness({ value: a.user.profile_completeness })}
											{/if}
										</span>
									</div>
								</div>
							</Table.Cell>
							<Table.Cell class="p-0 md:p-2" data-testid="applicant-ats">
								<span class="text-xs text-muted-foreground md:hidden">{m.apps_col_ats()}: </span>
								<span class="font-medium">{a.ats_score ?? '—'}</span>
							</Table.Cell>
							<Table.Cell class="p-0 whitespace-normal md:max-w-56 md:p-2">
								{#if a.skill_badges.length}
									<ul class="flex flex-wrap gap-1" aria-label={m.apps_col_skills()}>
										{#each a.skill_badges as b (b.id)}
											<li>
												<Badge variant="outline" title={m.apps_badge_score({ score: b.score })}>
													{b.skill.name} · {b.score}
												</Badge>
											</li>
										{/each}
									</ul>
								{:else}
									<span class="text-xs text-muted-foreground">{m.apps_no_badges()}</span>
								{/if}
							</Table.Cell>
							<Table.Cell class="p-0 md:p-2"><StatusBadge status={a.status} /></Table.Cell>
							<Table.Cell class="p-0 text-sm text-muted-foreground md:p-2">
								{m.apps_applied_on({ date: formatLocalDate(a.applied_at, locale) })}
							</Table.Cell>
							<Table.Cell class="p-0 md:p-2">
								<div class="flex flex-wrap items-center gap-2 md:justify-end">
									<ResumeButton applicationId={a.id} fileName={a.resume.file_name} />
									{#if area === 'employer' && a.user.full_name !== null}
										<StartChatButton recipientId={a.user.id} {jobId} />
									{/if}
									<Button
										variant="ghost"
										size="sm"
										aria-expanded={expanded.includes(a.id)}
										aria-controls={`letter-${a.id}`}
										onclick={() => toggleLetter(a.id)}
										data-testid="cover-letter-toggle"
									>
										{expanded.includes(a.id) ? m.apps_letter_hide() : m.apps_letter_show()}
									</Button>
									<ApplicantStatusMenu
										status={a.status}
										{name}
										disabled={update.isPending}
										onChoose={(s) => changeOne(a, s)}
									/>
								</div>
							</Table.Cell>
						</Table.Row>
						{#if expanded.includes(a.id)}
							<tr class="block md:table-row" id={`letter-${a.id}`}>
								<td colspan="7" class="block px-3 pb-3 md:table-cell md:px-12">
									<div
										class="rounded-lg bg-muted/50 p-3 text-sm break-words whitespace-pre-line"
										data-testid="cover-letter"
									>
										{a.cover_letter ?? m.apps_no_cover_letter()}
									</div>
								</td>
							</tr>
						{/if}
					{/each}
				</Table.Body>
			</Table.Root>
			<Pager bind:page={() => page, setPage} total={totalPages} />
		{/if}
	{/if}
</div>

<StatusConfirmDialog bind:change={pending} onConfirm={confirmChange} />
