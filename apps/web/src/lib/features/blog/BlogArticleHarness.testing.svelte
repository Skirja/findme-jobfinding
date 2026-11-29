<script lang="ts">
	// Test-only host for an article (TC-BLOG-1002): the query provider of the root layout around
	// it, with a fresh cache per render and no retries.
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import BlogArticleView from './BlogArticleView.svelte';
	import type { BlogPost } from './types';

	let { post }: { post: BlogPost } = $props();
	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
</script>

<QueryClientProvider {client}>
	<BlogArticleView {post} />
</QueryClientProvider>
