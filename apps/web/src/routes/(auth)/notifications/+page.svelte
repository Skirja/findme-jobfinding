<script lang="ts">
	import NotificationCenter from '#lib/features/notifications/NotificationCenter.svelte';
	import { m } from '#lib/paraglide/messages.js';
</script>

<svelte:head>
	<title>{m.notif_title()} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<NotificationCenter />
