<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Card from '#lib/components/ui/card/index.js';

	let {
		title,
		description,
		action,
		children,
		id
	}: { title: string; description?: string; action?: Snippet; children: Snippet; id?: string } =
		$props();
</script>

<Card.Root {id}>
	<Card.Header class="flex flex-row flex-wrap items-start justify-between gap-2">
		<div class="flex flex-col gap-1">
			<h2 class="text-lg font-semibold">{title}</h2>
			{#if description}
				<Card.Description>{description}</Card.Description>
			{/if}
		</div>
		{@render action?.()}
	</Card.Header>
	<Card.Content>
		{@render children()}
	</Card.Content>
</Card.Root>
