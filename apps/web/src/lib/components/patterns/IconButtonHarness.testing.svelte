<script lang="ts">
	import * as Tooltip from '#lib/components/ui/tooltip/index.js';
	import IconButton from './IconButton.svelte';

	let { onclick = () => {} }: { onclick?: () => void } = $props();
</script>

<Tooltip.Provider>
	<IconButton label="Ganti tema" tooltip="Tema terang aktif" {onclick}>
		<span aria-hidden="true">☀</span>
	</IconButton>
</Tooltip.Provider>
