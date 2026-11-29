<script lang="ts">
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Forbidden, Loading } from '#lib/components/state/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import AnalyticsChart from './AnalyticsChart.svelte';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { isRoleRefused } from './errors';
	import { formatMetricValue, metricLabel } from './labels';
	import {
		ANALYTICS_MAX_DAYS,
		analyticsFilterToSearch,
		analyticsRangeError,
		isDay,
		METRICS,
		parseAnalyticsFilter,
		queryString,
		todayUTC
	} from './params';
	import { createAnalyticsQuery } from './queries';
	import type { AnalyticsFilter, AnalyticsMetric } from './types';

	/**
	 * Platform analytics (FR-716): one metric over a UTC day range (30 days by default), as a
	 * line chart with its total. The filters live in the URL query; a range the server would
	 * refuse is explained and not sent.
	 */
	const today = todayUTC();
	const filter = $derived(parseAnalyticsFilter(page.url.searchParams, today));
	const rangeError = $derived(analyticsRangeError(filter, today));
	const analytics = createAnalyticsQuery(
		() => filter,
		() => rangeError === null
	);
	const locale = $derived(getLocale());
	const hasData = $derived(analytics.data?.series.some((p) => p.value !== null) ?? false);
	const missingDays = $derived(analytics.data?.series.filter((p) => p.value === null).length ?? 0);

	const rangeMessage = $derived(
		rangeError === 'order'
			? m.admin_analytics_err_order()
			: rangeError === 'future'
				? m.admin_analytics_err_future()
				: rangeError === 'too_long'
					? m.admin_analytics_err_long({ max: ANALYTICS_MAX_DAYS })
					: null
	);

	function apply(f: AnalyticsFilter) {
		goto(resolve(localized('/admin/analytics' + queryString(analyticsFilterToSearch(f, today)))), {
			replace: true,
			reset: false
		});
	}

	function setDay(key: 'start' | 'end', v: string) {
		if (isDay(v)) apply({ ...filter, [key]: v });
	}
</script>

<svelte:head>
	<title>{m.admin_analytics_title()} | FINDME</title>
</svelte:head>

<div class="flex flex-col gap-6">
	<PageHeader title={m.admin_analytics_title()} description={m.admin_analytics_subtitle()} />

	{#if analytics.isError && isRoleRefused(analytics.error)}
		<Forbidden />
	{:else}
		<div class="grid grid-cols-1 gap-3 sm:grid-cols-3">
			<div class="flex flex-col gap-2">
				<Label for="analytics-metric">{m.admin_analytics_metric()}</Label>
				<NativeSelect
					id="analytics-metric"
					value={filter.metric}
					onchange={(e) => apply({ ...filter, metric: e.currentTarget.value as AnalyticsMetric })}
					data-testid="analytics-metric"
				>
					{#each METRICS as metric (metric)}
						<option value={metric}>{metricLabel(metric)}</option>
					{/each}
				</NativeSelect>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="analytics-start">{m.admin_analytics_start()}</Label>
				<Input
					id="analytics-start"
					type="date"
					max={today}
					value={filter.start}
					onchange={(e) => setDay('start', e.currentTarget.value)}
					aria-invalid={rangeError !== null}
					data-testid="analytics-start"
				/>
			</div>
			<div class="flex flex-col gap-2">
				<Label for="analytics-end">{m.admin_analytics_end()}</Label>
				<Input
					id="analytics-end"
					type="date"
					max={today}
					value={filter.end}
					onchange={(e) => setDay('end', e.currentTarget.value)}
					aria-invalid={rangeError !== null}
					data-testid="analytics-end"
				/>
			</div>
		</div>
		<p class="text-xs text-muted-foreground">{m.admin_analytics_utc()}</p>

		<section
			class="flex min-w-0 flex-col gap-4"
			aria-live="polite"
			aria-busy={analytics.isFetching}
		>
			{#if rangeMessage}
				<FormAlert message={rangeMessage} />
			{:else if analytics.isPending}
				<Loading variant="card" rows={6} />
			{:else if analytics.isError}
				<ErrorState error={analytics.error} retry={() => analytics.refetch()} />
			{:else}
				{@const a = analytics.data}
				<div class="flex flex-col gap-1 rounded-xl border p-4" data-testid="analytics-total">
					<span class="text-sm text-muted-foreground">
						{m.admin_analytics_total({ metric: metricLabel(a.metric) })}
					</span>
					<span class="text-2xl font-bold tabular-nums">
						{formatMetricValue(a.metric, a.total, locale)}
					</span>
				</div>
				{#if !hasData}
					<Empty
						title={m.admin_analytics_empty_title()}
						description={m.admin_analytics_empty_body()}
					>
						{#snippet illustration()}<EmptySearch />{/snippet}
					</Empty>
				{:else}
					<AnalyticsChart analytics={a} />
					{#if missingDays > 0}
						<p class="text-xs text-muted-foreground" data-testid="analytics-gaps">
							{m.admin_analytics_gaps({ count: missingDays })}
						</p>
					{/if}
				{/if}
			{/if}
		</section>
	{/if}
</div>
