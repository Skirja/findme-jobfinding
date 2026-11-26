<script lang="ts">
	// Test-only host for the jobs-manage specs (TC-UX-503…TC-UX-506): the providers of the root
	// layout (TanStack Query, tooltips) and the shell's unsaved-changes dialog around one
	// component. Never import it from app code.
	import type { Component } from 'svelte';
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import UnsavedDialog from '#lib/components/shell/UnsavedDialog.svelte';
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
		<UnsavedDialog />
	</Tooltip.Provider>
</QueryClientProvider>
