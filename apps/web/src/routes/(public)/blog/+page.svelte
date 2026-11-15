<script lang="ts">
	import { page } from '$app/state';
	import Meta from '#lib/components/seo/Meta.svelte';
	import BlogIndexPage from '#lib/features/blog/BlogIndexPage.svelte';
	import { blogSearch, parseBlogParams } from '#lib/features/blog/params.js';
	import { m } from '#lib/paraglide/messages.js';

	// Public SPA page (FR-1001, ADR-0031 §6): SEO tags are set client-side (TDD §6.5). Each
	// category and page of the index is its own canonical page.
	const params = $derived(parseBlogParams(page.url.searchParams));
	const path = $derived('/blog' + blogSearch(params));
</script>

<Meta title={m.blog_meta_title()} description={m.blog_meta_description()} {path} />

<BlogIndexPage {params} />
