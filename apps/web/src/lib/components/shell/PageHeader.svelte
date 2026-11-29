<script lang="ts">
	import type { Snippet } from 'svelte';
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import type { LocalizedPath } from '#lib/nav.js';

	/**
	 * The heading block of a page (ADR-0037 decision 7, design doc §B.2): the page's only `<h1>`
	 * as `text-headline-lg`, an optional description, secondary actions, and a back link whose
	 * `href` comes from `backHref(fallback)` (#lib/url-state), so it restores the list's query.
	 */
	let {
		title,
		description,
		actions,
		back
	}: {
		title: string;
		description?: string;
		actions?: Snippet;
		back?: { href: string; label: string };
	} = $props();
</script>

<div class="flex flex-col gap-4 pb-6 sm:flex-row sm:items-end sm:justify-between">
	<div class="flex min-w-0 flex-col gap-2">
		{#if back}
			<a
				href={resolve(back.href as LocalizedPath)}
				class="state-layer -ml-3 inline-flex min-h-10 w-fit items-center gap-2 rounded-shape-full px-3 text-label-lg text-primary max-sm:min-h-11"
			>
				<ArrowLeftIcon class="size-[18px]" aria-hidden="true" />
				{back.label}
			</a>
		{/if}
		<h1 class="text-headline-lg text-pretty text-on-surface">{title}</h1>
		{#if description}
			<p class="max-w-prose text-body-lg text-on-surface-variant">{description}</p>
		{/if}
	</div>
	{#if actions}
		<div class="flex flex-wrap items-center gap-2 sm:justify-end lg:max-w-[60%] lg:shrink-0">
			{@render actions()}
		</div>
	{/if}
</div>
