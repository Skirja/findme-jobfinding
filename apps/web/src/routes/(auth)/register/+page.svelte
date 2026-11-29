<script lang="ts">
	import ExternalLinkIcon from '@lucide/svelte/icons/external-link';
	import { page } from '$app/state';
	import { resolve } from '$app/paths';
	import { tick } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { api, isApiError } from '#lib/api/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import AuthCard from '#lib/features/auth/AuthCard.svelte';
	import CheckEmail from '#lib/features/auth/CheckEmail.svelte';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import OAuthButtons from '#lib/features/auth/OAuthButtons.svelte';
	import PasswordChecklist from '#lib/features/auth/PasswordChecklist.svelte';
	import PasswordInput from '#lib/features/auth/PasswordInput.svelte';
	import { authErrorMessage, registerFieldMessage } from '#lib/features/auth/errors.js';
	import { mailLocaleHeaders } from '#lib/features/auth/locale.js';
	import { afterSignIn } from '#lib/features/auth/navigation.js';
	import { authLink, roleParam } from '#lib/features/auth/next.js';
	import { registerSchema, selfServiceRoles } from '#lib/features/auth/schemas.js';
	import { applyValidationErrors } from '#lib/forms/validation.js';
	import { localized, type LocalizedPath } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session, type Role } from '#lib/session.svelte.js';

	const next = $derived(page.url.searchParams.get('next'));
	let formError = $state<string | null>(null);
	/** Set once the account exists: the page turns into "check your email" (auth-comms-04). */
	let registered = $state<{ email: string; role: Role } | null>(null);

	const roleText = {
		seeker: { label: m.auth_role_seeker, desc: m.auth_role_seeker_desc },
		employer: { label: m.auth_role_employer, desc: m.auth_role_employer_desc },
		campus: { label: m.auth_role_campus, desc: m.auth_role_campus_desc }
	};

	const form = superForm(
		defaults(
			{
				email: '',
				password: '',
				// `?role=` from the landing audience cards and pricing preselects the account type.
				role: roleParam(page.url.searchParams.get('role')) ?? 'seeker',
				full_name: '',
				age_confirmed: false,
				terms_accepted: false
			},
			zod4(registerSchema)
		),
		{
			SPA: true,
			validators: zod4(registerSchema),
			resetForm: false,
			// The page stays to show "check your email": re-running the load after the submit
			// would send the new, signed-in account away before it could read that.
			invalidateAll: false,
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				try {
					const { data } = await api.POST('/auth/register', {
						body: { ...f.data, age_confirmed: true, terms_accepted: true },
						headers: mailLocaleHeaders()
					});
					if (!data) return;
					const u = data.data.user;
					session.signIn(data.data.access_token, {
						id: u.id,
						email: u.email,
						role: u.role,
						email_verified: u.email_verified
					});
					registered = { email: u.email, role: u.role };
					await tick();
					document.getElementById('auth-title')?.focus();
				} catch (err) {
					f.valid = false;
					// auth-comms-03: field errors of the server land on their fields, translated;
					// the form-level message is only for what no field can show.
					const fields = isApiError(err)
						? err.errors.flatMap((e) => {
								const message = registerFieldMessage(e.field, e.code);
								return message === null ? [] : [{ ...e, message }];
							})
						: [];
					if (fields.length > 0) applyValidationErrors(f, fields);
					else formError = authErrorMessage(err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;

	const loginHref = $derived(authLink(localized('/login'), { next, role: $formData.role }));

	async function resendVerification() {
		await api.POST('/auth/resend-verification', { headers: mailLocaleHeaders() });
	}
</script>

{#if registered}
	<AuthCard title={m.auth_check_email_title()}>
		<CheckEmail
			email={registered.email}
			continueHref={afterSignIn(next, registered.role) as LocalizedPath}
			resend={resendVerification}
		/>
	</AuthCard>
{:else}
	<AuthCard title={m.auth_register_title()} description={m.auth_register_subtitle()}>
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Fieldset {form} name="role" class="flex flex-col gap-2">
				<Form.Legend class="text-sm font-medium">{m.auth_role_label()}</Form.Legend>
				<RadioGroup.Root bind:value={$formData.role} class="grid gap-2 sm:grid-cols-3">
					{#each selfServiceRoles as role (role)}
						<Form.Control>
							{#snippet children({ props })}
								<Form.Label
									class="flex cursor-pointer flex-col items-start gap-1 rounded-lg border p-3 font-normal has-[[data-state=checked]]:border-primary"
								>
									<span class="flex items-center gap-2 font-medium">
										<RadioGroup.Item value={role} {...props} aria-label={roleText[role].label()} />
										{roleText[role].label()}
									</span>
									<span class="text-xs text-muted-foreground">{roleText[role].desc()}</span>
								</Form.Label>
							{/snippet}
						</Form.Control>
					{/each}
				</RadioGroup.Root>
				<Form.FieldErrors />
			</Form.Fieldset>
			<Form.Field {form} name="full_name">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.auth_full_name()}</Form.Label>
						<Input {...props} autocomplete="name" bind:value={$formData.full_name} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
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
						<PasswordInput {...props} autocomplete="new-password" bind:value={$formData.password} />
					{/snippet}
				</Form.Control>
				<Form.Description>
					<PasswordChecklist password={$formData.password} />
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="age_confirmed">
				<Form.Control>
					{#snippet children({ props })}
						<div class="flex items-start gap-2">
							<Checkbox {...props} bind:checked={$formData.age_confirmed} />
							<Form.Label class="leading-snug font-normal">{m.auth_age_confirm()}</Form.Label>
						</div>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors class="min-h-5" />
			</Form.Field>
			<Form.Field {form} name="terms_accepted">
				<Form.Control>
					{#snippet children({ props })}
						<div class="flex items-start gap-2">
							<Checkbox {...props} bind:checked={$formData.terms_accepted} />
							<Form.Label class="leading-snug font-normal">{m.auth_terms_accept()}</Form.Label>
						</div>
					{/snippet}
				</Form.Control>
				<!-- auth-comms-22: both links open a new tab, and say so to sight and to assistive tech. -->
				<p class="flex flex-wrap gap-x-3 gap-y-1 pl-6 text-xs text-muted-foreground">
					<a
						href={resolve(localized('/legal/terms'))}
						class="inline-flex items-center gap-1 underline"
						target="_blank"
					>
						{m.auth_terms_link()}
						<ExternalLinkIcon class="size-3" aria-hidden="true" />
						<span class="sr-only">{m.auth_new_tab()}</span>
					</a>
					<a
						href={resolve(localized('/legal/privacy'))}
						class="inline-flex items-center gap-1 underline"
						target="_blank"
					>
						{m.auth_privacy_link()}
						<ExternalLinkIcon class="size-3" aria-hidden="true" />
						<span class="sr-only">{m.auth_new_tab()}</span>
					</a>
				</p>
				<Form.FieldErrors class="min-h-5" />
			</Form.Field>
			<Form.Button disabled={$submitting} class="w-full">
				{$submitting ? m.auth_submitting() : m.auth_submit_register()}
			</Form.Button>
		</form>
		<OAuthButtons
			role={$formData.role}
			{next}
			ageConfirmed={$formData.age_confirmed && $formData.terms_accepted}
			showAgeHint
		/>

		{#snippet footer()}
			<p>
				{m.auth_have_account()}
				<a
					href={resolve(loginHref as LocalizedPath)}
					class="font-medium text-primary underline-offset-4 hover:underline"
				>
					{m.auth_login_title()}
				</a>
			</p>
		{/snippet}
	</AuthCard>
{/if}
