<script lang="ts">
	import PreferencesPage from '#lib/features/notifications/PreferencesPage.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.notif_prefs_title()} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<PreferencesPage />
