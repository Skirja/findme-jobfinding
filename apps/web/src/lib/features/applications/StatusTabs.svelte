<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { m } from '#lib/paraglide/messages.js';
	import { STATUSES, statusLabel } from './status';
	import type { ApplicationStatus } from './types';

	/**
	 * All + one tab per application status, as an M3 connected button group (design doc §B.8):
	 * the chosen one is a pill with a check, the others keep small inner corners. Choosing one
	 * calls `onChoose`; the owner keeps the choice in the URL (`?status=`, seeker-08). Every
	 * button is at least 44px tall below `sm` (seeker-09).
	 */
	let {
		value,
		onChoose
	}: { value: ApplicationStatus | null; onChoose: (s: ApplicationStatus | null) => void } =
		$props();

	const tabs: (ApplicationStatus | null)[] = [null, ...STATUSES];
</script>

<div
	class="-mx-1 flex max-w-full gap-0.5 overflow-x-auto px-1 py-1"
	role="group"
	aria-label={m.apps_filter_status()}
	data-testid="status-tabs"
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
			{s === null ? m.apps_tab_all() : statusLabel(s)}
		</button>
	{/each}
</div>
