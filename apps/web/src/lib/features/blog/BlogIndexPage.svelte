<script lang="ts">
	import { goto } from '$app/navigation';
	import { resolve } from '$app/paths';
	import { Pager } from '#lib/components/patterns/index.js';
	import { EmptySearch } from '#lib/components/illustrations/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import BlogCard from './BlogCard.svelte';
	import { blogCategoryLabel } from './labels';
	import { BLOG_CATEGORIES, blogSearch, type BlogParams } from './params';
	import { createBlogListQuery } from './queries';
	import type { BlogCategory } from './types';

	/**
	 * The blog index (FR-1001, ADR-0031 §6): category chips and numbered pages, both kept in
	 * the URL so a list can be shared, bookmarked and walked with the back button. The pages use
	 * the shared Pager (public-09), which moves focus to the list after a change.
	 */
	let { params }: { params: BlogParams } = $props();

	const results = createBlogListQuery(() => params);
	const meta = $derived(results.data?.meta);

	const href = (p: BlogParams) => resolve(localized('/blog' + blogSearch(p)));
	const chips: { category: BlogCategory | null; label: () => string }[] = [
		{ category: null, label: m.blog_category_all },
		...BLOG_CATEGORIES.map((c) => ({ category: c, label: () => blogCategoryLabel(c) }))
	];

	// A page past the end (a stale link, or fewer articles since) has articles on earlier pages.
	const pastEnd = $derived(
		!!results.data && results.data.items.length === 0 && results.data.meta.total > 0
	);
</script>

<div class="mx-auto flex w-full max-w-6xl flex-col gap-6">
	<header class="flex flex-col gap-2">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.blog_title()}</h1>
		<p class="text-muted-foreground">{m.blog_subtitle()}</p>
	</header>

	<nav aria-label={m.blog_categories()}>
		<ul class="flex flex-wrap gap-2">
			{#each chips as chip (chip.category ?? 'all')}
				{@const active = chip.category === params.category}
				<li>
					<a
						href={href({ category: chip.category, page: 1 })}
						aria-current={active ? 'page' : undefined}
						data-testid="blog-chip-{chip.category ?? 'all'}"
						class={[
							'inline-flex h-10 items-center rounded-full border px-4 text-sm font-medium transition-colors max-sm:min-h-11',
							active
								? 'border-primary bg-primary text-primary-foreground'
								: 'text-muted-foreground hover:bg-muted hover:text-foreground'
						]}
					>
						{chip.label()}
					</a>
				</li>
			{/each}
		</ul>
	</nav>

	<section class="flex min-w-0 flex-col gap-6" aria-labelledby="blog-results">
		<h2 id="blog-results" class="sr-only">{m.blog_list_label()}</h2>
		{#if results.isPending}
			<Loading variant="card" rows={8} />
		{:else if results.isError && !results.data}
			<ErrorState error={results.error} retry={() => results.refetch()} />
		{:else if pastEnd}
			<Empty title={m.blog_page_out_title()} description={m.blog_page_out_body()}>
				{#snippet illustration()}<EmptySearch />{/snippet}
				{#snippet action()}
					<a href={href({ ...params, page: 1 })} class={buttonVariants({ variant: 'outline' })}>
						{m.blog_first_page()}
					</a>
				{/snippet}
			</Empty>
		{:else if results.data && results.data.items.length === 0}
			<Empty
				title={params.category ? m.blog_empty_category_title() : m.blog_empty_title()}
				description={params.category ? m.blog_empty_category_body() : m.blog_empty_body()}
			>
				{#snippet illustration()}<EmptySearch />{/snippet}
				{#snippet action()}
					{#if params.category}
						<a
							href={href({ category: null, page: 1 })}
							class={buttonVariants({ variant: 'outline' })}
						>
							{m.blog_show_all()}
						</a>
					{/if}
				{/snippet}
			</Empty>
		{:else if results.data}
			<ul
				class={[
					'grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3',
					results.isPlaceholderData && 'opacity-60'
				]}
			>
				{#each results.data.items as post (post.slug)}
					<li><BlogCard {post} /></li>
				{/each}
			</ul>
			{#if meta}
				<Pager
					page={params.page}
					total={meta.total_pages}
					label={m.blog_pages()}
					focusTarget="#blog-results"
					href={(p) => href({ ...params, page: p })}
					onchange={(p) => goto(href({ ...params, page: p }), { reset: false })}
				/>
			{/if}
		{/if}
	</section>
</div>
