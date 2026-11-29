<script lang="ts">
	import { EmptyInbox, EmptySearch } from '#lib/components/illustrations/index.js';
	import { statusTone } from '#lib/design/status-tone.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import { formatDateTime } from '#lib/features/billing/format.js';
	import { reasonLabel } from '#lib/features/report/labels.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { isRoleRefused } from './errors';
	import { reportStatusLabel, reportTypeLabel } from './labels';
	import {
		emptyReportFilter,
		parseReportFilter,
		queryString,
		REPORT_ALL,
		REPORT_STATUSES,
		REPORT_TARGET_TYPES,
		reportActions,
		reportFilterNarrowed,
		reportFilterToSearch,
		reportTarget
	} from './params';
	import { createReportsQuery } from './queries';
	import ResolveReportDialog from './ResolveReportDialog.svelte';
	import type { AdminReport, ReportFilter, ReportStatus, ReportTargetType } from './types';

	/**
	 * The report queue (FR-714, FR-715, design doc §B.14): a dense table of reports, newest
	 * first, opening on "Menunggu" (campus-admin-07). Every target shows with its label and link,
	 * resolved by the server from the owning service (H-11); the detail sheet shows the whole
	 * report and leads to the resolve dialog. The filters live in the URL query.
	 */
	const filter = $derived(parseReportFilter(page.url.searchParams));
	const reports = createReportsQuery(() => filter);
	const items = $derived(reports.data?.items ?? []);
	const locale = $derived(getLocale());
	const filtered = $derived(reportFilterNarrowed(filter));
	let resolving = $state<AdminReport | null>(null);
	let resolver = $state<ReturnType<typeof ResolveReportDialog> | null>(null);

	// The report in the detail sheet: from the current page, or as the sheet opened it or as the
	// server answered a resolve. A resolved report leaves the default "Menunggu" queue, and the
	// sheet must then show the decision, not the snapshot it opened with.
	let detailId = $state<string | null>(null);
	let lastDetail = $state<AdminReport | null>(null);
	const detail = $derived.by(() => {
		const listed = items.find((r) => r.id === detailId);
		if (!listed) return lastDetail;
		return lastDetail?.id === listed.id && lastDetail.updated_at > listed.updated_at
			? lastDetail
			: listed;
	});

	const statusOptions = $derived([
		{ value: REPORT_ALL, label: m.admin_filter_all() },
		...REPORT_STATUSES.map((s) => ({ value: s, label: reportStatusLabel(s) }))
	]);
	const targetOptions = $derived([
		{ value: '', label: m.admin_filter_all() },
		...REPORT_TARGET_TYPES.map((t) => ({ value: t, label: reportTypeLabel(t) }))
	]);

	function apply(f: ReportFilter) {
		goto(resolve(localized('/admin/reports' + queryString(reportFilterToSearch(f)))), {
			reset: f.page !== filter.page
		});
	}

	function openDetail(r: AdminReport) {
		lastDetail = r;
		detailId = r.id;
	}

	function resolved(r: AdminReport) {
		if (lastDetail?.id === r.id) lastDetail = r;
	}

	/**
	 * Focus once a resolve closed its dialog: the open sheet, or the queue, since the row's
	 * "Tangani" is gone (and the row too, on the "Menunggu" queue).
	 */
	function focusAfterResolve(): HTMLElement | null {
		if (detailId !== null) return document.querySelector('[data-testid="report-sheet"]');
		return document.getElementById('reports-list') ?? document.getElementById('reports-results');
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

{#snippet target(r: AdminReport)}
	{@const t = reportTarget(r)}
	<span class="flex min-w-0 flex-col">
		<span class="text-label-md text-on-surface-variant">{reportTypeLabel(r.target_type)}</span>
		{#if t.href}
			<a
				href={resolve(localized(t.href))}
				class={[
					'w-fit break-words text-primary underline-offset-2 hover:underline',
					t.muted && 'italic'
				]}
			>
				{t.label}
			</a>
		{:else}
			<span class={['break-words', t.muted && 'text-on-surface-variant italic']}>{t.label}</span>
		{/if}
	</span>
{/snippet}

<div class="flex flex-col gap-4">
	<PageHeader title={m.admin_reports_title()} description={m.admin_reports_subtitle()} />

	{#if reports.isError && isRoleRefused(reports.error)}
		<Forbidden />
	{:else}
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:w-2/3">
			<div class="flex flex-col gap-2">
				<Label for="reports-status">{m.admin_reports_status()}</Label>
				<NativeSelect
					id="reports-status"
					value={filter.status ?? REPORT_ALL}
					options={statusOptions}
					onchange={(e) => {
						const v = e.currentTarget.value;
						apply({
							...filter,
							status: v === REPORT_ALL ? null : (v as ReportStatus),
							page: 1
						});
					}}
					data-testid="reports-status"
				/>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="reports-target">{m.admin_reports_target()}</Label>
				<NativeSelect
					id="reports-target"
					value={filter.targetType ?? ''}
					options={targetOptions}
					onchange={(e) =>
						apply({
							...filter,
							targetType: (e.currentTarget.value || null) as ReportTargetType | null,
							page: 1
						})}
					data-testid="reports-target"
				/>
			</div>
		</div>

		<section
			id="reports-results"
			tabindex="-1"
			class="flex min-w-0 flex-col gap-4 outline-none"
			aria-label={m.admin_reports_title()}
			aria-busy={reports.isFetching}
		>
			{#if reports.isPending}
				<Loading variant="table" rows={6} />
			{:else if reports.isError}
				<ErrorState error={reports.error} retry={() => reports.refetch()} />
			{:else if pastEnd}
				<Empty title={m.admin_page_out_title()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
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
					{#snippet illustration()}<EmptyInbox />{/snippet}
					{#snippet action()}
						{#if filtered}
							<Button variant="outline" onclick={() => apply(emptyReportFilter())}>
								{m.admin_filter_reset()}
							</Button>
						{/if}
					{/snippet}
				</Empty>
			{:else}
				<p class="text-body-md text-on-surface-variant" aria-live="polite">
					{m.admin_total({ count: reports.data.meta.total })}
				</p>
				<Table.Root
					id="reports-list"
					tabindex={-1}
					class={['block outline-none md:table', reports.isPlaceholderData && 'opacity-60']}
					data-testid="admin-reports"
				>
					<Table.Header class="hidden md:table-header-group">
						<Table.Row>
							<Table.Head>{m.admin_report_col_status()}</Table.Head>
							<Table.Head>{m.admin_report_col_target()}</Table.Head>
							<Table.Head>{m.admin_report_col_reason()}</Table.Head>
							<Table.Head>{m.admin_report_col_created()}</Table.Head>
							<Table.Head class="text-right">{m.admin_report_col_actions()}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body
						class="flex flex-col gap-3 md:table-row-group max-md:[&_tr:last-child]:border"
					>
						{#each items as r (r.id)}
							{@const label = reportTarget(r).label}
							<Table.Row
								class={[
									'flex flex-col gap-2 rounded-shape-lg border border-outline-variant p-3 md:table-row md:rounded-none md:border-x-0 md:p-0',
									r.id === detailId && 'bg-secondary-container/40'
								]}
								data-testid="admin-report-row"
							>
								<Table.Cell class="p-0 md:w-32 md:px-3 md:py-2">
									<Badge variant={statusTone('report', r.status)} data-testid="report-status">
										{reportStatusLabel(r.status)}
									</Badge>
								</Table.Cell>
								<Table.Cell class="p-0 whitespace-normal md:max-w-64 md:px-3 md:py-2">
									{@render target(r)}
								</Table.Cell>
								<Table.Cell class="p-0 whitespace-normal md:max-w-80 md:px-3 md:py-2">
									<span class="flex min-w-0 flex-col gap-0.5">
										<span class="text-title-sm">{reasonLabel(r.reason)}</span>
										{#if r.description}
											<span class="line-clamp-2 text-body-sm break-words text-on-surface-variant">
												{r.description}
											</span>
										{/if}
										{#if r.resolution_note}
											<span class="line-clamp-2 text-body-sm break-words" data-testid="report-note">
												<span class="text-on-surface-variant">{m.admin_report_note()}:</span>
												{r.resolution_note}
											</span>
										{/if}
									</span>
								</Table.Cell>
								<Table.Cell
									class="p-0 text-body-sm whitespace-normal text-on-surface-variant md:px-3 md:py-2 md:whitespace-nowrap"
								>
									<!-- The column header names the date in the table; the stacked card says it. -->
									<span class="md:hidden">
										{m.admin_report_created({ date: formatDateTime(r.created_at, locale) })}
									</span>
									<span class="max-md:hidden">{formatDateTime(r.created_at, locale)}</span>
								</Table.Cell>
								<Table.Cell class="p-0 md:px-3 md:py-2">
									<div class="flex flex-wrap items-center gap-2 md:flex-nowrap md:justify-end">
										<!-- The visible label starts the accessible name (WCAG 2.5.3). -->
										<Button
											variant="outline"
											size="sm"
											aria-label={m.admin_report_detail_open({ target: label })}
											aria-haspopup="dialog"
											onclick={() => openDetail(r)}
											data-testid="report-detail"
										>
											{m.admin_report_detail()}
										</Button>
										{#if reportActions(r).length > 0}
											<Button
												size="sm"
												aria-label={m.admin_report_resolve_open({ target: label })}
												aria-haspopup="dialog"
												onclick={() => resolver?.start(r)}
												data-testid="report-resolve"
											>
												{m.admin_report_resolve()}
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
					total={reports.data.meta.total_pages}
					focusTarget="#reports-list"
					onchange={(p) => apply({ ...filter, page: p })}
				/>
			{/if}
		</section>
	{/if}
</div>

<Sheet.Root
	open={detailId !== null}
	onOpenChange={(open) => {
		if (!open) detailId = null;
	}}
>
	<Sheet.Content
		class="overflow-y-auto data-[side=right]:w-[calc(100%-2rem)] data-[side=right]:sm:max-w-md"
		data-testid="report-sheet"
	>
		<Sheet.Header class="pr-14">
			<Sheet.Title class="text-title-lg">{m.admin_report_detail_title()}</Sheet.Title>
			{#if detail}
				<Sheet.Description>
					{reportTypeLabel(detail.target_type)} · {reasonLabel(detail.reason)}
				</Sheet.Description>
			{/if}
		</Sheet.Header>
		{#if detail}
			{@const t = reportTarget(detail)}
			<dl class="flex flex-col gap-4 px-4 text-body-md">
				<div class="flex flex-col gap-1">
					<dt class="text-label-lg text-on-surface-variant">{m.admin_report_col_target()}</dt>
					<dd class="flex flex-col gap-1">
						{#if t.href}
							<a
								href={resolve(localized(t.href))}
								class="inline-flex w-fit items-center gap-1 text-title-md break-words text-primary underline-offset-2 hover:underline"
							>
								{t.label}
								<ExternalLinkIcon class="size-4 shrink-0" aria-hidden="true" />
							</a>
						{:else}
							<span class={['text-title-md break-words', t.muted && 'text-on-surface-variant']}>
								{t.label}
							</span>
						{/if}
						<span class="font-mono text-body-sm break-all text-on-surface-variant">
							{m.admin_report_target_id()}: {detail.target_id}
						</span>
					</dd>
				</div>
				<div class="flex flex-col gap-1">
					<dt class="text-label-lg text-on-surface-variant">{m.admin_report_col_status()}</dt>
					<dd>
						<Badge variant={statusTone('report', detail.status)}>
							{reportStatusLabel(detail.status)}
						</Badge>
					</dd>
				</div>
				<div class="flex flex-col gap-1">
					<dt class="text-label-lg text-on-surface-variant">{m.admin_report_description()}</dt>
					<dd class="break-words whitespace-pre-line">
						{detail.description ?? m.admin_report_no_description()}
					</dd>
				</div>
				<div class="flex flex-col gap-1">
					<dt class="text-label-lg text-on-surface-variant">{m.admin_report_col_created()}</dt>
					<dd>
						{formatDateTime(detail.created_at, locale)}
						{#if detail.resolved_at}
							· {m.admin_report_resolved_at({ date: formatDateTime(detail.resolved_at, locale) })}
						{/if}
					</dd>
				</div>
				{#if detail.resolution_note}
					<div class="flex flex-col gap-1">
						<dt class="text-label-lg text-on-surface-variant">{m.admin_report_note()}</dt>
						<dd class="break-words whitespace-pre-line">{detail.resolution_note}</dd>
					</div>
				{/if}
			</dl>
			<Sheet.Footer class="flex-row flex-wrap justify-end">
				<Sheet.Close>
					{#snippet child({ props })}
						<Button variant="outline" {...props}>{m.common_close()}</Button>
					{/snippet}
				</Sheet.Close>
				{#if reportActions(detail).length > 0}
					{@const shown = detail}
					<Button aria-haspopup="dialog" onclick={() => resolver?.start(shown)}>
						{m.admin_report_resolve()}
					</Button>
				{/if}
			</Sheet.Footer>
		{/if}
	</Sheet.Content>
</Sheet.Root>

<ResolveReportDialog
	bind:this={resolver}
	bind:report={resolving}
	onResolved={resolved}
	focusAfter={focusAfterResolve}
/>
