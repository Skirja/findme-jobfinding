<script lang="ts">
	import { m } from '#lib/paraglide/messages.js';
	import { STATUSES, statusLabel } from './status';
	import type { ApplicationStatus } from './types';

	/** All + one tab per application status; choosing one calls `onChoose`. */
	let {
		value,
		onChoose
	}: { value: ApplicationStatus | null; onChoose: (s: ApplicationStatus | null) => void } =
		$props();

	const tabs: (ApplicationStatus | null)[] = [null, ...STATUSES];
</script>

<div
	class="flex gap-1 overflow-x-auto rounded-lg bg-muted p-1"
	role="group"
	aria-label={m.apps_filter_status()}
	data-testid="status-tabs"
>
	{#each tabs as s (s ?? 'all')}
		<button
			type="button"
			class={[
				'shrink-0 rounded-md px-3 py-1.5 text-sm font-medium whitespace-nowrap',
				value === s ? 'bg-background shadow-sm' : 'text-muted-foreground'
			]}
			aria-pressed={value === s}
			data-status={s ?? 'all'}
			onclick={() => onChoose(s)}
		>
			{s === null ? m.apps_tab_all() : statusLabel(s)}
		</button>
	{/each}
</div>
