<script lang="ts">
	import { page } from '$app/state';
	import Meta from '#lib/components/seo/Meta.svelte';
	import JobSearchPage from '#lib/features/job-search/JobSearchPage.svelte';
	import { hasFilters, parseFilters } from '#lib/features/job-search/params.js';
	import { m } from '#lib/paraglide/messages.js';

	// Public SPA page (FR-311, FR-320): SEO tags are set client-side (TDD §6.5). Filtered
	// searches point to the listing; a page of the plain listing is its own canonical page.
	const filters = $derived(parseFilters(page.url.searchParams));
	const path = $derived(
		!hasFilters(filters) && filters.page > 1 ? `/jobs?page=${filters.page}` : '/jobs'
	);
</script>

<Meta title={m.search_meta_title()} description={m.search_meta_description()} {path} />

<JobSearchPage />
