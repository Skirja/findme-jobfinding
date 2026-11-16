<script lang="ts">
	import SearchIcon from '@lucide/svelte/icons/search';
	import SlidersIcon from '@lucide/svelte/icons/sliders-horizontal';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { createCategoriesQuery } from '#lib/features/jobs-manage/queries.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import SaveSearchButton from '#lib/features/saved/SaveSearchButton.svelte';
	import JobCard from './JobCard.svelte';
	import {
		filtersSchema,
		filtersToSearch,
		hasFilters,
		normalizeSort,
		parseFilters,
		SORTS,
		type Filters
	} from './params';
	import { createJobSearchQuery } from './queries';
	import SearchFilters from './SearchFilters.svelte';
	import type { SearchSort } from './types';

	/**
	 * Job search (FR-311–FR-314, FR-318): keyword, filters and sort live in the URL query, so
	 * a search can be shared, bookmarked and walked with the back button.
	 */
	const filters = $derived(parseFilters(page.url.searchParams));
	const results = createJobSearchQuery(() => filters);
	const categories = createCategoriesQuery();
	let keyword = $derived(filters.q);
	// The filter panel's edits; rebuilt from the URL on every navigation.
	let draft = $derived.by(() => {
		const d = $state(structuredClone($state.snapshot(filters)));
		return d;
	});
	let showFilters = $state(false);

	const meta = $derived(results.data?.meta);
	const sortLabels: Record<SearchSort, () => string> = {
		'posted_at:desc': m.search_sort_newest,
		'salary:desc': m.search_sort_salary,
		relevance: m.search_sort_relevance
	};

	/** The query part of a search URL ("" for the defaults). */
	function query(f: Filters): string {
		const qs = filtersToSearch(f).toString();
		return qs ? `?${qs}` : '';
	}

	function apply(f: Filters) {
		showFilters = false;
		const next = normalizeSort(f);
		goto(resolve(localized('/jobs' + query(next))), { reset: next.page !== filters.page });
	}

	/** The keyword box as typed, so applying filters never drops an unsubmitted keyword. */
	const typed = () => keyword.trim().slice(0, 200);

	/**
	 * The keyword search also applies the panel's edits. An invalid edit (an inverted salary
	 * range) stops the search and opens the panel, where the error is shown inline.
	 */
	function search(e: SubmitEvent) {
		e.preventDefault();
		const edited = filtersSchema.safeParse({ ...$state.snapshot(draft), q: typed(), page: 1 });
		if (edited.success) apply(edited.data);
		else showFilters = true;
	}

	// A page past the end (a stale link, or fewer results since) has matches on earlier pages.
	const pastEnd = $derived(
		!!results.data && results.data.items.length === 0 && results.data.meta.total > 0
	);
</script>

<div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
	<header class="flex flex-col gap-2">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.search_title()}</h1>
		<p class="text-muted-foreground">{m.search_subtitle()}</p>
	</header>

	<form class="flex flex-col gap-2 sm:flex-row" role="search" onsubmit={search}>
		<div class="relative flex-1">
			<SearchIcon
				class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground"
				aria-hidden="true"
			/>
			<Input
				type="search"
				class="h-10 pl-9"
				placeholder={m.search_placeholder()}
				aria-label={m.search_keyword()}
				maxlength={200}
				bind:value={keyword}
			/>
		</div>
		<Button type="submit" class="h-10">{m.search_submit()}</Button>
	</form>

	<div class="grid gap-6 lg:grid-cols-[16rem_1fr]">
		<aside class="flex flex-col gap-3">
			<Button
				variant="outline"
				class="lg:hidden"
				aria-expanded={showFilters}
				aria-controls="search-filters"
				onclick={() => (showFilters = !showFilters)}
			>
				<SlidersIcon aria-hidden="true" />
				{showFilters ? m.search_hide_filters() : m.search_show_filters()}
			</Button>
			<div id="search-filters" class={[!showFilters && 'hidden', 'lg:block']}>
				<SearchFilters
					{filters}
					bind:draft
					categories={categories.data ?? []}
					onapply={(f) => apply({ ...f, q: typed() })}
				/>
			</div>
		</aside>

		<section class="flex min-w-0 flex-col gap-4" aria-label={m.search_results()}>
			<div class="flex flex-wrap items-center justify-between gap-3">
				<!-- min-h-11 (full width on phones) reserves the row for the save-search button, which appears once the
				     session is known (CLS, NFR-807). -->
				<div class="flex min-h-11 w-full flex-wrap items-center gap-3 sm:w-auto">
					<p class="text-sm text-muted-foreground" aria-live="polite">
						{#if meta}{m.search_count({ count: meta.total })}{/if}
					</p>
					<SaveSearchButton {filters} />
				</div>
				<label class="flex items-center gap-2 text-sm">
					<span class="shrink-0 text-muted-foreground">{m.jobs_sort()}</span>
					<select
						class={[selectClass, 'w-44']}
						value={filters.sort}
						onchange={(e) =>
							apply({ ...filters, sort: e.currentTarget.value as SearchSort, page: 1 })}
					>
						{#each SORTS as s (s)}
							<option value={s} disabled={s === 'relevance' && !filters.q}>{sortLabels[s]()}</option
							>
						{/each}
					</select>
				</label>
			</div>

			{#if results.isPending}
				<Loading rows={6} />
			{:else if results.isError}
				<ErrorState error={results.error} retry={() => results.refetch()} />
			{:else if pastEnd}
				<Empty title={m.search_page_out_title()} description={m.search_page_out_body()}>
					{#snippet action()}
						<a
							href={resolve(localized('/jobs' + query({ ...filters, page: 1 })))}
							class={buttonVariants({ variant: 'outline' })}
						>
							{m.search_first_page()}
						</a>
					{/snippet}
				</Empty>
			{:else if results.data && results.data.items.length === 0}
				<Empty
					title={hasFilters(filters) ? m.search_empty_filtered_title() : m.search_empty_title()}
					description={hasFilters(filters) ? m.search_empty_filtered_body() : m.search_empty_body()}
				>
					{#snippet action()}
						{#if hasFilters(filters)}
							<a href={resolve(localized('/jobs'))} class={buttonVariants({ variant: 'outline' })}>
								{m.search_clear_all()}
							</a>
						{/if}
					{/snippet}
				</Empty>
			{:else if results.data}
				<ul class={['flex flex-col gap-3', results.isPlaceholderData && 'opacity-60']}>
					{#each results.data.items as job (job.id)}
						<li><JobCard {job} /></li>
					{/each}
				</ul>
				{#if meta && meta.total_pages > 1}
					<nav class="flex items-center justify-between gap-2" aria-label={m.search_pages()}>
						{#if filters.page > 1}
							<a
								href={resolve(localized('/jobs' + query({ ...filters, page: filters.page - 1 })))}
								class={buttonVariants({ variant: 'outline', size: 'sm' })}
								rel="prev"
							>
								{m.billing_prev()}
							</a>
						{:else}
							<span></span>
						{/if}
						<span class="text-sm text-muted-foreground">
							{m.billing_page({ page: filters.page, total: meta.total_pages })}
						</span>
						{#if filters.page < meta.total_pages}
							<a
								href={resolve(localized('/jobs' + query({ ...filters, page: filters.page + 1 })))}
								class={buttonVariants({ variant: 'outline', size: 'sm' })}
								rel="next"
							>
								{m.billing_next()}
							</a>
						{:else}
							<span></span>
						{/if}
					</nav>
				{/if}
			{/if}
		</section>
	</div>
</div>
