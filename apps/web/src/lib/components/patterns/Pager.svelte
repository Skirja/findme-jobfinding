<script lang="ts">
	import { tick } from 'svelte';
	import ChevronLeftIcon from '@lucide/svelte/icons/chevron-left';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.js';
	import { focusAndReveal, type FocusTarget } from './focus';
	import { clampPage, pageItems } from './pager';

	let {
		page,
		total,
		onchange,
		focusTarget,
		label = m.common_pager_label(),
		class: className
	}: {
		/** The current page, 1-based. */
		page: number;
		/** The number of pages; the pager renders nothing for one page or fewer. */
		total: number;
		/** Called with the chosen page; the owner updates its state (usually the URL). */
		onchange: (page: number) => void;
		/** Focused and scrolled into view after a change, usually the results heading. */
		focusTarget?: FocusTarget;
		/** The accessible name of the navigation landmark. */
		label?: string;
		class?: string;
	} = $props();

	const current = $derived(clampPage(page, total));
	const items = $derived(pageItems(current, total));

	async function go(next: number) {
		const target = clampPage(next, total);
		if (target === current) return;
		onchange(target);
		await tick();
		focusAndReveal(focusTarget);
	}
</script>

{#if total > 1}
	<nav aria-label={label} class={cn('flex items-center justify-between gap-2', className)}>
		<Button
			variant="outline"
			class="max-sm:min-w-11"
			disabled={current <= 1}
			onclick={() => go(current - 1)}
		>
			<ChevronLeftIcon aria-hidden="true" />
			<span class="max-sm:sr-only">{m.common_pager_prev()}</span>
		</Button>

		<span class="text-label-lg text-on-surface-variant sm:hidden">
			{m.common_pager_status({ page: current, total })}
		</span>

		<ul class="flex items-center gap-1 max-sm:hidden">
			{#each items as item, i (item === 'ellipsis' ? `ellipsis-${i}` : item)}
				<li>
					{#if item === 'ellipsis'}
						<span
							class="flex min-w-10 items-center justify-center text-on-surface-variant"
							aria-hidden="true"
							data-pager-ellipsis
						>
							…
						</span>
					{:else}
						<Button
							variant={item === current ? 'secondary' : 'ghost'}
							class={cn(
								'min-w-10 tabular-nums',
								item === current && 'bg-secondary-container text-on-secondary-container'
							)}
							aria-label={m.common_pager_page({ page: item })}
							aria-current={item === current ? 'page' : undefined}
							onclick={() => go(item)}
						>
							{item}
						</Button>
					{/if}
				</li>
			{/each}
		</ul>

		<Button
			variant="outline"
			class="max-sm:min-w-11"
			disabled={current >= total}
			onclick={() => go(current + 1)}
		>
			<span class="max-sm:sr-only">{m.common_pager_next()}</span>
			<ChevronRightIcon aria-hidden="true" />
		</Button>
	</nav>
{/if}
