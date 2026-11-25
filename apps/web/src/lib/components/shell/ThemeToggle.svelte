<script lang="ts">
	import { onMount } from 'svelte';
	import SunIcon from '@lucide/svelte/icons/sun';
	import MoonIcon from '@lucide/svelte/icons/moon';
	import { mode, toggleMode } from 'mode-watcher';
	import IconButton from '#lib/components/patterns/IconButton.svelte';
	import { m } from '#lib/paraglide/messages.js';

	// One button that toggles light↔dark (TC-UI-1203, §Z P0-1); "System" lives in the settings.
	// The tooltip names the theme in use. Prerendered pages show the button before the app has
	// hydrated, when a click would do nothing: it stays disabled until the handler is attached.
	let hydrated = $state(false);
	onMount(() => {
		hydrated = true;
	});

	const tooltip = $derived(
		mode.current === 'dark' ? m.shell_theme_now_dark() : m.shell_theme_now_light()
	);
</script>

<IconButton label={m.shell_theme_toggle()} {tooltip} onclick={toggleMode} disabled={!hydrated}>
	<SunIcon
		class="size-5 scale-100 rotate-0 transition-transform duration-(--dur-medium2) ease-standard motion-reduce:transition-none dark:scale-0 dark:-rotate-90"
		aria-hidden="true"
	/>
	<MoonIcon
		class="absolute size-5 scale-0 rotate-90 transition-transform duration-(--dur-medium2) ease-standard motion-reduce:transition-none dark:scale-100 dark:rotate-0"
		aria-hidden="true"
	/>
</IconButton>
