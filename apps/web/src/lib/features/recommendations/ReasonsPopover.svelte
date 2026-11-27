<script lang="ts">
	import CircleCheckIcon from '@lucide/svelte/icons/circle-check';
	import InfoIcon from '@lucide/svelte/icons/info';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	/**
	 * Why a job was recommended (FR-603, ADR-0025 §11), in a popover. It is the browser's own
	 * popover (`popover` + `popovertarget`): the browser gives it the top layer, light dismiss,
	 * Escape, `aria-expanded` on the button and a place in the tab order right after it, so the
	 * page carries no popover library code for this one use (TC-UX-704 bundle budget). Where
	 * CSS anchor positioning is supported it opens under the button; elsewhere the browser
	 * centres it.
	 */
	let { reasons }: { reasons: string[] } = $props();

	const uid = $props.id();
	const popoverId = `rec-why-${uid}`;
	const titleId = `rec-why-title-${uid}`;
	const anchor = `--rec-why-${uid}`;
</script>

<button
	type="button"
	popovertarget={popoverId}
	class={buttonVariants({ variant: 'ghost', size: 'sm', class: 'min-h-11 sm:min-h-8' })}
	style:anchor-name={anchor}
	data-testid="rec-why"
>
	<InfoIcon class="size-4" aria-hidden="true" />
	{m.rec_why()}
</button>
<div
	id={popoverId}
	popover="auto"
	role="dialog"
	aria-labelledby={titleId}
	style:position-anchor={anchor}
	class="w-80 max-w-[calc(100vw-2rem)] flex-col gap-2.5 rounded-shape-lg bg-surface-container p-3 text-body-md text-on-surface shadow-e2 outline-hidden open:flex supports-[position-area:bottom]:inset-auto supports-[position-area:bottom]:m-0 supports-[position-area:bottom]:mt-1 supports-[position-area:bottom]:[position-area:bottom_span-right] supports-[position-area:bottom]:[position-try-fallbacks:flip-block,flip-inline]"
>
	<p id={titleId} class="text-title-sm text-on-surface">{m.rec_why_title()}</p>
	{#if reasons.length === 0}
		<p class="text-sm text-muted-foreground">{m.rec_why_none()}</p>
	{:else}
		<ul class="flex flex-col gap-2 text-sm" data-testid="rec-reasons">
			{#each reasons as reason (reason)}
				<li class="flex gap-2">
					<CircleCheckIcon class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
					<span>{reason}</span>
				</li>
			{/each}
		</ul>
	{/if}
</div>
