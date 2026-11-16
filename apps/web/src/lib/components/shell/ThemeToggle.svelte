<script lang="ts">
	import { onMount } from 'svelte';
	import SunIcon from '@lucide/svelte/icons/sun';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import { toggleMode } from 'mode-watcher';
	import { Button } from '#lib/components/ui/button/index.js';
	import { m } from '#lib/paraglide/messages.js';

	// Prerendered pages show the button before the app has hydrated, when a click would do
	// nothing (TC-UI-1203). It stays disabled until the click handler is attached.
	let hydrated = $state(false);
	onMount(() => {
		hydrated = true;
	});
</script>

<Button
	variant="ghost"
	size="icon"
	onclick={toggleMode}
	disabled={!hydrated}
	aria-label={m.shell_theme_toggle()}
>
	<SunIcon
		class="size-5 scale-100 rotate-0 transition-all dark:scale-0 dark:-rotate-90"
		aria-hidden="true"
	/>
	<MoonIcon
		class="absolute size-5 scale-0 rotate-90 transition-all dark:scale-100 dark:rotate-0"
		aria-hidden="true"
	/>
</Button>
