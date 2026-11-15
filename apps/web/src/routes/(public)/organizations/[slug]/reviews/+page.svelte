<script lang="ts">
	import { page } from '$app/state';
	import OrganizationReviewsPage from '#lib/features/reviews/OrganizationReviewsPage.svelte';
	import { parseReviewPage } from '#lib/features/reviews/params.js';

	// Public SPA page (FR-1102, ADR-0032 §7): SEO tags are set client-side (TDD §6.5).
	const slug = $derived(page.params.slug ?? '');
	const current = $derived(parseReviewPage(page.url.searchParams));
</script>

<OrganizationReviewsPage {slug} page={current} />
