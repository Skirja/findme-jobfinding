<script lang="ts">
	import { blocks } from './text';

	/**
	 * A job description or requirements text (plain text, API §6.6): blank lines split
	 * paragraphs and lines starting with "- " become bullets. Rendered as text, never as HTML.
	 */
	let { text }: { text: string } = $props();
	const parts = $derived(blocks(text));
</script>

<div class="flex flex-col gap-3 text-sm leading-relaxed">
	{#each parts as part, i (i)}
		{#if part.kind === 'list'}
			<ul class="list-disc space-y-1 pl-5">
				{#each part.items as item, k (k)}
					<li>{item}</li>
				{/each}
			</ul>
		{:else}
			<p class="whitespace-pre-line">{part.text}</p>
		{/if}
	{/each}
</div>
