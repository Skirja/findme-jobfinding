<script lang="ts">
	import { EmptyJobs, EmptySearch } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import EyeIcon from '@lucide/svelte/icons/eye';
	import { toast } from 'svelte-sonner';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { employmentLabel, statusLabel } from '#lib/features/jobs-manage/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { adminErrorMessage, isRoleRefused } from './errors';
	import JobRemoveDialog from './JobRemoveDialog.svelte';
	import { moderationLabel } from './labels';
	import {
		canApprove,
		canFlag,
		canRemove,
		emptyJobFilter,
		jobFilterToSearch,
		jobPublicOrganizationHref,
		MODERATION_STATUSES,
		orgFilterName,
		parseJobFilter,
		queryString
	} from './params';
	import { createAdminJobsQuery, createJobDecision } from './queries';
	import type { AdminJob, AdminModerationStatus, JobFilter } from './types';

	/**
	 * The job moderation queue (FR-711..FR-713, design doc §B.14): a dense table, newest first,
	 * filtered by moderation status and organization. The preview sheet shows the job's content
	 * (H-12), and "Setujui" lives only there, so no job is approved by its title alone (§Z);
	 * flag/remove stays on the row. The filters live in the URL query.
	 */
	const filter = $derived(parseJobFilter(page.url.searchParams));
	const jobs = createAdminJobsQuery(() => filter);
	const decide = createJobDecision();
	const items = $derived(jobs.data?.items ?? []);
	const locale = $derived(getLocale());
	let removing = $state<AdminJob | null>(null);
	let approving = $state(false);
	let approveError = $state<string | null>(null);
	const filtered = $derived(filter.status !== null || filter.organizationId !== '');
	const orgName = $derived(orgFilterName(filter.organizationId, items));

	// The job in the preview sheet: from the current page, or as the sheet opened it or as the
	// server answered a decision. A decided job can leave a filtered queue, and the sheet must
	// then show the decision, not the snapshot it opened with.
	let previewId = $state<string | null>(null);
	let lastPreview = $state<AdminJob | null>(null);
	const preview = $derived.by(() => {
		const listed = items.find((j) => j.id === previewId);
		if (!listed) return lastPreview;
		return lastPreview?.id === listed.id &&
			(lastPreview.moderated_at ?? '') > (listed.moderated_at ?? '')
			? lastPreview
			: listed;
	});

	const statusOptions = $derived([
		{ value: '', label: m.admin_filter_all() },
		...MODERATION_STATUSES.map((s) => ({ value: s, label: moderationLabel(s) }))
	]);

	function apply(f: JobFilter) {
		goto(resolve(localized('/admin/jobs' + queryString(jobFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	function openPreview(j: AdminJob) {
		approveError = null;
		lastPreview = j;
		previewId = j.id;
	}

	async function approve(j: AdminJob) {
		approving = true;
		approveError = null;
		try {
			decided(await decide.mutateAsync({ kind: 'approve', id: j.id }));
			toast.success(m.admin_job_approved({ title: j.title }));
		} catch (err) {
			approveError = adminErrorMessage(err);
		} finally {
			approving = false;
		}
	}

	function decided(j: AdminJob) {
		if (lastPreview?.id === j.id) lastPreview = j;
	}

	/**
	 * Focus once a flag or remove closed its dialog: the open preview, or the queue, since a
	 * removed job's button is gone (and the row too, on a filtered queue).
	 */
	function focusAfterDecision(): HTMLElement | null {
		if (previewId !== null) return document.querySelector('[data-testid="job-preview-sheet"]');
		return document.getElementById('jobs-list') ?? document.getElementById('jobs-results');
	}

	// A page past the end (rows left meanwhile, or a stale link) offers the last page.
	const pastEnd = $derived(
		!!jobs.data && jobs.data.items.length === 0 && jobs.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_jobs_title()} | FINDME</title>
</svelte:head>

{#snippet organization(j: AdminJob)}
	{@const href = jobPublicOrganizationHref(j)}
	{#if href}
		<a
			href={resolve(localized(href))}
			class="text-primary underline underline-offset-2 hover:no-underline"
		>
			{j.organization_name}
		</a>
	{:else}
		<span>{j.organization_name}</span>
	{/if}
{/snippet}

<div class="flex flex-col gap-4">
	<PageHeader title={m.admin_jobs_title()} description={m.admin_jobs_subtitle()} />

	{#if jobs.isError && isRoleRefused(jobs.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-end">
			<div class="flex flex-col gap-2 sm:w-64">
				<Label for="jobs-status">{m.admin_jobs_status()}</Label>
				<NativeSelect
					id="jobs-status"
					value={filter.status ?? ''}
					options={statusOptions}
					onchange={(e) =>
						apply({
							...filter,
							status: (e.currentTarget.value || null) as AdminModerationStatus | null,
							page: 1
						})}
					data-testid="jobs-status"
				/>
			</div>
			{#if filter.organizationId}
				<div class="flex flex-wrap items-center gap-2 text-body-md" data-testid="jobs-org-filter">
					<span>{m.admin_jobs_org_filter({ name: orgName ?? m.admin_jobs_org_selected() })}</span>
					<Button
						variant="outline"
						size="sm"
						onclick={() => apply({ ...filter, organizationId: '', page: 1 })}
					>
						{m.admin_jobs_org_clear()}
					</Button>
				</div>
			{/if}
		</div>

		<section
			id="jobs-results"
			tabindex="-1"
			class="flex min-w-0 flex-col gap-4 outline-none"
			aria-label={m.admin_jobs_title()}
			aria-busy={jobs.isFetching}
		>
			{#if jobs.isPending}
				<Loading variant="table" rows={6} />
			{:else if jobs.isError}
				<ErrorState error={jobs.error} retry={() => jobs.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(jobs.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_jobs_empty_title()}
					description={filtered ? m.admin_empty_filtered() : undefined}
				>
					{#snippet illustration()}<EmptyJobs />{/snippet}
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptyJobFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-body-md text-on-surface-variant" aria-live="polite">
					{m.admin_total({ count: jobs.data.meta.total })}
				</p>
				<Table.Root
					id="jobs-list"
					tabindex={-1}
					class={['block outline-none md:table', jobs.isPlaceholderData && 'opacity-60']}
					data-testid="admin-jobs"
				>
					<Table.Header class="hidden md:table-header-group">
						<Table.Row>
							<Table.Head>{m.admin_job_col_job()}</Table.Head>
							<Table.Head>{m.admin_job_col_moderation()}</Table.Head>
							<Table.Head>{m.admin_job_col_status()}</Table.Head>
							<Table.Head>{m.admin_job_col_created()}</Table.Head>
							<Table.Head class="text-right">{m.admin_job_col_actions()}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body
						class="flex flex-col gap-3 md:table-row-group max-md:[&_tr:last-child]:border"
					>
						{#each items as j (j.id)}
							<Table.Row
								class={[
									'flex flex-col gap-2 rounded-shape-lg border border-outline-variant p-3 md:table-row md:rounded-none md:border-x-0 md:p-0',
									j.id === previewId && 'bg-secondary-container/40'
								]}
								data-testid="admin-job-row"
							>
								<Table.Cell class="p-0 whitespace-normal md:max-w-96 md:px-3 md:py-2">
									<span class="flex min-w-0 flex-col gap-0.5">
										<span class="text-title-sm break-words">{j.title}</span>
										<span class="text-body-sm text-on-surface-variant">
											{@render organization(j)}
											· {employmentLabel(j.employment_type)}{j.location_city
												? ` · ${j.location_city}`
												: ''}
										</span>
										{#if j.moderation_reason}
											<span class="line-clamp-2 text-body-sm break-words">
												<span class="text-on-surface-variant">{m.admin_job_reason()}:</span>
												{j.moderation_reason}
											</span>
										{/if}
									</span>
								</Table.Cell>
								<Table.Cell class="p-0 md:px-3 md:py-2">
									<Badge
										variant={statusTone('moderation', j.moderation_status)}
										data-testid="job-moderation"
									>
										{moderationLabel(j.moderation_status)}
									</Badge>
								</Table.Cell>
								<Table.Cell class="p-0 md:px-3 md:py-2">
									<Badge variant={statusTone('job', j.status)}>{statusLabel(j.status)}</Badge>
								</Table.Cell>
								<Table.Cell
									class="p-0 text-body-sm whitespace-normal text-on-surface-variant md:px-3 md:py-2 md:whitespace-nowrap"
								>
									<!-- The list is newest first by creation (ADR-0029 §5), so the created date shows.
									     The column header names it in the table; the stacked card says it. -->
									<span class="md:hidden">
										{m.admin_job_created({ date: formatDateTime(j.created_at, locale) })}
									</span>
									<span class="max-md:hidden">{formatDateTime(j.created_at, locale)}</span>
								</Table.Cell>
								<Table.Cell class="p-0 md:px-3 md:py-2">
									<div class="flex flex-wrap items-center gap-2 md:flex-nowrap md:justify-end">
										<!-- The visible label starts the accessible name (WCAG 2.5.3). -->
										<Button
											variant={j.id === previewId ? 'default' : 'tonal'}
											size="sm"
											aria-label={m.admin_job_preview_open({ title: j.title })}
											aria-haspopup="dialog"
											onclick={() => openPreview(j)}
											data-testid="job-preview"
										>
											<EyeIcon aria-hidden="true" />
											{m.admin_job_preview()}
										</Button>
										{#if canRemove(j)}
											<Button
												variant="outline"
												size="sm"
												aria-haspopup="dialog"
												onclick={() => (removing = j)}
												data-testid="job-remove"
											>
												{canFlag(j) ? m.admin_job_remove() : m.admin_job_action_remove()}
											</Button>
										{/if}
									</div>
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
				<Pager
					page={filter.page}
					total={jobs.data.meta.total_pages}
					focusTarget="#jobs-list"
					onchange={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>

<Sheet.Root
	open={previewId !== null}
	onOpenChange={(open) => {
		if (!open) previewId = null;
	}}
>
	<Sheet.Content
		class="overflow-y-auto data-[side=right]:w-[calc(100%-2rem)] data-[side=right]:sm:max-w-lg"
		data-testid="job-preview-sheet"
	>
		{#if preview}
			{@const j = preview}
			<Sheet.Header class="pr-14">
				<Sheet.Title class="text-title-lg break-words">{j.title}</Sheet.Title>
				<Sheet.Description>
					{j.organization_name} · {employmentLabel(j.employment_type)}{j.location_city
						? ` · ${j.location_city}`
						: ''}
				</Sheet.Description>
			</Sheet.Header>
			<div class="flex flex-col gap-4 px-4 text-body-md">
				<div class="flex flex-wrap items-center gap-2">
					<Badge variant={statusTone('moderation', j.moderation_status)}>
						{moderationLabel(j.moderation_status)}
					</Badge>
					<Badge variant={statusTone('job', j.status)}>{statusLabel(j.status)}</Badge>
				</div>
				<p class="text-body-sm text-on-surface-variant">
					{m.admin_job_created({ date: formatDateTime(j.created_at, locale) })}
					{#if j.moderated_at}
						· {m.admin_job_moderated({ date: formatDateTime(j.moderated_at, locale) })}
					{/if}
				</p>
				<div class="flex flex-wrap items-center gap-x-4 gap-y-2 text-body-md">
					{@render organization(j)}
					{#if filter.organizationId !== j.organization_id}
						<Button
							variant="ghost"
							size="sm"
							onclick={() => {
								previewId = null;
								apply({ ...filter, organizationId: j.organization_id, page: 1 });
							}}
						>
							{m.admin_jobs_org_only()}
						</Button>
					{/if}
				</div>
				{#if j.moderation_reason}
					<p class="break-words whitespace-pre-line">
						<span class="text-on-surface-variant">{m.admin_job_reason()}:</span>
						{j.moderation_reason}
					</p>
				{/if}
				<section class="flex flex-col gap-1" aria-labelledby="job-preview-description">
					<h3 id="job-preview-description" class="text-title-sm">
						{m.admin_job_preview_description()}
					</h3>
					<p class="break-words whitespace-pre-line" data-testid="job-preview-description">
						{j.description}
					</p>
				</section>
				<section class="flex flex-col gap-1" aria-labelledby="job-preview-requirements">
					<h3 id="job-preview-requirements" class="text-title-sm">
						{m.admin_job_preview_requirements()}
					</h3>
					<p class="break-words whitespace-pre-line">
						{j.requirements ?? m.admin_job_preview_no_requirements()}
					</p>
				</section>
			</div>
			<Sheet.Footer>
				<FormAlert message={approveError} />
				{#if canApprove(j)}
					<p class="text-body-sm text-on-surface-variant">{m.admin_job_preview_hint()}</p>
				{/if}
				<div class="flex flex-wrap justify-end gap-2">
					<Sheet.Close>
						{#snippet child({ props })}
							<Button variant="outline" {...props}>{m.common_close()}</Button>
						{/snippet}
					</Sheet.Close>
					{#if canRemove(j)}
						<Button
							variant="outline"
							aria-haspopup="dialog"
							onclick={() => (removing = j)}
							data-testid="preview-remove"
						>
							{canFlag(j) ? m.admin_job_remove() : m.admin_job_action_remove()}
						</Button>
					{/if}
					{#if canApprove(j)}
						<Button disabled={approving} onclick={() => approve(j)} data-testid="job-approve">
							{approving ? m.admin_job_approving() : m.admin_job_approve()}
						</Button>
					{/if}
				</div>
			</Sheet.Footer>
		{/if}
	</Sheet.Content>
</Sheet.Root>

<JobRemoveDialog bind:job={removing} onDecided={decided} focusAfter={focusAfterDecision} />
