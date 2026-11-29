<script lang="ts">
	import { resolve } from '$app/paths';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { api } from '#lib/api/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { authErrorMessage } from '#lib/features/auth/errors.js';
	import { mailLocaleHeaders } from '#lib/features/auth/locale.js';
	import { forgotSchema } from '#lib/features/auth/schemas.js';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';

	let formError = $state<string | null>(null);
	let sent = $state(false);

	const form = superForm(defaults(zod4(forgotSchema)), {
		SPA: true,
		validators: zod4(forgotSchema),
		resetForm: false,
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				await api.POST('/auth/forgot-password', { body: f.data, headers: mailLocaleHeaders() });
				sent = true;
			} catch (err) {
				formError = authErrorMessage(err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<AuthCard
	title={sent ? m.auth_forgot_sent_title() : m.auth_forgot_title()}
	description={sent ? m.auth_forgot_sent_body() : m.auth_forgot_body()}
>
	{#if !sent}
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Field {form} name="email">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.auth_email()}</Form.Label>
						<Input {...props} type="email" autocomplete="email" bind:value={$formData.email} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Button disabled={$submitting} class="w-full">
				{$submitting ? m.auth_submitting() : m.auth_forgot_submit()}
			</Form.Button>
		</form>
	{/if}

	{#snippet footer()}
		<a href={resolve(localized('/login'))} class="text-primary underline-offset-4 hover:underline">
			{m.auth_back_to_login()}
		</a>
	{/snippet}
</AuthCard>
