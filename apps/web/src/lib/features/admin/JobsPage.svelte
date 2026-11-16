<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { toast } from 'svelte-sonner';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { employmentLabel, statusLabel } from '#lib/features/jobs-manage/labels.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AdminPager from './AdminPager.svelte';
	import { adminErrorMessage, isRoleRefused } from './errors';
	import JobRemoveDialog from './JobRemoveDialog.svelte';
	import { moderationLabel, moderationVariant } from './labels';
	import {
		canApprove,
		canFlag,
		canRemove,
		emptyJobFilter,
		jobFilterToSearch,
		MODERATION_STATUSES,
		parseJobFilter,
		queryString
	} from './params';
	import { createAdminJobsQuery, createJobDecision } from './queries';
	import type { AdminJob, AdminModerationStatus, JobFilter } from './types';

	/**
	 * The job moderation queue (FR-711..FR-713): jobs newest first, filtered by moderation
	 * status and organization, with approve and flag/remove. The filters live in the URL query.
	 */
	const filter = $derived(parseJobFilter(page.url.searchParams));
	const jobs = createAdminJobsQuery(() => filter);
	const decide = createJobDecision();
	const items = $derived(jobs.data?.items ?? []);
	const locale = $derived(getLocale());
	let removing = $state<AdminJob | null>(null);
	let approving = $state<string | null>(null);
	// The last failed approval, shown on its row.
	let rowError = $state<{ id: string; message: string } | null>(null);
	const filtered = $derived(filter.status !== null || filter.organizationId !== '');
	const orgName = $derived(
		filter.organizationId
			? (items.find((j) => j.organization_id === filter.organizationId)?.organization_name ?? null)
			: null
	);

	function apply(f: JobFilter) {
		goto(resolve(localized('/admin/jobs' + queryString(jobFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	async function approve(j: AdminJob) {
		approving = j.id;
		rowError = null;
		try {
			await decide.mutateAsync({ kind: 'approve', id: j.id });
			toast.success(m.admin_job_approved({ title: j.title }));
		} catch (err) {
			rowError = { id: j.id, message: adminErrorMessage(err) };
		} finally {
			approving = null;
		}
	}

	// A page past the end (rows left meanwhile, or a stale link) offers the last page.
	const pastEnd = $derived(
		!!jobs.data && jobs.data.items.length === 0 && jobs.data.meta.total > 0 && filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_jobs_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_jobs_title()}</h1>
		<p class="text-muted-foreground">{m.admin_jobs_subtitle()}</p>
	</div>

	{#if jobs.isError && isRoleRefused(jobs.error)}
		<Forbidden />
	{:else}
		<div class="flex flex-col gap-3 sm:flex-row sm:items-end">
			<div class="flex flex-col gap-2 sm:w-64">
				<Label for="jobs-status">{m.admin_jobs_status()}</Label>
				<select
					id="jobs-status"
					class={selectClass}
					value={filter.status ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							status: (e.currentTarget.value || null) as AdminModerationStatus | null,
							page: 1
						})}
					data-testid="jobs-status"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each MODERATION_STATUSES as s (s)}
						<option value={s}>{moderationLabel(s)}</option>
					{/each}
				</select>
			</div>
			{#if filter.organizationId}
				<div class="flex flex-wrap items-center gap-2 text-sm" data-testid="jobs-org-filter">
					<span>{m.admin_jobs_org_filter({ name: orgName ?? filter.organizationId })}</span>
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

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={jobs.isFetching}>
			{#if jobs.isPending}
				<Loading rows={6} />
			{:else if jobs.isError}
				<ErrorState error={jobs.error} retry={() => jobs.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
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
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptyJobFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: jobs.data.meta.total })}
				</p>
				<ul class={['flex flex-col gap-3', jobs.isPlaceholderData && 'opacity-60']}>
					{#each items as j (j.id)}
						<li
							class="flex min-w-0 flex-col gap-3 rounded-xl border p-4"
							data-testid="admin-job-row"
						>
							<div class="flex flex-col gap-1">
								<div class="flex flex-wrap items-center gap-2">
									<h2 class="font-semibold break-words">{j.title}</h2>
									<Badge
										variant={moderationVariant(j.moderation_status)}
										data-testid="job-moderation"
									>
										{moderationLabel(j.moderation_status)}
									</Badge>
									<Badge variant="outline">{statusLabel(j.status)}</Badge>
								</div>
								<p class="text-sm text-muted-foreground">
									<a
										href={resolve(
											localized(
												'/admin/jobs' +
													queryString(
														jobFilterToSearch({
															...filter,
															organizationId: j.organization_id,
															page: 1
														})
													)
											)
										)}
										class="text-primary underline underline-offset-2 hover:no-underline"
									>
										{j.organization_name}
									</a>
									· {employmentLabel(j.employment_type)}{j.location_city
										? ` · ${j.location_city}`
										: ''}
								</p>
								<p class="text-xs text-muted-foreground">
									<!-- The list is newest first by creation (ADR-0029 §5), so the created date shows. -->
									{m.admin_job_created({ date: formatDateTime(j.created_at, locale) })}
									{#if j.moderated_at}
										· {m.admin_job_moderated({ date: formatDateTime(j.moderated_at, locale) })}
									{/if}
								</p>
							</div>
							{#if j.moderation_reason}
								<p class="text-sm break-words whitespace-pre-line">
									<span class="text-muted-foreground">{m.admin_job_reason()}:</span>
									{j.moderation_reason}
								</p>
							{/if}
							{#if rowError?.id === j.id}
								<FormAlert message={rowError.message} />
							{/if}
							{#if canApprove(j) || canRemove(j)}
								<div class="flex flex-wrap justify-end gap-2">
									{#if canRemove(j)}
										<Button
											variant="outline"
											onclick={() => (removing = j)}
											data-testid="job-remove"
										>
											{canFlag(j) ? m.admin_job_remove() : m.admin_job_action_remove()}
										</Button>
									{/if}
									{#if canApprove(j)}
										<Button
											disabled={approving !== null}
											onclick={() => approve(j)}
											data-testid="job-approve"
										>
											{approving === j.id ? m.admin_saving() : m.admin_job_approve()}
										</Button>
									{/if}
								</div>
							{/if}
						</li>
					{/each}
				</ul>
				<AdminPager
					page={filter.page}
					total={jobs.data.meta.total_pages}
					onpage={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>

<JobRemoveDialog bind:job={removing} />
