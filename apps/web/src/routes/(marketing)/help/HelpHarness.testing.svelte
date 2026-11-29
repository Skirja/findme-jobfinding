<script lang="ts">
	// Test-only host for the help page (TC-UX-701): the tooltip provider of the root layout
	// around it.
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import HelpPage from './+page.svelte';
</script>

<Tooltip.Provider>
	<HelpPage />
</Tooltip.Provider>
