<script lang="ts">
	import type { Component } from 'svelte';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	/* Test-only host: the tooltip provider of the root layout around one prop-less component. */
	let { component: Inner }: { component: Component } = $props();
</script>

<Tooltip.Provider>
	<Inner />
</Tooltip.Provider>
