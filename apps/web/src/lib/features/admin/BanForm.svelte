<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './errors';
	import { createUserAction } from './queries';
	import { charCount, REASON_MAX, reasonBody, reasonSchema } from './schemas';
	import type { AdminUser } from './types';

	/** Bans an account with a reason (FR-705). */
	let { userId, ondone }: { userId: string; ondone: (u: AdminUser) => void } = $props();

	const action = createUserAction();
	let formError = $state<string | null>(null);

	const form = superForm(defaults({ reason: '' }, zod4(reasonSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(reasonSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				ondone(await action.mutateAsync({ kind: 'ban', id: userId, body: reasonBody(f.data) }));
			} catch (err) {
				formError = submitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const reasonLength = $derived(charCount($formData.reason.trim()));
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<Form.Field {form} name="reason">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.admin_field_reason()}</Form.Label>
				<Textarea
					{...props}
					aria-label={m.admin_field_reason()}
					rows={4}
					placeholder={m.admin_field_reason_placeholder()}
					bind:value={$formData.reason}
					data-testid="action-reason"
				/>
			{/snippet}
		</Form.Control>
		<Form.Description
			>{m.admin_field_count({ count: reasonLength, max: REASON_MAX })}</Form.Description
		>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Button
		disabled={$submitting}
		variant="destructive"
		class="self-end"
		data-testid="action-submit"
	>
		{$submitting ? m.admin_saving() : m.admin_user_ban()}
	</Form.Button>
</form>
