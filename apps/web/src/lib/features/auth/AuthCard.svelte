<script lang="ts">
	import type { Snippet } from 'svelte';
	import * as Card from '#lib/components/ui/card/index.js';
	import AuthBrand from './AuthBrand.svelte';

	/**
	 * The frame of every auth page (design doc §B.15): from 1024px a split layout with the brand
	 * panel beside the form card, below it one column with the card alone. The title is the
	 * page's h1; it takes focus (`tabindex="-1"`) when a page swaps its content in place, such
	 * as register turning into "check your email".
	 */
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

<div class="grid w-full gap-8 lg:grid-cols-2 lg:items-stretch">
	<AuthBrand />
	<div class="mx-auto flex w-full max-w-md flex-col justify-center">
		<Card.Root class="rounded-shape-xl">
			<Card.Header>
				<h1 id="auth-title" tabindex="-1" class="text-headline-sm text-balance outline-none">
					{title}
				</h1>
				{#if description}
					<Card.Description>{description}</Card.Description>
				{/if}
			</Card.Header>
			<Card.Content class="flex flex-col gap-5">
				{@render children()}
			</Card.Content>
			{#if footer}
				<Card.Footer class="flex flex-col items-start gap-2 text-body-sm text-on-surface-variant">
					{@render footer()}
				</Card.Footer>
			{/if}
		</Card.Root>
	</div>
</div>
