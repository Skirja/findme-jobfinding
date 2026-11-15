<script lang="ts">
	import ArrowLeftIcon from '@lucide/svelte/icons/arrow-left';
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import MarkdownPreview from '#lib/features/cms/MarkdownPreview.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { blogCategoryLabel, formatArticleDate } from './labels';
	import { blogSearch } from './params';
	import type { BlogPost } from './types';

	/**
	 * A public article (FR-1002): title, dates, category and the markdown body rendered by the
	 * in-house renderer (ADR-0030 §9), which escapes all HTML of the source.
	 */
	let { post }: { post: BlogPost } = $props();
	const locale = getLocale();
	const published = $derived(formatArticleDate(post.published_at, locale));
	const updated = $derived(formatArticleDate(post.updated_at, locale));
	// Compared as shown (the viewer's time zone), so the two lines never show the same day.
	const edited = $derived(updated !== published);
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
	{#if post.og_image}
		<img
			src={post.og_image}
			alt=""
			referrerpolicy="no-referrer"
			class="aspect-[1.91/1] w-full rounded-xl bg-muted object-cover"
		/>
	{/if}
	<MarkdownPreview source={post.body} headingShift={1} />
</article>
