<script lang="ts">
	import type { LayoutProps } from './$types';

	// Public SPA pages (jobs, organizations, blog) arrive in S7, S3 and S19. They are client-rendered
	// and set their own SEO tags and JSON-LD through <svelte:head> (TDD §6.5).
	let { children }: LayoutProps = $props();
</script>

<!-- The public pages render a skeleton first and their content after the API answers:
     reserving one viewport keeps the footer below the fold, so the late content never
     shifts it (CLS, NFR-107/NFR-807). Short pages elsewhere keep the sticky footer. -->
<div class="min-h-dvh">
	{@render children()}
</div>
