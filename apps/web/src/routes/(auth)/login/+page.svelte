<script lang="ts">
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { api } from '#lib/api/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import OAuthButtons from '#lib/features/auth/OAuthButtons.svelte';
	import PasswordInput from '#lib/features/auth/PasswordInput.svelte';
	import { authErrorMessage, oauthErrorMessage } from '#lib/features/auth/errors.js';
	import { goAfterSignIn } from '#lib/features/auth/navigation.js';
	import { authLink } from '#lib/features/auth/next.js';
	import { loginSchema } from '#lib/features/auth/schemas.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';

	const next = $derived(page.url.searchParams.get('next'));
	// The guest funnel (H-03): "Daftar" keeps where the visitor was going and the chosen role.
	const registerHref = $derived(
		authLink(localized('/register'), { next, role: page.url.searchParams.get('role') })
	);
	let formError = $state<string | null>(null);
	const oauthCode = $derived(page.url.searchParams.get('error'));
	const oauthError = $derived(oauthErrorMessage(oauthCode));

	const form = superForm(defaults(zod4(loginSchema)), {
		SPA: true,
		validators: zod4(loginSchema),
		resetForm: false,
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				const { data } = await api.POST('/auth/login', { body: f.data });
				if (!data) return;
				const u = data.data.user;
				session.signIn(data.data.access_token, {
					id: u.id,
					email: u.email,
					role: u.role,
					email_verified: u.email_verified
				});
				await goAfterSignIn(next, u.role);
			} catch (err) {
				formError = authErrorMessage(err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<AuthCard title={m.auth_login_title()} description={m.auth_login_subtitle()}>
	<FormAlert message={oauthError}>
		<!-- A new OAuth account confirms its age on the sign-up page (auth-comms-02). -->
		{#if oauthCode === 'age_confirmation_required'}
			<a
				href={resolve(registerHref as LocalizedPath)}
				class="font-medium text-primary underline underline-offset-4"
				data-testid="oauth-age-register"
			>
				{m.auth_oauth_age_register_link()}
			</a>
		{/if}
	</FormAlert>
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
		<Form.Field {form} name="password">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.auth_password()}</Form.Label>
					<PasswordInput
						{...props}
						autocomplete="current-password"
						bind:value={$formData.password}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
			<a
				href={resolve(localized('/forgot-password'))}
				class="block text-right text-sm text-primary underline-offset-4 hover:underline"
			>
				{m.auth_forgot_link()}
			</a>
		</Form.Field>
		<Form.Button disabled={$submitting} class="w-full">
			{$submitting ? m.auth_submitting() : m.auth_submit_login()}
		</Form.Button>
	</form>
	<OAuthButtons {next} />

	{#snippet footer()}
		<p>
			{m.auth_no_account()}
			<a
				href={resolve(registerHref as LocalizedPath)}
				class="font-medium text-primary underline-offset-4 hover:underline"
			>
				{m.shell_nav_register()}
			</a>
		</p>
	{/snippet}
</AuthCard>
