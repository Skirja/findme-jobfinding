<script lang="ts">
	import { EmptyJobs } from '#lib/components/illustrations/index.js';
	import ChartColumnIcon from '@lucide/svelte/icons/chart-column';
	import { resolve } from '$app/paths';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Table from '#lib/components/ui/table/index.js';
	import {
		createMyOrganizationQuery,
		isNoOrganization
	} from '#lib/features/organization/queries.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { urlState } from '#lib/url-state.svelte.js';
	import { isNoAnalyticsPlan } from './errors';
	import FunnelChart from './FunnelChart.svelte';
	import { analyticsParams } from './list-params';
	import { isCalendarDay, validRange } from './params';
	import {
		createFunnelQuery,
		createListingsQuery,
		createOrganizationAnalyticsQuery
	} from './queries';

	/**
	 * Employer analytics (UI-05, UI-23; ADR-0020): organization totals, the hiring funnel by
	 * status and listing performance in a date range. Metrics nothing records yet are shown as
	 * "not tracked yet", never as 0; a "—" (nothing to compute yet) is explained under the
	 * numbers (employer-19). The range lives in the URL (`?start&end`, H-02); a reversed range is
	 * shown as an error and never sent. A plan without analytics sees the upgrade prompt.
	 */
	const org = createMyOrganizationQuery();
	const totals = createOrganizationAnalyticsQuery();
	const view = urlState(analyticsParams);
	// The bounds of the URL; a day that does not exist (2026-02-30) reads as no bound.
	const urlStart = $derived(isCalendarDay(view.values.start) ? view.values.start : '');
	const urlEnd = $derived(isCalendarDay(view.values.end) ? view.values.end : '');
	// The range as sent: a reversed one in the URL (an edited link) is not sent either.
	const range = $derived(
		validRange({ start: urlStart, end: urlEnd })
			? { start: urlStart, end: urlEnd }
			: { start: '', end: '' }
	);
	// The typed bounds; the URL replaces them whenever it changes (reset, back, a shared link).
	let start = $derived(urlStart);
	let end = $derived(urlEnd);
	const funnel = createFunnelQuery(() => range);
	const listings = createListingsQuery(() => range);
	const locale = getLocale();
	const numbers = new Intl.NumberFormat(locale === 'en' ? 'en-US' : 'id-ID', {
		maximumFractionDigits: 1
	});

	const draftValid = $derived(validRange({ start, end }));
	const upsell = $derived(
		isNoAnalyticsPlan(totals.error) ||
			isNoAnalyticsPlan(funnel.error) ||
			isNoAnalyticsPlan(listings.error)
	);

	// A "—" is on screen: an unknown time to hire, conversion or listing time to hire.
	const showsDash = $derived(
		funnel.data?.avg_time_to_hire_days === null ||
			(listings.data ?? []).some((r) => r.conversion_rate === null || r.time_to_hire_days === null)
	);

	function commit() {
		if (validRange({ start, end }))
			void view.set({ start: start || undefined, end: end || undefined });
	}

	function reset() {
		start = '';
		end = '';
		void view.set({ start: undefined, end: undefined });
	}

	function num(v: number): string {
		return numbers.format(v);
	}
</script>

<svelte:head>
	<title>{m.analytics_title()} | FINDME</title>
</svelte:head>

{#snippet notTracked()}
	<span class="text-body-md text-on-surface-variant" data-testid="not-tracked"
		>{m.analytics_not_tracked()}</span
	>
{/snippet}

<div class="flex flex-col gap-6">
	<PageHeader title={m.analytics_title()} description={m.analytics_subtitle()} />

	{#if org.isPending || totals.isPending}
		<Loading variant="card" rows={8} />
	{:else if org.isError && isNoOrganization(org.error)}
		<Empty title={m.jobs_err_no_organization()}>
			{#snippet illustration()}<EmptyJobs />{/snippet}
			{#snippet action()}
				<a href={resolve(localized('/employer/organization'))} class={buttonVariants()}>
					{m.jobs_create_organization()}
				</a>
			{/snippet}
		</Empty>
	{:else if org.isError}
		<ErrorState error={org.error} retry={() => org.refetch()} />
	{:else if upsell}
		<div
			class="flex flex-col items-center gap-3 rounded-shape-lg border border-outline-variant px-6 py-12 text-center"
			data-testid="analytics-upsell"
		>
			<ChartColumnIcon class="size-10 text-on-surface-variant" aria-hidden="true" />
			<h2 class="text-title-lg">{m.analytics_upsell_title()}</h2>
			<p class="max-w-prose text-body-md text-on-surface-variant">{m.analytics_upsell_body()}</p>
			<a href={resolve(localized('/employer/billing'))} class={buttonVariants()}>
				{m.analytics_upsell_cta()}
			</a>
		</div>
	{:else if totals.isError}
		<ErrorState error={totals.error} retry={() => totals.refetch()} />
	{:else if totals.data}
		{@const t = totals.data}
		<section class="flex flex-col gap-3" aria-labelledby="totals-title">
			<h2 id="totals-title" class="text-title-lg">{m.analytics_totals_title()}</h2>
			<dl class="grid grid-cols-2 gap-3 lg:grid-cols-5" data-testid="analytics-totals">
				<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
					<dt class="text-body-md text-on-surface-variant">{m.analytics_total_jobs()}</dt>
					<dd class="text-headline-sm">{num(t.total_jobs)}</dd>
				</div>
				<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
					<dt class="text-body-md text-on-surface-variant">{m.analytics_active_jobs()}</dt>
					<dd class="text-headline-sm">{num(t.active_jobs)}</dd>
				</div>
				<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
					<dt class="text-body-md text-on-surface-variant">{m.analytics_total_applications()}</dt>
					<dd class="text-headline-sm">{num(t.total_applications)}</dd>
				</div>
				<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
					<dt class="text-body-md text-on-surface-variant">{m.analytics_profile_views()}</dt>
					<dd class="text-headline-sm">
						{#if t.profile_views === null}{@render notTracked()}{:else}{num(t.profile_views)}{/if}
					</dd>
				</div>
				<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
					<dt class="text-body-md text-on-surface-variant">{m.analytics_followers()}</dt>
					<dd class="text-headline-sm">
						{#if t.followers === null}{@render notTracked()}{:else}{num(t.followers)}{/if}
					</dd>
				</div>
			</dl>
		</section>

		<section
			class="flex flex-col gap-3 rounded-shape-lg border border-outline-variant p-4"
			aria-labelledby="range-title"
		>
			<h2 id="range-title" class="text-title-md">{m.analytics_range_title()}</h2>
			<div class="flex flex-col gap-3 sm:flex-row sm:items-end">
				<label class="flex flex-col gap-1 text-body-md">
					<span class="text-on-surface-variant">{m.analytics_start()}</span>
					<Input
						type="date"
						value={start}
						max={end || undefined}
						onchange={(e) => {
							start = e.currentTarget.value;
							commit();
						}}
						data-testid="analytics-start"
					/>
				</label>
				<label class="flex flex-col gap-1 text-body-md">
					<span class="text-on-surface-variant">{m.analytics_end()}</span>
					<Input
						type="date"
						value={end}
						min={start || undefined}
						onchange={(e) => {
							end = e.currentTarget.value;
							commit();
						}}
						aria-invalid={!draftValid}
						aria-describedby="range-error"
						data-testid="analytics-end"
					/>
				</label>
				<Button variant="outline" onclick={reset} disabled={!start && !end}>
					{m.analytics_reset()}
				</Button>
			</div>
			<p
				id="range-error"
				class="text-body-md text-destructive"
				role="alert"
				data-testid="range-error"
			>
				{#if !draftValid}{m.analytics_v_range()}{/if}
			</p>
			<p class="text-body-sm text-on-surface-variant">{m.analytics_range_hint()}</p>
		</section>

		<section class="flex flex-col gap-3" aria-labelledby="funnel-title">
			<h2 id="funnel-title" class="text-title-lg">{m.analytics_funnel_title()}</h2>
			{#if funnel.isPending}
				<Loading variant="card" rows={4} />
			{:else if funnel.isError}
				<ErrorState error={funnel.error} retry={() => funnel.refetch()} />
			{:else if funnel.data}
				{@const f = funnel.data}
				<dl class="grid grid-cols-2 gap-3 lg:grid-cols-3" data-testid="analytics-funnel">
					<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
						<dt class="text-body-md text-on-surface-variant">{m.analytics_total_applications()}</dt>
						<dd class="text-headline-sm">{num(f.total_applications)}</dd>
					</div>
					<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
						<dt class="text-body-md text-on-surface-variant">{m.analytics_avg_time_to_hire()}</dt>
						<dd class="text-headline-sm">
							{f.avg_time_to_hire_days === null
								? '—'
								: m.analytics_days({
										value: num(f.avg_time_to_hire_days),
										count: f.avg_time_to_hire_days
									})}
						</dd>
					</div>
					<div class="flex flex-col gap-1 rounded-shape-lg border border-outline-variant p-4">
						<dt class="text-body-md text-on-surface-variant">{m.analytics_sources()}</dt>
						<dd class="text-headline-sm">
							{#if f.source_breakdown === null}{@render notTracked()}{:else}
								<span class="text-body-md">
									{m.analytics_source_search()}: {num(f.source_breakdown.search)} ·
									{m.analytics_source_recommendation()}: {num(f.source_breakdown.recommendation)} ·
									{m.analytics_source_direct()}: {num(f.source_breakdown.direct_link)}
								</span>
							{/if}
						</dd>
					</div>
				</dl>
				{#if f.total_applications === 0}
					<Empty title={m.analytics_funnel_empty()} headingLevel={3} />
				{:else}
					<div class="rounded-shape-lg border border-outline-variant p-4">
						<FunnelChart counts={f.by_status} total={f.total_applications} />
					</div>
				{/if}
			{/if}
		</section>

		<section class="flex flex-col gap-3" aria-labelledby="listings-title">
			<h2 id="listings-title" class="text-title-lg">{m.analytics_listings_title()}</h2>
			{#if listings.isPending}
				<Loading variant="card" rows={4} />
			{:else if listings.isError}
				<ErrorState error={listings.error} retry={() => listings.refetch()} />
			{:else if listings.data && listings.data.length === 0}
				<Empty title={m.analytics_listings_empty()} headingLevel={3} />
			{:else if listings.data}
				<Table.Root data-testid="analytics-listings">
					<Table.Header>
						<Table.Row>
							<Table.Head>{m.analytics_col_job()}</Table.Head>
							<Table.Head class="text-right">{m.analytics_col_views()}</Table.Head>
							<Table.Head class="text-right">{m.analytics_col_clicks()}</Table.Head>
							<Table.Head class="text-right">{m.analytics_applications()}</Table.Head>
							<Table.Head class="text-right">{m.analytics_col_conversion()}</Table.Head>
							<Table.Head class="text-right">{m.analytics_col_time_to_hire()}</Table.Head>
						</Table.Row>
					</Table.Header>
					<Table.Body>
						{#each listings.data as r (r.job_id)}
							<Table.Row data-testid="analytics-listing-row">
								<Table.Cell class="max-w-64 truncate font-medium">
									<a
										class="hover:underline"
										href={resolve(localized(`/employer/applicants/${r.job_id}`))}>{r.job_title}</a
									>
								</Table.Cell>
								<Table.Cell class="text-right">{num(r.views)}</Table.Cell>
								<Table.Cell class="text-right">
									{#if r.clicks === null}{@render notTracked()}{:else}{num(r.clicks)}{/if}
								</Table.Cell>
								<Table.Cell class="text-right">{num(r.applications)}</Table.Cell>
								<Table.Cell class="text-right">
									{r.conversion_rate === null ? '—' : `${num(r.conversion_rate)}%`}
								</Table.Cell>
								<Table.Cell class="text-right">
									{r.time_to_hire_days === null
										? '—'
										: m.analytics_days({
												value: num(r.time_to_hire_days),
												count: r.time_to_hire_days
											})}
								</Table.Cell>
							</Table.Row>
						{/each}
					</Table.Body>
				</Table.Root>
			{/if}
		</section>

		{#if showsDash}
			<p class="text-body-sm text-on-surface-variant" data-testid="analytics-dash-note">
				{m.analytics_dash_note()}
			</p>
		{/if}
	{/if}
</div>
