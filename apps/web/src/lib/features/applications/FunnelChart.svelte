<script lang="ts">
	import 'layerchart/shadcn-svelte.css';
	import { BarChart } from 'layerchart';
	import { m } from '#lib/paraglide/messages.js';
	import { STATUSES, statusLabel } from './status';
	import type { StatusCounts } from './types';

	/**
	 * The hiring funnel by current status (UI-23: LayerChart). The same numbers are listed in
	 * a table for screen readers and as the chart's text alternative.
	 */
	let { counts }: { counts: StatusCounts } = $props();

	const rows = $derived(STATUSES.map((s) => ({ label: statusLabel(s), count: counts[s] })));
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
			padding={{ left: 96, bottom: 24, right: 16 }}
		/>
	</div>
	<table class="sr-only">
		<thead>
			<tr>
				<th scope="col">{m.apps_col_status()}</th>
				<th scope="col">{m.analytics_applications()}</th>
			</tr>
		</thead>
		<tbody>
			{#each rows as r (r.label)}
				<tr>
					<th scope="row">{r.label}</th>
					<td>{r.count}</td>
				</tr>
			{/each}
		</tbody>
	</table>
</figure>
