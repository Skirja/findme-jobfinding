<script lang="ts">
	import type { Snippet } from 'svelte';
	import { tick } from 'svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import { cn } from '#lib/utils.js';
	import { m } from '#lib/paraglide/messages.js';
	import type { DashboardCard, HiddenCards } from './hidden.svelte';

	/**
	 * One dismissible card of the seeker dashboard (UI-27, ADR-0038 rule 5): a titled region
	 * with a "Sembunyikan" button whose name includes the card's title. After hiding, focus moves
	 * to the dashboard's "show hidden cards" button (`restoreId`) so it is never lost.
	 */
	let {
		card,
		title,
		hidden,
		restoreId,
		class: className,
		children
	}: {
		card: DashboardCard;
		title: string;
		hidden: HiddenCards;
		restoreId?: string;
		class?: string;
		children: Snippet;
	} = $props();

	const headingId = $props.id();

	async function hide() {
		hidden.hide(card);
		await tick();
		if (restoreId) document.getElementById(restoreId)?.focus();
	}
</script>

<section
	aria-labelledby={headingId}
	data-dashboard-card={card}
	class={cn('flex flex-col gap-4 rounded-shape-xl bg-surface-container-low p-5', className)}
>
	<div class="flex items-start justify-between gap-2">
		<h2 id={headingId} class="text-title-lg text-on-surface">{title}</h2>
		<Button variant="ghost" size="sm" class="-mt-1 -mr-2 shrink-0" onclick={hide}>
			<span>{m.seeker_dash_hide()}</span> <span class="sr-only">{title}</span>
		</Button>
	</div>
	{@render children()}
</section>
