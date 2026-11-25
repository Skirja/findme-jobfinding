<script lang="ts">
	import { tick } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import SearchIcon from '@lucide/svelte/icons/search';
	import SlidersIcon from '@lucide/svelte/icons/sliders-horizontal';
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import Pager from '#lib/components/patterns/Pager.svelte';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import PageHeader from '#lib/components/shell/PageHeader.svelte';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as Sheet from '#lib/components/ui/sheet/index.js';
	import { createCategoriesQuery } from '#lib/features/jobs-manage/queries.js';
	import SaveSearchButton from '#lib/features/saved/SaveSearchButton.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { param, urlState } from '#lib/url-state.svelte.js';
	import ActiveFilters from './ActiveFilters.svelte';
	import { activeChips, clearFilters, type FilterChip } from './chips';
	import JobCard from './JobCard.svelte';
	import JobPreview from './JobPreview.svelte';
	import {
		SELECTED_SLUG,
		SORTS,
		filtersSchema,
		filtersToSearch,
		hasFilters,
		normalizeSort,
		parseFilters,
		searchHref,
		type Filters
	} from './params';
	import { createJobCountQuery, createJobSearchQuery } from './queries';
	import SearchFilters from './SearchFilters.svelte';
	import type { JobListItem, SearchSort } from './types';

	/**
	 * Job search (FR-311–FR-314, FR-318, UI-02, design doc §B.4): keyword, filters, sort, page and
	 * the previewed job live in the URL query, so a search can be shared, bookmarked and walked
	 * with the back button. From 1280px it is a list-detail layout (`?selected=<slug>` opens the
	 * preview pane); from 1024px the filters are a sidebar, below that a bottom sheet.
	 */
	const filters = $derived(parseFilters(page.url.searchParams));
	const view = urlState({
		selected: param.string('', { max: 200, pattern: SELECTED_SLUG }),
		page: param.number(1, { min: 1, integer: true })
	});
	const listDetail = new MediaQuery('min-width: 1280px');
	const wide = new MediaQuery('min-width: 1024px');
	const selected = $derived(listDetail.current ? view.values.selected : '');

	const locale = getLocale();
	const results = createJobSearchQuery(() => filters);
	const categories = createCategoriesQuery();
	let keyword = $derived(filters.q);
	// The applied filters without the page: a new object only when the filters in the URL change,
	// so previewing a job (`?selected=`) or paging keeps the panel's unapplied edits.
	const appliedQuery = $derived(filtersToSearch({ ...filters, page: 1 }).toString());
	const applied = $derived(parseFilters(new URLSearchParams(appliedQuery)));
	// The filter panel's edits; rebuilt whenever the applied filters change.
	let draft = $derived.by(() => {
		const d = $state(structuredClone(applied));
		return d;
	});
	let panel = $state<ReturnType<typeof SearchFilters>>();
	let sheetOpen = $state(false);
	let chipsGroup = $state<HTMLElement | null>(null);
	let previewPane: HTMLElement | null = null;
	const keepPreview = (node: HTMLElement) => {
		previewPane = node;
		return () => (previewPane = null);
	};

	const meta = $derived(results.data?.meta);
	const sortLabels: Record<SearchSort, () => string> = {
		'posted_at:desc': m.search_sort_newest,
		'salary:desc': m.search_sort_salary,
		relevance: m.search_sort_relevance
	};
	const sortOptions = $derived(
		SORTS.map((s) => ({
			value: s,
			label: sortLabels[s](),
			disabled: s === 'relevance' && !filters.q
		}))
	);
	// The organization filter has no name in the URL: the results carry it (audit public-08).
	const organizationName = $derived(
		results.data?.items.find((j) => j.organization.id === filters.organization_id)?.organization
			.name ?? null
	);
	const chips = $derived(
		activeChips(filters, { locale, categories: categories.data ?? [], organizationName })
	);

	/** Navigates to a search; a new search drops the preview. Focus and scroll stay put. */
	function go(f: Filters): Promise<void> {
		return goto(resolve(localized(searchHref(normalizeSort(f)))), { reset: false });
	}

	function focusResults() {
		focusAndReveal('#results-heading');
	}

	/** The keyword box as typed, so applying filters never drops an unsubmitted keyword. */
	const typed = () => keyword.trim().slice(0, 200);

	async function applyPanel(f: Filters) {
		const fromSheet = sheetOpen;
		sheetOpen = false;
		await go({ ...f, q: typed() });
		// The sheet hands focus back to its trigger; the sidebar sends it to the new results.
		if (!fromSheet) focusResults();
	}

	/**
	 * The keyword search also applies the panel's edits. An invalid edit (an inverted salary
	 * range, a salary that is not an amount) stops the search and shows the panel, where the
	 * error is shown inline.
	 */
	function search(e: SubmitEvent) {
		e.preventDefault();
		if (panel?.blocked()) return;
		const edited = filtersSchema.safeParse({ ...$state.snapshot(draft), q: typed(), page: 1 });
		if (edited.success) go(edited.data);
		else if (wide.current) panel?.revealError();
		else sheetOpen = true;
	}

	async function removeChip(chip: FilterChip, index: number) {
		await go(chip.next);
		await tick();
		// Focus goes to the chip that took its place, or the one before it, or the results.
		const left = chipsGroup?.querySelectorAll<HTMLElement>('[data-chip-remove]') ?? [];
		const next = left[Math.min(index, left.length - 1)];
		if (next) next.focus();
		else focusResults();
	}

	async function clearAll() {
		await go(clearFilters(filters));
		focusResults();
	}

	/** Leaving the sheet without applying drops its edits, and the count of them. */
	function sheetChange(open: boolean) {
		if (open) return;
		Object.assign(draft, structuredClone(applied));
		countFilters = null;
	}

	// The sheet's footer counts what its edits would show once they settle: a timer (debounce)
	// can only be written from an effect, so typing a city does not send a search per key.
	let countFilters = $state<Filters | null>(null);
	$effect(() => {
		if (!sheetOpen) return;
		const edited = filtersSchema.safeParse({ ...$state.snapshot(draft), q: typed(), page: 1 });
		const timer = setTimeout(() => (countFilters = edited.success ? edited.data : null), 300);
		return () => clearTimeout(timer);
	});
	const count = createJobCountQuery(
		() => countFilters ?? filters,
		() => sheetOpen && countFilters !== null
	);
	const showLabel = $derived(
		countFilters && count.data !== undefined
			? m.search_show_results({ count: count.data })
			: m.search_show_results_pending()
	);

	async function select(job: JobListItem) {
		await view.set({ selected: job.slug }, { push: true });
		previewPane?.focus({ preventScroll: true });
	}

	async function closePreview() {
		const slug = selected;
		await view.set({ selected: undefined }, { push: true });
		await tick();
		document.querySelector<HTMLElement>(`[data-preview-slug="${CSS.escape(slug)}"]`)?.focus();
	}

	// A page past the end (a stale link, or fewer results since) has matches on earlier pages.
	const pastEnd = $derived(
		!!results.data && results.data.items.length === 0 && results.data.meta.total > 0
	);
</script>

<div class="flex flex-col gap-6">
	<PageHeader title={m.search_title()} description={m.search_subtitle()} />

	<form class="flex flex-col gap-2 sm:flex-row" role="search" onsubmit={search}>
		<div class="relative flex-1">
			<SearchIcon
				class="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-on-surface-variant"
				aria-hidden="true"
			/>
			<Input
				type="search"
				class="pl-9"
				placeholder={m.search_placeholder()}
				aria-label={m.search_keyword()}
				maxlength={200}
				bind:value={keyword}
			/>
		</div>
		<div class="flex gap-2">
			<Button type="submit" class="flex-1 sm:flex-none">{m.search_submit()}</Button>
			{#if !wide.current}
				<Button
					type="button"
					variant="outline"
					aria-haspopup="dialog"
					onclick={() => (sheetOpen = true)}
				>
					<SlidersIcon aria-hidden="true" />
					{m.search_filter_button()}
					{#if chips.length > 0}
						<span
							class="inline-flex min-w-5 items-center justify-center rounded-shape-full bg-primary px-1.5 text-label-sm text-primary-foreground"
						>
							{chips.length}
						</span>
					{/if}
				</Button>
			{/if}
		</div>
	</form>

	<ActiveFilters bind:ref={chipsGroup} {chips} onremove={removeChip} onclear={clearAll} />

	<div
		class={[
			'grid gap-6',
			listDetail.current
				? 'grid-cols-[15rem_minmax(0,1fr)_minmax(0,24rem)]'
				: 'lg:grid-cols-[16rem_minmax(0,1fr)]'
		]}
	>
		{#if wide.current}
			<div>
				<SearchFilters
					bind:this={panel}
					id="search-filters"
					filters={applied}
					bind:draft
					categories={categories.data ?? []}
					onapply={applyPanel}
				/>
			</div>
		{/if}

		<section class="flex min-w-0 flex-col gap-4" aria-label={m.search_results()}>
			<div class="flex flex-wrap items-center justify-between gap-3">
				<!-- min-h-11 reserves the row for the count and the save-search button, which appear once
				     the search and the session are known (CLS, NFR-807). -->
				<div class="flex min-h-11 w-full flex-wrap items-center gap-3 sm:w-auto">
					<h2
						id="results-heading"
						class={['text-title-md text-on-surface', !meta && 'sr-only']}
						aria-live="polite"
					>
						{meta ? m.search_count({ count: meta.total }) : m.search_results()}
					</h2>
					<SaveSearchButton {filters} />
				</div>
				<label class="flex items-center gap-2 text-body-md">
					<span class="shrink-0 text-on-surface-variant">{m.jobs_sort()}</span>
					<NativeSelect
						class="w-44"
						value={filters.sort}
						options={sortOptions}
						onchange={(e: Event & { currentTarget: HTMLSelectElement }) =>
							go({ ...filters, sort: e.currentTarget.value as SearchSort, page: 1 })}
					/>
				</label>
			</div>

			{#if results.isPending}
				<Loading variant="card" rows={4} />
			{:else if results.isError}
				<ErrorState error={results.error} retry={() => results.refetch()} />
			{:else if pastEnd}
				<Empty title={m.search_page_out_title()} description={m.search_page_out_body()}>
					{#snippet illustration()}<EmptySearch />{/snippet}
					{#snippet action()}
						<a
							href={resolve(localized(searchHref({ ...filters, page: 1 })))}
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
					{#snippet illustration()}<EmptySearch />{/snippet}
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
						<li>
							<JobCard
								{job}
								headingLevel={3}
								onselect={listDetail.current ? select : undefined}
								selected={job.slug === selected}
								previewId="job-preview"
							/>
						</li>
					{/each}
				</ul>
				{#if meta}
					<!-- Crawlable paging (TDD §6.5): every page is a link with the filters. -->
					<Pager
						page={filters.page}
						total={meta.total_pages}
						focusTarget="#results-heading"
						href={(p) => resolve(localized(searchHref({ ...filters, page: p })))}
						onchange={(p) => view.set({ page: p, selected: undefined }, { push: true })}
					/>
				{/if}
			{/if}
		</section>

		{#if listDetail.current}
			<section
				{@attach keepPreview}
				id="job-preview"
				tabindex="-1"
				aria-label={m.search_preview_label()}
				class="sticky top-[calc(var(--header-h)+1rem)] max-h-[calc(100dvh-var(--header-h)-2rem)] self-start overflow-y-auto rounded-shape-xl border border-outline-variant p-4 outline-none"
			>
				{#if selected}
					<JobPreview slug={selected} onclose={closePreview} />
				{:else}
					<Empty title={m.search_preview_empty_title()} description={m.search_preview_empty_body()}>
						{#snippet illustration()}<EmptySearch />{/snippet}
					</Empty>
				{/if}
			</section>
		{/if}
	</div>
</div>

{#if !wide.current}
	<Sheet.Root bind:open={sheetOpen} onOpenChange={sheetChange}>
		<Sheet.Content side="bottom" class="gap-0">
			<Sheet.Header class="pr-14">
				<Sheet.Title>{m.search_filters()}</Sheet.Title>
			</Sheet.Header>
			<div class="min-h-0 flex-1 overflow-y-auto px-4 pb-4">
				<SearchFilters
					bind:this={panel}
					id="search-filters-sheet"
					inSheet
					filters={applied}
					bind:draft
					categories={categories.data ?? []}
					onapply={applyPanel}
				/>
			</div>
			<Sheet.Footer class="flex-row border-t border-outline-variant">
				<Button type="button" variant="outline" onclick={() => panel?.reset()}>
					{m.search_reset()}
				</Button>
				<Button type="submit" form="search-filters-sheet" class="flex-1">{showLabel}</Button>
			</Sheet.Footer>
		</Sheet.Content>
	</Sheet.Root>
{/if}
