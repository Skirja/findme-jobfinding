<script lang="ts">
	import type { Snippet } from 'svelte';

	/**
	 * The empty state of one profile section (seeker-07): a short line and the action that fills
	 * it, compact so an empty section does not push the next ones far down the page.
	 */
	let { title, description, action }: { title: string; description?: string; action?: Snippet } =
		$props();
</script>

<div
	class="flex flex-col items-start gap-3 rounded-shape-lg bg-surface-container-low p-4 sm:flex-row sm:items-center sm:justify-between"
>
	<div class="flex min-w-0 flex-col gap-1">
		<p class="text-title-sm text-on-surface">{title}</p>
		{#if description}
			<p class="text-body-md text-on-surface-variant">{description}</p>
		{/if}
	</div>
	{@render action?.()}
</div>
