<script lang="ts">
	import 'layerchart/shadcn-svelte.css';
	import { BarChart, Bars, Labels } from 'layerchart/svg';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { STATUSES, statusLabel } from './status';
	import type { ApplicationStatus, StatusCounts } from './types';

	/**
	 * The hiring funnel by current status (UI-23: LayerChart; employer-19). Every bar carries its
	 * value and its share of all applications in the range, and the same numbers are listed below
	 * the chart as a table, which is also the chart's text alternative. The share is of the total
	 * by current status: the contract keeps no stage history, so a stage-to-stage conversion would
	 * be a guess.
	 */
	let { counts, total }: { counts: StatusCounts; total: number } = $props();

	const percent = new Intl.NumberFormat(getLocale() === 'en' ? 'en-US' : 'id-ID', {
		style: 'percent',
		maximumFractionDigits: 0
	});
	const numbers = new Intl.NumberFormat(getLocale() === 'en' ? 'en-US' : 'id-ID');

	type Row = {
		status: ApplicationStatus;
		label: string;
		count: number;
		share: string;
		text: string;
	};

	const rows = $derived<Row[]>(
		STATUSES.map((s) => {
			const count = counts[s];
			const share = percent.format(total > 0 ? count / total : 0);
			return {
				status: s,
				label: statusLabel(s),
				count,
				share,
				text: `${numbers.format(count)} · ${share}`
			};
		})
	);
</script>

<figure class="flex flex-col gap-3" data-testid="funnel-chart">
	<figcaption class="sr-only">{m.analytics_funnel_title()}</figcaption>
	<div class="h-64 w-full" aria-hidden="true">
		<BarChart
			data={rows}
			y="label"
			x="count"
			orientation="horizontal"
			series={[{ key: 'count', label: m.analytics_applications(), color: 'var(--color-primary)' }]}
			padding={{ left: 120, bottom: 24, right: 88 }}
		>
			{#snippet marks()}
				<Bars seriesKey="count" radius={4} />
				<Labels
					placement="outside"
					value={(d: Row) => d.text}
					class="fill-on-surface text-label-md"
				/>
			{/snippet}
		</BarChart>
	</div>
	<table class="w-full text-body-md">
		<thead class="text-on-surface-variant">
			<tr>
				<th scope="col" class="py-1 text-left font-medium">{m.apps_col_status()}</th>
				<th scope="col" class="py-1 text-right font-medium">{m.analytics_applications()}</th>
				<th scope="col" class="py-1 text-right font-medium">{m.analytics_funnel_share()}</th>
			</tr>
		</thead>
		<tbody>
			{#each rows as r (r.status)}
				<tr class="border-t border-outline-variant" data-testid="funnel-row">
					<th scope="row" class="py-1 text-left font-normal">{r.label}</th>
					<td class="py-1 text-right font-semibold tabular-nums">{numbers.format(r.count)}</td>
					<td class="py-1 text-right tabular-nums">{r.share}</td>
				</tr>
			{/each}
		</tbody>
	</table>
	<p class="text-body-sm text-on-surface-variant">{m.analytics_funnel_note()}</p>
</figure>
