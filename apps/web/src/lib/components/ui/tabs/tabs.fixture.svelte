<script lang="ts">
	/* Test fixture (primitives.svelte.test.ts): a two-tab set, since Tabs parts need their root. */
	import * as Tabs from './index.js';

	let {
		variant = 'default',
		orientation = 'horizontal'
	}: { variant?: Tabs.TabsListVariant; orientation?: 'horizontal' | 'vertical' } = $props();
</script>

<Tabs.Root value="open" {orientation}>
	<Tabs.List {variant}>
		<Tabs.Trigger value="open">Dibuka</Tabs.Trigger>
		<Tabs.Trigger value="closed">Ditutup</Tabs.Trigger>
	</Tabs.List>
	<Tabs.Content value="open">Lowongan yang dibuka</Tabs.Content>
	<Tabs.Content value="closed">Lowongan yang ditutup</Tabs.Content>
</Tabs.Root>
