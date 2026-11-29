<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import SearchIcon from '@lucide/svelte/icons/search';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import MarkdownPreview from '#lib/features/cms/MarkdownPreview.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { session } from '#lib/session.svelte.js';
	import BlogCard from './BlogCard.svelte';
	import { blogCategoryLabel, formatArticleDate } from './labels';
	import { blogSearch } from './params';
	import { createBlogListQuery } from './queries';
	import type { BlogPost } from './types';

	/**
	 * A public article (FR-1002): title, dates, category and the markdown body rendered by the
	 * in-house renderer (ADR-0030 §9), which escapes all HTML of the source. It ends with a
	 * call to action and up to three related articles of the same category (public-14), taken
	 * from the first page of that category's list; an article without a category, or a
	 * category with no other article, shows the call to action alone.
	 */
	let { post }: { post: BlogPost } = $props();

	const RELATED_MAX = 3;
	const sameCategory = createBlogListQuery(
		() => ({ category: post.category ?? null, page: 1 }),
		() => !!post.category
	);
	const related = $derived(
		post.category
			? (sameCategory.data?.items ?? []).filter((p) => p.slug !== post.slug).slice(0, RELATED_MAX)
			: []
	);
	const locale = getLocale();
	const published = $derived(formatArticleDate(post.published_at, locale));
	const updated = $derived(formatArticleDate(post.updated_at, locale));
	// Compared as shown (the viewer's time zone), so the two lines never show the same day.
	const edited = $derived(updated !== published);
	// The image that failed to load: the article then shows none (audit publik-11).
	let failed = $state<string | null>(null);
</script>

<article class="mx-auto flex w-full max-w-3xl flex-col gap-6" data-testid="blog-article">
	<a
		href={resolve(localized('/blog'))}
		class="flex items-center gap-1 self-start text-sm text-muted-foreground hover:text-foreground"
		data-testid="blog-back"
	>
		<ArrowLeftIcon class="size-4" aria-hidden="true" />
		{m.blog_back()}
	</a>
	<header class="flex flex-col gap-3">
		{#if post.category}
			<a
				href={resolve(localized('/blog' + blogSearch({ category: post.category, page: 1 })))}
				class="self-start"
			>
				<Badge variant="outline" data-testid="blog-article-category">
					{blogCategoryLabel(post.category)}
				</Badge>
			</a>
		{/if}
		<h1 class="text-3xl leading-tight font-extrabold tracking-tight break-words sm:text-4xl">
			{post.title}
		</h1>
		<p class="flex flex-wrap gap-x-3 text-sm text-muted-foreground">
			<time datetime={post.published_at}>
				{m.blog_published({ date: published })}
			</time>
			{#if edited}
				<time datetime={post.updated_at}>
					{m.blog_updated({ date: updated })}
				</time>
			{/if}
		</p>
	</header>
	{#if post.og_image && post.og_image !== failed}
		<img
			src={post.og_image}
			alt=""
			onerror={() => (failed = post.og_image)}
			referrerpolicy="no-referrer"
			class="aspect-[1.91/1] w-full rounded-xl bg-muted object-cover"
		/>
	{/if}
	<MarkdownPreview source={post.body} headingShift={1} />

	<footer class="flex flex-col gap-8 border-t border-outline-variant pt-8">
		<section
			class="flex flex-col gap-3 rounded-shape-xl bg-primary-container p-6 text-on-primary-container"
			aria-labelledby="blog-cta-title"
			data-testid="blog-cta"
		>
			<h2 id="blog-cta-title" class="text-headline-sm">{m.blog_cta_title()}</h2>
			<p class="text-body-lg">{m.blog_cta_body()}</p>
			<div class="flex flex-col gap-2 sm:flex-row">
				<a href={resolve(localized('/jobs'))} class={buttonVariants()}>
					<SearchIcon aria-hidden="true" />
					{m.blog_cta_jobs()}
				</a>
				{#if session.status === 'anonymous'}
					<a href={resolve(localized('/register'))} class={buttonVariants({ variant: 'outline' })}>
						{m.blog_cta_register()}
					</a>
				{/if}
			</div>
		</section>

		{#if related.length > 0}
			<section class="flex flex-col gap-4" aria-labelledby="blog-related-title">
				<h2 id="blog-related-title" class="text-headline-sm text-on-surface">
					{m.blog_related_title()}
				</h2>
				<ul class="grid grid-cols-1 gap-4 sm:grid-cols-3" data-testid="blog-related">
					{#each related as item (item.slug)}
						<li><BlogCard post={item} headingLevel={3} /></li>
					{/each}
				</ul>
			</section>
		{/if}
	</footer>
</article>
