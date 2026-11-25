<script lang="ts">
	import type { Snippet } from 'svelte';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { m } from '#lib/paraglide/messages.js';

	type Variant = 'lines' | 'list' | 'card' | 'detail' | 'table';

	let {
		rows = 3,
		label = m.state_loading(),
		variant = 'lines',
		loading = true,
		children
	}: {
		/** Lines, list items, cards or table rows to draw. */
		rows?: number;
		/** What assistive tech hears while loading. */
		label?: string;
		/** The shape of the content that is coming, so the layout does not jump. */
		variant?: Variant;
		/** While true the region is busy and shows the skeleton; then it shows `children`. */
		loading?: boolean;
		children?: Snippet;
	} = $props();

	const count = $derived(Math.max(1, Math.floor(rows)));
	const items = $derived(Array.from({ length: count }, (_, i) => i));
	const tableColumns = [0, 1, 2, 3];
</script>

<div aria-busy={loading ? 'true' : undefined} data-loading-variant={variant}>
	{#if loading}
		<div role="status" aria-live="polite" class="sr-only">{label}</div>
		<div aria-hidden="true">
			{#if variant === 'list'}
				<ul class="flex flex-col gap-2">
					{#each items as i (i)}
						<li
							class="flex items-center gap-3 rounded-shape-md bg-surface-container-low p-3"
							data-skeleton="item"
						>
							<Skeleton class="size-10 shrink-0 rounded-shape-full" />
							<div class="flex flex-1 flex-col gap-2">
								<Skeleton class="h-4 w-1/2" />
								<Skeleton class="h-3 w-3/4" />
							</div>
						</li>
					{/each}
				</ul>
			{:else if variant === 'card'}
				<div class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
					{#each items as i (i)}
						<div
							class="flex flex-col gap-3 rounded-shape-md bg-surface-container-low p-4"
							data-skeleton="card"
						>
							<div class="flex items-center gap-3">
								<Skeleton class="size-12 shrink-0 rounded-shape-lg" />
								<div class="flex flex-1 flex-col gap-2">
									<Skeleton class="h-4 w-3/4" />
									<Skeleton class="h-3 w-1/2" />
								</div>
							</div>
							<Skeleton class="h-3 w-full" />
							<Skeleton class="h-3 w-5/6" />
							<div class="flex gap-2">
								<Skeleton class="h-6 w-16 rounded-shape-sm" />
								<Skeleton class="h-6 w-20 rounded-shape-sm" />
							</div>
						</div>
					{/each}
				</div>
			{:else if variant === 'detail'}
				<div class="flex flex-col gap-6" data-skeleton="detail">
					<div class="flex items-center gap-4">
						<Skeleton class="size-16 shrink-0 rounded-shape-lg" />
						<div class="flex flex-1 flex-col gap-2">
							<Skeleton class="h-7 w-2/3" />
							<Skeleton class="h-4 w-1/3" />
						</div>
					</div>
					<div class="flex flex-wrap gap-2">
						<Skeleton class="h-6 w-20 rounded-shape-sm" />
						<Skeleton class="h-6 w-24 rounded-shape-sm" />
						<Skeleton class="h-6 w-16 rounded-shape-sm" />
					</div>
					<div class="flex flex-col gap-3">
						{#each items as i (i)}
							<Skeleton class="h-4 {i === count - 1 ? 'w-2/3' : 'w-full'}" />
						{/each}
					</div>
				</div>
			{:else if variant === 'table'}
				<div
					class="flex flex-col overflow-hidden rounded-shape-md bg-surface-container-low"
					data-skeleton="table"
				>
					<div class="grid grid-cols-4 gap-4 bg-surface-container px-4 py-3">
						{#each tableColumns as c (c)}
							<Skeleton class="h-4 w-2/3" />
						{/each}
					</div>
					{#each items as i (i)}
						<div class="grid grid-cols-4 gap-4 border-t border-outline-variant px-4 py-3">
							{#each tableColumns as c (c)}
								<Skeleton class="h-4 {c === 0 ? 'w-full' : 'w-1/2'}" />
							{/each}
						</div>
					{/each}
				</div>
			{:else}
				<div class="flex flex-col gap-3">
					{#each items as i (i)}
						<Skeleton class="h-5 {i === count - 1 ? 'w-2/3' : 'w-full'}" data-skeleton="line" />
					{/each}
				</div>
			{/if}
		</div>
	{:else}
		{@render children?.()}
	{/if}
</div>
