<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Card from '#lib/components/ui/card/index.js';

	let {
		title,
		description,
		children,
		footer
	}: { title: string; description?: string; children: Snippet; footer?: Snippet } = $props();
</script>

<svelte:head>
	<title>{title} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="mx-auto w-full max-w-md">
	<Card.Root>
		<Card.Header>
			<h1 class="text-2xl font-extrabold tracking-tight">{title}</h1>
			{#if description}
				<Card.Description>{description}</Card.Description>
			{/if}
		</Card.Header>
		<Card.Content class="flex flex-col gap-5">
			{@render children()}
		</Card.Content>
		{#if footer}
			<Card.Footer class="flex flex-col items-start gap-2 text-sm text-muted-foreground">
				{@render footer()}
			</Card.Footer>
		{/if}
	</Card.Root>
</div>
