<script lang="ts">
	import CheckIcon from '@lucide/svelte/icons/check';
	import { untrack } from 'svelte';
	import { on } from 'svelte/events';
	import { SvelteSet } from 'svelte/reactivity';
	import { ProgressShape } from '#lib/components/shape/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { activeSection, type SectionProgress } from './sections';

	/**
	 * The profile's section navigation (design §B.7, seeker-07): a sticky chip bar that scrolls
	 * sideways on compact and medium widths, a sticky side list from lg. A scrollspy marks the
	 * section in view with `aria-current="location"`; a chosen section is current at once. While
	 * the chip bar is stuck under the top bar, a field focused behind it is scrolled clear of it
	 * (WCAG 2.4.11, TDD §7.7).
	 */
	let {
		sections,
		completeness
	}: {
		sections: { id: string; label: string; progress?: SectionProgress }[];
		/** The profile completeness (0–100), shown as a small ring in the side list. */
		completeness: number;
	} = $props();

	/** How long a chosen section stays current while the page scrolls to it. */
	const CHOSEN_MS = 1000;

	let active = $state<string | null>(null);
	let chosenUntil = 0;
	const current = $derived(active ?? sections[0]?.id ?? null);

	/**
	 * The scrollspy: the section crossing a thin band near the top of the viewport is the one
	 * being read. The end of the page also counts as the last section, which may be too short to
	 * reach the band.
	 */
	function spy() {
		const ids = sections.map((s) => s.id);
		const visible = new SvelteSet<string>();
		const update = (next: string | null) => {
			if (performance.now() < chosenUntil) return;
			active = next;
		};
		const observer = new IntersectionObserver(
			(entries) => {
				for (const entry of entries) {
					if (entry.isIntersecting) visible.add(entry.target.id);
					else visible.delete(entry.target.id);
				}
				update(
					activeSection(
						ids,
						visible,
						untrack(() => active)
					)
				);
			},
			{ rootMargin: '-30% 0px -65% 0px' }
		);
		for (const id of ids) {
			const el = document.getElementById(id);
			if (el) observer.observe(el);
		}
		const stop = on(window, 'scroll', () => {
			const root = document.documentElement;
			if (root.scrollTop > 0 && window.innerHeight + root.scrollTop >= root.scrollHeight - 2) {
				update(ids.at(-1) ?? null);
			}
		});
		return () => {
			observer.disconnect();
			stop();
		};
	}

	/** Keeps the current chip in view in the sideways-scrolling bar (compact widths only). */
	function keepCurrentInView(list: HTMLUListElement) {
		const id = current;
		if (!id || list.scrollWidth <= list.clientWidth) return;
		const link = list.querySelector<HTMLElement>(`a[href="#${CSS.escape(id)}"]`);
		if (!link) return;
		const left = link.offsetLeft - (list.clientWidth - link.offsetWidth) / 2;
		list.scrollTo({ left: Math.max(0, left) });
	}

	/**
	 * Below lg the chip bar stays stuck above the profile column, and the page's scroll padding
	 * only clears the top bar: an element of the column that takes focus behind the chip bar (Tab,
	 * Shift+Tab, a script) is scrolled down just below it.
	 */
	function keepFocusClear(nav: HTMLElement) {
		return on(document, 'focusin', (event) => {
			const target = event.target;
			if (!(target instanceof HTMLElement) || nav.contains(target)) return;
			if (!nav.parentElement?.contains(target)) return;
			if (window.matchMedia('(min-width: 1024px)').matches) return;
			const below = nav.getBoundingClientRect().bottom + 8;
			const top = target.getBoundingClientRect().top;
			if (top >= below) return;
			window.scrollBy({ top: top - below, behavior: 'instant' });
		});
	}

	function choose(id: string) {
		active = id;
		chosenUntil = performance.now() + CHOSEN_MS;
	}
</script>

<nav
	{@attach spy}
	{@attach keepFocusClear}
	aria-label={m.profile_sections_nav()}
	class="sticky top-(--header-h) z-10 bg-surface py-2 lg:top-[calc(var(--header-h)+1.5rem)] lg:self-start lg:bg-transparent lg:py-0"
>
	<div class="mb-3 hidden items-center gap-3 px-4 lg:flex" aria-hidden="true">
		<ProgressShape value={completeness} label={m.profile_completeness_label()} size={40} />
		<span class="text-label-lg text-on-surface-variant"
			>{m.profile_completeness_short({ value: completeness })}</span
		>
	</div>
	<ul
		{@attach keepCurrentInView}
		class="flex [scrollbar-width:thin] flex-row gap-2 overflow-x-auto lg:flex-col lg:gap-1 lg:overflow-visible"
	>
		{#each sections as s (s.id)}
			<li class="shrink-0">
				<a
					href="#{s.id}"
					aria-current={current === s.id ? 'location' : undefined}
					onclick={() => choose(s.id)}
					class="state-layer flex min-h-11 items-center gap-2 rounded-shape-full border border-outline-variant px-4 text-label-lg whitespace-nowrap text-on-surface-variant aria-[current=location]:border-transparent aria-[current=location]:bg-secondary-container aria-[current=location]:font-semibold aria-[current=location]:text-on-secondary-container sm:min-h-10 lg:min-h-12 lg:border-transparent"
				>
					{#if s.progress?.done}
						<CheckIcon class="size-4.5 shrink-0" aria-hidden="true" />
					{/if}
					<span class="lg:flex-1">{s.label}</span>
					{#if s.progress?.done}
						<span class="sr-only">{m.profile_section_done()}</span>
					{:else if s.progress && s.progress.gain > 0}
						<span class="hidden text-label-md text-primary lg:inline"
							>{m.profile_section_gain({ points: s.progress.gain })}</span
						>
					{/if}
				</a>
			</li>
		{/each}
	</ul>
</nav>
