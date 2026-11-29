<script lang="ts">
	import { resolve } from '$app/paths';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { blogCategoryLabel, formatArticleDate } from './labels';
	import type { BlogPostSummary } from './types';

	/**
	 * One article of the blog index (FR-1001): image, category, title, excerpt and date. The
	 * title is an h2 in the index and an h3 under "Related articles" of an article.
	 */
	let { post, headingLevel = 2 }: { post: BlogPostSummary; headingLevel?: 2 | 3 } = $props();
	const locale = getLocale();
	// The image that failed to load (an unreachable host, a deleted object): the card then
	// shows no image instead of the browser's broken-image box (audit publik-11).
	let failed = $state<string | null>(null);
</script>

<article
	class="relative flex h-full flex-col overflow-hidden rounded-xl border transition-colors hover:bg-muted/40"
	data-testid="blog-card"
>
	{#if post.og_image && post.og_image !== failed}
		<img
			src={post.og_image}
			alt=""
			loading="lazy"
			onerror={() => (failed = post.og_image)}
			referrerpolicy="no-referrer"
			class="aspect-[1.91/1] w-full bg-muted object-cover"
		/>
	{/if}
	<div class="flex flex-1 flex-col gap-2 p-4">
		{#if post.category}
			<Badge variant="outline" class="self-start" data-testid="blog-card-category">
				{blogCategoryLabel(post.category)}
			</Badge>
		{/if}
		<svelte:element
			this={`h${headingLevel}`}
			class="text-lg leading-snug font-semibold break-words"
		>
			<a
				href={resolve(localized(`/blog/${post.slug}`))}
				class="after:absolute after:inset-0 focus-visible:underline"
			>
				{post.title}
			</a>
		</svelte:element>
		<p class="line-clamp-3 text-sm break-words text-muted-foreground">{post.excerpt}</p>
		<p class="mt-auto text-xs text-muted-foreground">
			<time datetime={post.published_at}>
				{m.blog_published({ date: formatArticleDate(post.published_at, locale) })}
			</time>
		</p>
	</div>
</article>
