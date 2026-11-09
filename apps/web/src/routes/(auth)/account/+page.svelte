<script lang="ts">
	import { useQueryClient } from '@tanstack/svelte-query';
	import { toast } from 'svelte-sonner';
	import { api } from '#lib/api/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Card from '#lib/components/ui/card/index.js';
	import ChangePasswordForm from '#lib/features/auth/ChangePasswordForm.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import SessionList from '#lib/features/auth/SessionList.svelte';
	import { authErrorMessage } from '#lib/features/auth/errors.js';
	import { mailLocaleHeaders } from '#lib/features/auth/locale.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	const queryClient = useQueryClient();
	let resending = $state(false);

	async function resend() {
		resending = true;
		try {
			await api.POST('/auth/resend-verification', { headers: mailLocaleHeaders() });
			toast.success(m.auth_verify_resent());
		} catch (err) {
			toast.error(authErrorMessage(err));
		} finally {
			resending = false;
		}
	}
</script>

<svelte:head>
	<title>{m.auth_account_title()} | FINDME</title>
	<meta name="robots" content="noindex" />
</svelte:head>

<div class="mx-auto flex w-full max-w-3xl flex-col gap-6">
	<div class="flex flex-col gap-1">
		<h1 class="text-3xl font-extrabold tracking-tight">{m.auth_account_title()}</h1>
		{#if session.user}
			<p class="text-muted-foreground">{m.auth_account_email({ email: session.user.email })}</p>
		{/if}
	</div>

	{#if session.user && !session.user.email_verified}
		<div class="flex flex-col gap-2 sm:flex-row sm:items-center">
			<div class="flex-1"><FormAlert message={m.auth_verify_unverified()} tone="info" /></div>
			<Button variant="outline" disabled={resending} onclick={resend}>
				{resending ? m.auth_submitting() : m.auth_verify_resend()}
			</Button>
		</div>
	{/if}

	<Card.Root>
		<Card.Header>
			<h2 class="text-lg font-semibold">{m.auth_change_password_title()}</h2>
			<Card.Description>{m.auth_change_password_body()}</Card.Description>
		</Card.Header>
		<Card.Content>
			<ChangePasswordForm
				onChanged={() => queryClient.invalidateQueries({ queryKey: ['auth', 'sessions'] })}
			/>
		</Card.Content>
	</Card.Root>

	<Card.Root>
		<Card.Header>
			<h2 class="text-lg font-semibold">{m.auth_sessions_title()}</h2>
			<Card.Description>{m.auth_sessions_body()}</Card.Description>
		</Card.Header>
		<Card.Content class="flex flex-col gap-4">
			<SessionList />
		</Card.Content>
	</Card.Root>
</div>
