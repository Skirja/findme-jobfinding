<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { m } from '#lib/paraglide/messages.js';
	import { statusLabel } from './labels';
	import { JOB_STATUSES } from './list-params';
	import type { JobStatus, MyJobsMeta } from './types';

	/**
	 * "Semua" + one tab per job status with its count (FR-306), as an M3 connected button group:
	 * the chosen one is a pill with a check, the others keep small inner corners. The owner keeps
	 * the choice in the URL (`?status=`, H-02). Every button is at least 44px tall below `sm`.
	 */
	let {
		value,
		counts,
		onChoose
	}: {
		value: JobStatus | null;
		/** Jobs per status, independent of the filter; absent until the first page loads. */
		counts: MyJobsMeta['status_counts'] | undefined;
		onChoose: (s: JobStatus | null) => void;
	} = $props();

	const tabs: (JobStatus | null)[] = [null, ...JOB_STATUSES];

	function count(s: JobStatus | null): number {
		if (!counts) return 0;
		return s === null ? counts.draft + counts.active + counts.closed + counts.expired : counts[s];
	}
</script>

<div
	class="-mx-1 flex max-w-full gap-0.5 overflow-x-auto px-1 py-1"
	role="group"
	aria-label={m.jobs_filter_status()}
	data-testid="job-status-tabs"
>
	{#each tabs as s (s ?? 'all')}
		{@const on = value === s}
		<button
			type="button"
			class={[
				'state-layer inline-flex min-h-10 shrink-0 items-center gap-1.5 px-4 text-label-lg whitespace-nowrap transition-[border-radius] duration-(--dur-spring-fast) ease-spring-fast max-sm:min-h-11',
				on
					? 'rounded-shape-full bg-secondary-container text-on-secondary-container'
					: 'rounded-shape-xs bg-surface-container-high text-on-surface-variant first:rounded-l-shape-full last:rounded-r-shape-full'
			]}
			aria-pressed={on}
			data-status={s ?? 'all'}
			onclick={() => onChoose(s)}
		>
			{#if on}<CheckIcon class="size-4.5" aria-hidden="true" />{/if}
			{s === null ? m.jobs_tab_all() : statusLabel(s)}
			{#if counts}<span class="text-label-md tabular-nums">{count(s)}</span>{/if}
		</button>
	{/each}
</div>
