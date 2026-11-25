<script lang="ts">
	// Test-only host for the landing page (TC-UX-301): the query and tooltip providers of the
	// root layout around it, with a fresh cache per render and no retries.
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import LandingPage from './LandingPage.svelte';

	const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
</script>

<QueryClientProvider {client}>
	<Tooltip.Provider>
		<LandingPage />
	</Tooltip.Provider>
</QueryClientProvider>
