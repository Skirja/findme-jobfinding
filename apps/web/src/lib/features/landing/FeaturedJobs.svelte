<script lang="ts">
	import ChevronLeftIcon from '@lucide/svelte/icons/chevron-left';
	import ChevronRightIcon from '@lucide/svelte/icons/chevron-right';
	import type { Attachment } from 'svelte/attachments';
	import { resolve } from '$app/paths';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { Skeleton } from '#lib/components/ui/skeleton/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { isReducedMotion } from '#lib/design/motion.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { cn } from '#lib/utils.js';
	import FeaturedJobCard from './FeaturedJobCard.svelte';
	import { createFeaturedJobsQuery } from './queries';

	/**
	 * Featured jobs carousel of the landing page (UI-01, review §Z "carousel multi-browse"): real
	 * featured and sponsored jobs, loaded in the browser after hydration. While loading it holds
	 * the same box the cards will fill (CLS 0); with no featured job, or when the search fails,
	 * the whole section steps aside instead of showing an empty or error box on the landing page.
	 */
	const featured = createFeaturedJobsQuery();
	const hidden = $derived(featured.isError || (featured.isSuccess && featured.data.length === 0));

	/** The scrolling row, while it is on the page. */
	let list: HTMLUListElement | null = null;
	// Whether the row is at its start or its end: an arrow with nothing to scroll to in its
	// direction is disabled (audit publik-01), and both are while loading.
	let atStart = $state(true);
	let atEnd = $state(true);
	const track: Attachment<HTMLUListElement> = (el) => {
		list = el;
		const sync = () => {
			atStart = el.scrollLeft < 1;
			atEnd = el.scrollLeft + el.clientWidth > el.scrollWidth - 1;
		};
		const resized = new ResizeObserver(sync);
		resized.observe(el);
		el.onscroll = sync;
		return () => {
			resized.disconnect();
			list = null;
			atStart = atEnd = true;
		};
	};

	function browse(direction: -1 | 1) {
		list?.scrollBy({
			left: direction * list.clientWidth * 0.85,
			behavior: isReducedMotion() ? 'auto' : 'smooth'
		});
	}

	/** One card: a fixed size, so the loading box and the loaded row match. */
	const CARD = 'relative h-56 w-[min(18rem,80vw)] shrink-0 snap-start rounded-shape-md p-4';
	const ROW = 'flex h-58 gap-4 p-1 [scrollbar-width:none]';
</script>

{#if !hidden}
	<!-- The region holds only the job links; "see all" follows it, outside the carousel. -->
	<div class="flex min-w-0 flex-col gap-4">
		<section
			data-testid="featured-jobs"
			aria-labelledby="home-featured"
			aria-busy={featured.isPending ? 'true' : undefined}
			class="flex flex-col gap-4"
		>
			<div class="flex items-center justify-between gap-2">
				<h2 id="home-featured" class="min-w-0 text-title-lg text-balance sm:text-headline-sm">
					{m.home_featured_title()}
				</h2>
				<!-- Always drawn (disabled while loading), so the row keeps its size once loaded. -->
				<div class="hidden shrink-0 items-center gap-1 sm:flex">
					<IconButton
						label={m.home_featured_previous()}
						aria-controls="home-featured-list"
						disabled={atStart}
						onclick={() => browse(-1)}
					>
						<ChevronLeftIcon />
					</IconButton>
					<IconButton
						label={m.home_featured_next()}
						aria-controls="home-featured-list"
						disabled={atEnd}
						onclick={() => browse(1)}
					>
						<ChevronRightIcon />
					</IconButton>
				</div>
			</div>

			{#if featured.isSuccess}
				<ul
					{@attach track}
					id="home-featured-list"
					class={[ROW, 'snap-x snap-mandatory scroll-px-1 overflow-x-auto overscroll-x-contain']}
				>
					{#each featured.data as job (job.id)}
						<li
							class={[
								CARD,
								'border border-outline-variant bg-surface-container-low transition-[border-radius] duration-(--dur-spring-fast) ease-(--ease-spring-fast) hover:rounded-shape-lg motion-reduce:transition-none'
							]}
						>
							<FeaturedJobCard {job} />
						</li>
					{/each}
				</ul>
			{:else}
				<div role="status" class="sr-only">{m.home_featured_loading()}</div>
				<ul id="home-featured-list" class={[ROW, 'overflow-hidden']} aria-hidden="true">
					{#each [0, 1, 2, 3] as i (i)}
						<li class={[CARD, 'flex flex-col gap-3 bg-surface-container-low']}>
							<Skeleton class="size-12 rounded-shape-md" />
							<Skeleton class="h-5 w-4/5" />
							<Skeleton class="h-4 w-1/2" />
							<Skeleton class="mt-auto h-4 w-2/3" />
						</li>
					{/each}
				</ul>
			{/if}
		</section>

		<a
			href={resolve(localized('/jobs'))}
			class={cn(buttonVariants({ variant: 'outline' }), 'self-start')}
		>
			{m.home_featured_all()}
		</a>
	</div>
{/if}
