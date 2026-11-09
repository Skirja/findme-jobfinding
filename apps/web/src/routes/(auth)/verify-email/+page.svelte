<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { onMount } from 'svelte';
	import { api } from '#lib/api/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Loading } from '#lib/components/state/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { authErrorMessage } from '#lib/features/auth/errors.js';
	import { mailLocaleHeaders } from '#lib/features/auth/locale.js';
	import { afterSignIn } from '#lib/features/auth/navigation.js';
	import type { Path } from '$app/types';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	type State = 'pending' | 'done' | 'failed';
	let status = $state<State>('pending');
	let error = $state<string | null>(null);
	let resent = $state(false);
	let resending = $state(false);

	const continueHref = $derived(
		session.role ? afterSignIn(null, session.role) : localized('/login')
	);

	onMount(async () => {
		const token = page.url.searchParams.get('token');
		if (!token) {
			status = 'failed';
			error = m.auth_err_token_invalid();
			return;
		}
		try {
			await api.POST('/auth/verify-email', { body: { token } });
			status = 'done';
			if (session.user) session.setUser({ ...session.user, email_verified: true });
		} catch (err) {
			status = 'failed';
			error = authErrorMessage(err);
		}
	});

	async function resend() {
		resending = true;
		try {
			await api.POST('/auth/resend-verification', { headers: mailLocaleHeaders() });
			resent = true;
		} catch (err) {
			error = authErrorMessage(err);
		} finally {
			resending = false;
		}
	}
</script>

<AuthCard
	title={status === 'done'
		? m.auth_verify_done_title()
		: status === 'failed'
			? m.auth_verify_failed_title()
			: m.auth_verify_title()}
	description={status === 'done' ? m.auth_verify_done_body() : undefined}
>
	{#if status === 'pending'}
		<Loading rows={2} label={m.auth_verify_pending()} />
	{:else if status === 'done'}
		<a href={resolve(continueHref as Path)} class={buttonVariants()}>{m.auth_verify_continue()}</a>
	{:else}
		<FormAlert message={error} />
		<FormAlert message={resent ? m.auth_verify_resent() : null} tone="success" />
		{#if session.status === 'authenticated' && !resent}
			<Button variant="outline" disabled={resending} onclick={resend}>
				{resending ? m.auth_submitting() : m.auth_verify_resend()}
			</Button>
		{:else if session.status !== 'authenticated'}
			<a href={resolve(localized('/login'))} class={buttonVariants({ variant: 'outline' })}>
				{m.auth_login_title()}
			</a>
		{/if}
	{/if}
</AuthCard>
