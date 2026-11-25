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

<!--
	A jump to the section's anchor stops below the sticky top bar and, below lg, the sticky chip
	bar of the profile's section navigation.
-->
<Card.Root
	{id}
	class="scroll-mt-[calc(var(--header-h)+5rem)] lg:scroll-mt-[calc(var(--header-h)+1.5rem)]"
>
	<Card.Header class="flex flex-row flex-wrap items-start justify-between gap-2">
		<div class="flex min-w-0 flex-col gap-1">
			<h2 class="text-title-lg text-on-surface">{title}</h2>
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
