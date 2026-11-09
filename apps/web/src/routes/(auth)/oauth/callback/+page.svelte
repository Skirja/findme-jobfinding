<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Loading } from '#lib/components/state/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { goAfterSignIn } from '#lib/features/auth/navigation.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	// Auth set the refresh cookie and redirected here (API §4.10). The session bootstrap
	// exchanges it for an access token; then we continue to the validated `next`.
	let failed = $state(false);

	onMount(async () => {
		await session.bootstrap();
		if (session.status === 'authenticated' && session.role) {
			await goAfterSignIn(page.url.searchParams.get('next'), session.role);
		} else {
			failed = true;
		}
	});
</script>

<AuthCard title={m.auth_login_title()}>
	{#if failed}
		<FormAlert message={m.auth_oauth_failed()} />
		<a href={resolve(localized('/login'))} class={buttonVariants({ variant: 'outline' })}>
			{m.auth_back_to_login()}
		</a>
	{:else}
		<Loading rows={2} label={m.auth_oauth_finishing()} />
	{/if}
</AuthCard>
