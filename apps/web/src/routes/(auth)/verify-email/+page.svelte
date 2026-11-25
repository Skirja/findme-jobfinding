<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { onMount, tick } from 'svelte';
	import { api } from '#lib/api/index.js';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import { Loading } from '#lib/components/state/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { authErrorMessage } from '#lib/features/auth/errors.js';
	import { mailLocaleHeaders } from '#lib/features/auth/locale.js';
	import { afterSignIn } from '#lib/features/auth/navigation.js';
	import { authLink } from '#lib/features/auth/next.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	type State = 'pending' | 'done' | 'failed';
	let status = $state<State>('pending');
	let error = $state<string | null>(null);
	let resent = $state(false);
	let resending = $state(false);

	// auth-comms-16: a new link needs the account, so a signed-out visitor signs in first and
	// lands on the account page, which offers the resend.
	const signInForNewLink = $derived(
		authLink(localized('/login'), { next: localized('/account') }) as LocalizedPath
	);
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
			// The focused button is replaced by the confirmation: focus goes to the heading.
			await tick();
			document.getElementById('auth-title')?.focus();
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
		<a href={resolve(continueHref as LocalizedPath)} class={buttonVariants()}
			>{m.auth_verify_continue()}</a
		>
	{:else}
		<FormAlert message={error} />
		<FormAlert message={resent ? m.auth_verify_resent() : null} tone="success" />
		{#if session.status === 'authenticated' && !resent}
			<Button disabled={resending} onclick={resend}>
				{resending ? m.auth_submitting() : m.auth_request_new_link()}
			</Button>
		{:else if session.status !== 'authenticated'}
			<a href={resolve(signInForNewLink)} class={buttonVariants()}>
				{m.auth_request_new_link()}
			</a>
		{/if}
	{/if}
</AuthCard>
