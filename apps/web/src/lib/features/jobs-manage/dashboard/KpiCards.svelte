<script lang="ts" module>
	/**
	 * One KPI card's source: its value once known, whether it is loading or failed, and how to
	 * retry. A card whose value the contract does not give (`hidden`, or no value once loaded) is
	 * not drawn at all.
	 */
	export interface Kpi {
		id: string;
		label: string;
		/** Unlocalized path of the list the card counts. */
		href: string;
		value: number | 'unlimited' | undefined;
		pending: boolean;
		failed: boolean;
		hidden?: boolean;
		retry: () => unknown;
	}
</script>

<script lang="ts">
	import { resolve } from '$app/paths';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';

	/**
	 * The KPI row of the employer dashboard (design doc §B.9): each card is a link to the list it
	 * counts, its number in `display-lg` with tabular figures. While loading it keeps its size;
	 * a failed card offers a retry in place of a number. The cards drawn fill their row: one row
	 * of equal cards from 1024px, two per row below it with a last odd card across the row.
	 */
	let { cards }: { cards: Kpi[] } = $props();

	const numbers = new Intl.NumberFormat(getLocale() === 'en' ? 'en-US' : 'id-ID');
	const headingId = $props.id();
	const shown = $derived(
		cards.filter((c) => !c.hidden && (c.pending || c.failed || c.value !== undefined))
	);
</script>

<section aria-labelledby={headingId}>
	<h2 id={headingId} class="sr-only">{m.employer_dash_kpi_title()}</h2>
	<ul
		aria-labelledby={headingId}
		class="grid grid-cols-2 gap-3 sm:gap-4 lg:auto-cols-fr lg:grid-flow-col lg:grid-cols-none"
	>
		{#each shown as card (card.id)}
			<li
				class="flex min-h-36 flex-col gap-2 rounded-shape-xl bg-surface-container-low p-4 max-lg:last:odd:col-span-2 sm:p-5"
				data-testid="kpi-{card.id}"
			>
				{#if card.pending}
					<span class="text-label-lg text-on-surface-variant">{card.label}</span>
					<Skeleton class="h-14 w-20" />
				{:else if card.failed}
					<span class="text-label-lg text-on-surface-variant">{card.label}</span>
					<p class="text-body-md text-on-surface-variant">{m.state_error_title()}</p>
					<Button variant="outline" size="sm" class="mt-auto w-fit" onclick={() => card.retry()}>
						{m.state_error_retry()}
					</Button>
				{:else if card.value !== undefined}
					<a
						href={resolve(localized(card.href))}
						class="state-layer -m-2 flex h-full flex-col justify-between gap-2 rounded-shape-lg p-2 hover:rounded-shape-xl"
					>
						<span class="text-label-lg text-on-surface-variant">{card.label}</span>
						{#if card.value === 'unlimited'}
							<span data-kpi-value class="text-headline-md text-on-surface">
								{m.employer_dash_kpi_unlimited()}
							</span>
						{:else}
							<span
								data-kpi-value
								class="text-display-lg text-on-surface tabular-nums max-sm:text-display-md"
							>
								{numbers.format(card.value)}
							</span>
						{/if}
					</a>
				{/if}
			</li>
		{/each}
	</ul>
</section>
