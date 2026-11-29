<script lang="ts">
	import { resolve } from '$app/paths';
	import { page } from '$app/state';
	import { isApiError } from '#lib/api/index.js';
	import { Empty, ErrorState, Loading } from '#lib/components/state/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import ArticleHead from '#lib/features/blog/ArticleHead.svelte';
	import BlogArticleView from '#lib/features/blog/BlogArticleView.svelte';
	import { createBlogPostQuery } from '#lib/features/blog/queries.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	// Public SPA page (FR-1002, ADR-0031 §6): the canonical URL, Open Graph tags and the
	// Article JSON-LD are set client-side (TDD §6.5). A draft, archived, deleted, non-blog or
	// unknown article is a 404 from the API and shows the not-found state. A failed background
	// refetch keeps a loaded article on screen; a 404 on refetch (unpublished meanwhile) wins.
	const slug = $derived(page.params.slug ?? '');
	const post = createBlogPostQuery(() => slug);
	const notFound = $derived(
		post.isError &&
			isApiError(post.error) &&
			(post.error.code === 'NOT_FOUND' || post.error.code === 'VALIDATION_FAILED')
	);
</script>

{#if post.data && !notFound}
	<ArticleHead post={post.data} />
{/if}

<svelte:head>
	{#if !post.data || notFound}
		<title>{notFound ? `${m.blog_not_found_title()} | FINDME` : 'FINDME'}</title>
	{/if}
	{#if notFound}
		<meta name="robots" content="noindex" />
	{/if}
</svelte:head>

{#if post.isPending}
	<div class="mx-auto w-full max-w-3xl"><Loading variant="detail" rows={10} /></div>
{:else if notFound}
	<div class="mx-auto w-full max-w-3xl" data-testid="blog-not-found">
		<Empty title={m.blog_not_found_title()} description={m.blog_not_found_body()}>
			{#snippet action()}
				<a href={resolve(localized('/blog'))} class={buttonVariants({ variant: 'outline' })}>
					{m.blog_back()}
				</a>
			{/snippet}
		</Empty>
	</div>
{:else if post.isError && !post.data}
	<div class="mx-auto w-full max-w-3xl">
		<ErrorState error={post.error} retry={() => post.refetch()} />
	</div>
{:else if post.data}
	<BlogArticleView post={post.data} />
{/if}
