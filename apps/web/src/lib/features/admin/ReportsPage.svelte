<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { reasonLabel, targetLabel } from '#lib/features/report/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AdminPager from './AdminPager.svelte';
	import { isRoleRefused } from './errors';
	import { reportStatusLabel, reportStatusVariant } from './labels';
	import {
		emptyReportFilter,
		parseReportFilter,
		queryString,
		REPORT_STATUSES,
		REPORT_TARGET_TYPES,
		reportActions,
		reportFilterToSearch,
		reportTargetHref
	} from './params';
	import { createReportsQuery } from './queries';
	import ResolveReportDialog from './ResolveReportDialog.svelte';
	import type { AdminReport, ReportFilter, ReportStatus, ReportTargetType } from './types';

	/**
	 * The report queue (FR-714, FR-715): reports newest first, filtered by status and target
	 * type, each with its review/resolve dialog. The filters live in the URL query.
	 */
	const filter = $derived(parseReportFilter(page.url.searchParams));
	const reports = createReportsQuery(() => filter);
	const items = $derived(reports.data?.items ?? []);
	const locale = $derived(getLocale());
	const filtered = $derived(filter.status !== null || filter.targetType !== null);
	let resolving = $state<AdminReport | null>(null);
	let resolver = $state<ReturnType<typeof ResolveReportDialog> | null>(null);

	function apply(f: ReportFilter) {
		goto(resolve(localized('/admin/reports' + queryString(reportFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	const pastEnd = $derived(
		!!reports.data &&
			reports.data.items.length === 0 &&
			reports.data.meta.total > 0 &&
			filter.page > 1
	);
</script>

<svelte:head>
	<title>{m.admin_reports_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.admin_reports_title()}</h1>
		<p class="text-muted-foreground">{m.admin_reports_subtitle()}</p>
	</div>

	{#if reports.isError && isRoleRefused(reports.error)}
		<Forbidden />
	{:else}
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:w-2/3">
			<div class="flex flex-col gap-2">
				<Label for="reports-status">{m.admin_reports_status()}</Label>
				<select
					id="reports-status"
					class={selectClass}
					value={filter.status ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							status: (e.currentTarget.value || null) as ReportStatus | null,
							page: 1
						})}
					data-testid="reports-status"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each REPORT_STATUSES as s (s)}
						<option value={s}>{reportStatusLabel(s)}</option>
					{/each}
				</select>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="reports-target">{m.admin_reports_target()}</Label>
				<select
					id="reports-target"
					class={selectClass}
					value={filter.targetType ?? ''}
					onchange={(e) =>
						apply({
							...filter,
							targetType: (e.currentTarget.value || null) as ReportTargetType | null,
							page: 1
						})}
					data-testid="reports-target"
				>
					<option value="">{m.admin_filter_all()}</option>
					{#each REPORT_TARGET_TYPES as t (t)}
						<option value={t}>{targetLabel(t)}</option>
					{/each}
				</select>
			</div>
		</div>

		<section class="flex min-w-0 flex-col gap-4" aria-live="polite" aria-busy={reports.isFetching}>
			{#if reports.isPending}
				<Loading rows={6} />
			{:else if reports.isError}
				<ErrorState error={reports.error} retry={() => reports.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet action()}
						<Button
							variant="outline"
							onclick={() =>
								apply({ ...filter, page: Math.max(reports.data?.meta.total_pages ?? 1, 1) })}
						>
							{m.admin_page_out_action()}
						</Button>
					{/snippet}
				</Empty>
			{:else if items.length === 0}
				<Empty
					title={m.admin_reports_empty_title()}
					description={filtered ? m.admin_empty_filtered() : undefined}
				>
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptyReportFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-sm text-muted-foreground">
					{m.admin_total({ count: reports.data.meta.total })}
				</p>
				<ul class={['flex flex-col gap-3', reports.isPlaceholderData && 'opacity-60']}>
					{#each items as r (r.id)}
						{@const href = reportTargetHref(r.target_type, r.target_id)}
						<li
							class="flex min-w-0 flex-col gap-3 rounded-xl border p-4"
							data-testid="admin-report-row"
						>
							<div class="flex flex-wrap items-center gap-2">
								<Badge variant={reportStatusVariant(r.status)} data-testid="report-status">
									{reportStatusLabel(r.status)}
								</Badge>
								<Badge variant="outline">{targetLabel(r.target_type)}</Badge>
								<span class="font-semibold">{reasonLabel(r.reason)}</span>
							</div>
							<p class="text-sm break-all text-muted-foreground">
								{m.admin_report_target_id()}:
								{#if href}
									<a href={resolve(localized(href))} class="text-primary hover:underline">
										{r.target_id}
									</a>
								{:else}
									<span class="font-mono">{r.target_id}</span>
								{/if}
							</p>
							{#if r.description}
								<p class="text-sm break-words whitespace-pre-line">{r.description}</p>
							{/if}
							<p class="text-xs text-muted-foreground">
								{m.admin_report_created({ date: formatDateTime(r.created_at, locale) })}
								{#if r.resolved_at}
									· {m.admin_report_resolved_at({ date: formatDateTime(r.resolved_at, locale) })}
								{/if}
							</p>
							{#if r.resolution_note}
								<p class="text-sm break-words whitespace-pre-line" data-testid="report-note">
									<span class="text-muted-foreground">{m.admin_report_note()}:</span>
									{r.resolution_note}
								</p>
							{/if}
							{#if reportActions(r).length > 0}
								<div class="flex justify-end">
									<Button onclick={() => resolver?.start(r)} data-testid="report-resolve">
										{m.admin_report_resolve()}
									</Button>
								</div>
							{/if}
						</li>
					{/each}
				</ul>
				<AdminPager
					page={filter.page}
					total={reports.data.meta.total_pages}
					onpage={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>

<ResolveReportDialog bind:this={resolver} bind:report={resolving} />
