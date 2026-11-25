<script lang="ts">
	// Test-only host for AppShell (TC-UX-204): the providers of the root layout around the shell,
	// and page content tall enough to scroll, with focus targets near the top and the bottom.
	import { QueryClient, QueryClientProvider } from '@tanstack/svelte-query';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import AppShell from './AppShell.svelte';

	const client = new QueryClient({ defaultOptions: { queries: { enabled: false, retry: false } } });
</script>

<QueryClientProvider {client}>
	<Tooltip.Provider>
		<AppShell>
			<h1 id="page-title">Halaman uji</h1>
			<button type="button" data-testid="first-target">Atas</button>
			<div style="height: 2400px" aria-hidden="true"></div>
			<!-- Right-aligned, where the compact FAB floats (TC-UX-204 focus not obscured). -->
			<div style="display: flex; justify-content: flex-end">
				<button type="button" data-testid="right-target">Kanan</button>
			</div>
			<div style="height: 1200px" aria-hidden="true"></div>
			<button type="button" data-testid="last-target">Bawah</button>
		</AppShell>
	</Tooltip.Provider>
</QueryClientProvider>
