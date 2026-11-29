<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { api, isApiError } from '#lib/api/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { applyValidationErrors } from '#lib/forms/validation.js';
	import { m } from '#lib/paraglide/messages.js';
	import FormAlert from './FormAlert.svelte';
	import PasswordChecklist from './PasswordChecklist.svelte';
	import PasswordInput from './PasswordInput.svelte';
	import { authErrorMessage, serverFieldMessage } from './errors';
	import { changePasswordSchema } from './schemas';

	let { onChanged }: { onChanged?: () => void } = $props();

	let formError = $state<string | null>(null);

	const form = superForm(defaults(zod4(changePasswordSchema)), {
		SPA: true,
		validators: zod4(changePasswordSchema),
		// Superforms clears the fields when the form is still valid after onUpdate, so a
		// failure marks it invalid to keep what the user typed.
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				await api.POST('/auth/change-password', {
					body: { current_password: f.data.current_password, new_password: f.data.new_password }
				});
				toast.success(m.auth_change_password_done());
				onChanged?.();
			} catch (err) {
				f.valid = false;
				if (isApiError(err) && err.errors.length > 0) {
					applyValidationErrors(
						f,
						err.errors.map((e) => ({
							...e,
							message: serverFieldMessage(e.field, e.code) ?? m.auth_err_generic()
						}))
					);
				} else {
					formError = authErrorMessage(err);
				}
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<Form.Field {form} name="current_password">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.auth_current_password()}</Form.Label>
				<PasswordInput
					{...props}
					autocomplete="current-password"
					bind:value={$formData.current_password}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="new_password">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.auth_new_password()}</Form.Label>
				<PasswordInput {...props} autocomplete="new-password" bind:value={$formData.new_password} />
			{/snippet}
		</Form.Control>
		<Form.Description>
			<PasswordChecklist password={$formData.new_password} />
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
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.auth_submitting() : m.auth_change_password_submit()}
	</Form.Button>
</form>
