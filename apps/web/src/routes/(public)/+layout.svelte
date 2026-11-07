<script lang="ts">
	import type { LayoutProps } from './$types';

	// Public SPA pages (jobs, organizations, blog) arrive in S7, S3 and S19. They are client-rendered
	// and set their own SEO tags and JSON-LD through <svelte:head> (TDD §6.5).
	let { children }: LayoutProps = $props();
</script>

{@render children()}
