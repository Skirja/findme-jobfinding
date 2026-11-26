<script lang="ts">
	import XIcon from '@lucide/svelte/icons/x';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { FilterChip } from './chips';

	/**
	 * The active filters as input chips (design doc §B.4, audit public-08): the count, one chip per
	 * filter with its own 24px remove button (44px target, TDD §7.6) and "clear all". The owner
	 * changes the URL; `ref` lets it put focus back on a chip after one is removed.
	 */
	let {
		chips,
		onremove,
		onclear,
		ref = $bindable(null)
	}: {
		chips: FilterChip[];
		onremove: (chip: FilterChip, index: number) => void;
		onclear: () => void;
		ref?: HTMLElement | null;
	} = $props();

	function expose(node: HTMLElement) {
		ref = node;
		return () => (ref = null);
	}
</script>

{#if chips.length > 0}
	<div
		{@attach expose}
		role="group"
		aria-label={m.search_active_filters()}
		class="flex flex-wrap items-center gap-x-3 gap-y-4"
	>
		<span class="text-label-lg text-on-surface-variant">
			{m.search_active_count({ count: chips.length })}
		</span>
		<ul class="flex min-w-0 flex-wrap items-center gap-x-2 gap-y-4">
			{#each chips as chip, i (chip.key)}
				<!-- The label wraps instead of being cut: at 320px a salary range or a long city name
				     stays readable in full (WCAG 1.4.10). -->
				<li
					class="inline-flex min-h-8 max-w-full min-w-0 items-center gap-1 rounded-shape-sm bg-secondary-container py-1 pr-1 pl-3 text-label-lg text-on-secondary-container"
				>
					<span class="min-w-0 wrap-anywhere">{chip.label}</span>
					<Button
						variant="ghost"
						size="icon-chip"
						class="text-on-secondary-container"
						aria-label={m.search_chip_remove({ label: chip.label })}
						data-chip-remove
						onclick={() => onremove(chip, i)}
					>
						<XIcon aria-hidden="true" />
					</Button>
				</li>
			{/each}
		</ul>
		<Button variant="ghost" size="sm" class="text-primary" onclick={onclear}>
			{m.search_clear_chips()}
		</Button>
	</div>
{/if}
