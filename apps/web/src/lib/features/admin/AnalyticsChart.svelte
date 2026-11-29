<script lang="ts">
	import 'layerchart/shadcn-svelte.css';
	import { Axis, Html } from 'layerchart/html';
	import { LineChart } from 'layerchart/svg';
	import { formatDate } from '#lib/features/billing/format.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { formatCount, formatMetricValue, metricLabel } from './labels';
	import { chartPoints, type ChartPoint } from './params';
	import type { PlatformAnalytics } from './types';

	/**
	 * The daily series of one metric (FR-716, UI-23: LayerChart). A day without stats is a gap
	 * in the line, not a zero. The same values are listed in a table for screen readers.
	 *
	 * The axes are drawn in an HTML layer over the SVG marks, and each tick label has the page
	 * background of its own: its contrast (NFR-302) is then decided by its own colors. Text
	 * inside or over the `<svg>` has no such background (axe reports it as an image node).
	 * LayerChart trims the label box to the cap height; the padding makes the box cover the
	 * whole glyphs again, ascenders and descenders included. A date label ("1 Nov") keeps to one
	 * line (`!` beats LayerChart's inline `white-space: pre-wrap`), so it stays inside the bottom
	 * padding.
	 */
	let { analytics }: { analytics: PlatformAnalytics } = $props();

	const tickLabel = 'bg-background px-0.5 py-1 whitespace-nowrap! text-foreground';

	const locale = $derived(getLocale());
	const points = $derived(chartPoints(analytics.series));
	const label = $derived(metricLabel(analytics.metric));
</script>

<figure class="flex flex-col gap-3" data-testid="analytics-chart">
	<figcaption class="sr-only">{label}</figcaption>
	<div class="h-72 w-full" aria-hidden="true">
		<LineChart
			data={points}
			x="date"
			y="value"
			series={[{ key: 'value', label, color: 'var(--color-primary)' }]}
			props={{ spline: { defined: (d: ChartPoint) => d.value !== null } }}
			axis={false}
			padding={{ left: 56, bottom: 24, right: 16, top: 8 }}
		>
			{#snippet aboveContext()}
				<Html pointerEvents={false}>
					<Axis
						placement="left"
						format={(v: number) => formatCount(v, locale)}
						classes={{ tickLabel }}
					/>
					<Axis
						placement="bottom"
						format={(d: Date) =>
							d.toLocaleDateString(locale, {
								day: 'numeric',
								month: 'short'
							})}
						classes={{ tickLabel }}
					/>
				</Html>
			{/snippet}
		</LineChart>
	</div>
	<table class="sr-only">
		<thead>
			<tr>
				<th scope="col">{m.admin_analytics_col_date()}</th>
				<th scope="col">{label}</th>
			</tr>
		</thead>
		<tbody>
			{#each analytics.series as p (p.date)}
				<tr>
					<th scope="row">{formatDate(p.date, locale)}</th>
					<td>{formatMetricValue(analytics.metric, p.value, locale)}</td>
				</tr>
			{/each}
		</tbody>
	</table>
</figure>
