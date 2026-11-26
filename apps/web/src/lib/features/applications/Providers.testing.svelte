<script lang="ts">
	// Test-only host for the seeker pages (TC-UX-404, TC-UX-407, TC-JOB-331/332): the providers of
	// the root layout (TanStack Query, tooltips) around one component. Never import it from app code.
	import type { Component } from 'svelte';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	// `Component<never>` accepts any component (its props are checked by the test that picks it).
	let { component, props = {} }: { component: Component<never>; props?: Record<string, unknown> } =
		$props();

	const Page = $derived(component as unknown as Component<Record<string, unknown>>);
	const client = new QueryClient({ defaultOptions: { queries: { enabled: false, retry: false } } });
</script>

<QueryClientProvider {client}>
	<Tooltip.Provider>
		<Page {...props} />
	</Tooltip.Provider>
</QueryClientProvider>
