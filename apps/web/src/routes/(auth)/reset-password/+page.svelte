<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { api } from '#lib/api/index.js';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { authErrorMessage } from '#lib/features/auth/errors.js';
	import { resetSchema } from '#lib/features/auth/schemas.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	const token = $derived(page.url.searchParams.get('token') ?? '');
	let formError = $state<string | null>(null);
	let done = $state(false);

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
			} catch (err) {
				formError = authErrorMessage(err);
			}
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
			{m.auth_forgot_submit()}
		</a>
	{:else}
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Field {form} name="password">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.auth_new_password()}</Form.Label>
						<Input
							{...props}
							type="password"
							autocomplete="new-password"
							bind:value={$formData.password}
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>{m.auth_password_hint()}</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="confirm">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.auth_confirm_password()}</Form.Label>
						<Input
							{...props}
							type="password"
							autocomplete="new-password"
							bind:value={$formData.confirm}
						/>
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
