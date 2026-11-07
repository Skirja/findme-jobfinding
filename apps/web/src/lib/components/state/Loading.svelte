<script lang="ts">
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { m } from '#lib/paraglide/messages.js';

	let { rows = 3, label = m.state_loading() }: { rows?: number; label?: string } = $props();
</script>

<div role="status" aria-live="polite" aria-busy="true" class="flex flex-col gap-3">
	<span class="sr-only">{label}</span>
	{#each { length: rows }, i (i)}
		<Skeleton class="h-5 {i === rows - 1 ? 'w-2/3' : 'w-full'}" />
	{/each}
</div>
