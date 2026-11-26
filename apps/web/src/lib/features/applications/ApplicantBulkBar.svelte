<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { statusLabel } from './status';
	import type { TargetStatus } from './types';

	/**
	 * The floating toolbar of the selected applicants (FR-339, design doc §B.10 and §Z
	 * "floating toolbar"): it sticks under the top app bar (`top-(--header-h)`,
	 * design-system-03), offers only the statuses every selected applicant can move to, and
	 * hands the choice to the owner, which confirms it in `StatusConfirmDialog` before anything
	 * is sent (H-08). While it shows, its height joins the document's top scroll padding, so a
	 * row focused above the fold scrolls into view below it instead of under it (WCAG 2.4.11).
	 */
	let {
		count,
		targets,
		busy,
		onApply,
		onClear
	}: {
		count: number;
		targets: TargetStatus[];
		busy: boolean;
		onApply: (status: TargetStatus) => void;
		onClear: () => void;
	} = $props();

	let target = $state<TargetStatus | ''>('');
	// A target no longer valid for the new selection is dropped.
	const chosen = $derived(target !== '' && targets.includes(target) ? target : '');
	const options = $derived(targets.map((t) => ({ value: t, label: statusLabel(t) })));

	// Its offset under the top app bar (top-[calc(var(--header-h)+0.5rem)]), its height and a gap.
	const clearUnderBar: Attachment<HTMLElement> = (node) => {
		const root = document.documentElement;
		const apply = () => {
			const height = Math.ceil(node.getBoundingClientRect().height);
			root.style.scrollPaddingTop = `calc(var(--header-h) + 0.5rem + ${height}px + 0.5rem)`;
		};
		apply();
		const observer = new ResizeObserver(apply);
		observer.observe(node);
		return () => {
			observer.disconnect();
			root.style.removeProperty('scroll-padding-top');
		};
	};
</script>

<div
	{@attach clearUnderBar}
	class="sticky top-[calc(var(--header-h)+0.5rem)] z-20 flex flex-col gap-2 rounded-shape-xl bg-surface-container-high p-3 text-on-surface shadow-e3 sm:flex-row sm:items-center sm:rounded-shape-full sm:px-4"
	role="group"
	aria-label={m.apps_bulk_toolbar()}
	data-testid="bulk-bar"
>
	<span class="text-label-lg" aria-live="polite">{m.apps_selected({ count })}</span>
	<div class="flex flex-1 flex-col gap-2 sm:flex-row sm:items-center sm:justify-end">
		{#if targets.length === 0}
			<span class="text-body-md text-on-surface-variant">{m.apps_bulk_no_common()}</span>
		{:else}
			<NativeSelect
				class="sm:w-56"
				value={chosen}
				placeholder={m.apps_bulk_choose()}
				{options}
				onchange={(e) => (target = e.currentTarget.value as TargetStatus | '')}
				aria-label={m.apps_bulk_status()}
				data-testid="bulk-status"
			/>
			<Button
				size="sm"
				disabled={chosen === '' || busy}
				onclick={() => {
					if (chosen !== '') onApply(chosen);
				}}
				data-testid="bulk-apply"
			>
				{m.apps_bulk_apply()}
			</Button>
		{/if}
		<Button size="sm" variant="ghost" onclick={onClear}>{m.apps_bulk_clear()}</Button>
	</div>
</div>
