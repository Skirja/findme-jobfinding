<script lang="ts">
	import { tick } from 'svelte';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { api, isApiError } from '#lib/api/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import PasswordChecklist from '#lib/features/auth/PasswordChecklist.svelte';
	import PasswordInput from '#lib/features/auth/PasswordInput.svelte';
	import { authErrorMessage } from '#lib/features/auth/errors.js';
	import { resetSchema } from '#lib/features/auth/schemas.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	const token = $derived(page.url.searchParams.get('token') ?? '');
	let formError = $state<string | null>(null);
	/** The link is invalid, expired or used: offer a new one (auth-comms-16). */
	let tokenInvalid = $state(false);
	let done = $state(false);

	/**
	 * Set when the form (and its focused button) is replaced in place; once Superforms has
	 * finished the submit, focus goes to the page heading.
	 */
	let refocus = false;

	const form = superForm(defaults(zod4(resetSchema)), {
		SPA: true,
		validators: zod4(resetSchema),
		resetForm: false,
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				await api.POST('/auth/reset-password', { body: { token, password: f.data.password } });
				// Every session of the account was revoked, including this browser's.
				await session.logout();
				done = true;
				refocus = true;
			} catch (err) {
				formError = authErrorMessage(err);
				tokenInvalid = isApiError(err) && err.code === 'TOKEN_INVALID';
				refocus = tokenInvalid;
			}
		},
		async onUpdated() {
			if (!refocus) return;
			refocus = false;
			await tick();
			document.getElementById('auth-title')?.focus();
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<AuthCard
	title={done ? m.auth_reset_done_title() : m.auth_reset_title()}
	description={done ? m.auth_reset_done_body() : undefined}
>
	{#if done}
		<a href={resolve(localized('/login'))} class={buttonVariants()}>{m.auth_login_title()}</a>
	{:else if !token}
		<FormAlert message={m.auth_reset_missing_token()} />
		<a href={resolve(localized('/forgot-password'))} class={buttonVariants({ variant: 'outline' })}>
			{m.auth_request_new_link()}
		</a>
	{:else if tokenInvalid}
		<FormAlert message={formError} />
		<a href={resolve(localized('/forgot-password'))} class={buttonVariants()}>
			{m.auth_request_new_link()}
		</a>
	{:else}
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Field {form} name="password">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.auth_new_password()}</Form.Label>
						<PasswordInput {...props} autocomplete="new-password" bind:value={$formData.password} />
					{/snippet}
				</Form.Control>
				<Form.Description>
					<PasswordChecklist password={$formData.password} />
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="confirm">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.auth_confirm_password()}</Form.Label>
						<PasswordInput {...props} autocomplete="new-password" bind:value={$formData.confirm} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Button disabled={$submitting} class="w-full">
				{$submitting ? m.auth_submitting() : m.auth_reset_submit()}
			</Form.Button>
		</form>
	{/if}
</AuthCard>
