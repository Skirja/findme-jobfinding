<script lang="ts">
	// Test-only host (U4): renders one component inside the tooltip provider of the root layout,
	// which every IconButton needs. Never import this from app code.
	import type { Component } from 'svelte';
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';

	let {
		component,
		props = {}
	}: {
		/** Any component: `never` props accept every prop type (parameters are contravariant). */
		component: Component<never>;
		props?: Record<string, unknown>;
	} = $props();

	const Inner = $derived(component as unknown as Component<Record<string, unknown>>);
</script>

<Tooltip.Provider>
	<Inner {...props} />
</Tooltip.Provider>
