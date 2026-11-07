<script lang="ts">
	import { Empty } from '#lib/components/state/index.js';
	import { m } from '#lib/paraglide/messages.js';

	// Slice S1 replaces this page with the login form. It exists now because every guarded
	// area redirects here.
</script>

<svelte:head>
	<title>{m.auth_login_title()} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="mx-auto flex max-w-md flex-col gap-6">
	<h1 class="text-3xl font-extrabold tracking-tight">{m.auth_login_title()}</h1>
	<Empty title={m.auth_login_unavailable_title()} description={m.auth_login_unavailable_body()} />
</div>
