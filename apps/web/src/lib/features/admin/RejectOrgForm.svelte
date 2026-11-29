<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './errors';
	import { createOrganizationDecision } from './queries';
	import { charCount, REASON_MAX, reasonBody, reasonSchema } from './schemas';
	import type { AdminOrganization } from './types';

	/** Rejects a pending organization with a required reason (FR-710); "Batal" changes nothing. */
	let { orgId, ondone }: { orgId: string; ondone: (o: AdminOrganization) => void } = $props();

	const decide = createOrganizationDecision();
	let formError = $state<string | null>(null);

	const form = superForm(defaults({ reason: '' }, zod4(reasonSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(reasonSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				ondone(await decide.mutateAsync({ kind: 'reject', id: orgId, body: reasonBody(f.data) }));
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
					placeholder={m.admin_org_reject_placeholder()}
					bind:value={$formData.reason}
					data-testid="decision-reason"
				/>
			{/snippet}
		</Form.Control>
		<Form.Description
			>{m.admin_field_count({ count: reasonLength, max: REASON_MAX })}</Form.Description
		>
		<Form.FieldErrors />
	</Form.Field>

	<Dialog.Footer>
		<Dialog.Close class={buttonVariants({ variant: 'outline' })} disabled={$submitting}>
			{m.admin_cancel()}
		</Dialog.Close>
		<Form.Button
			disabled={$submitting}
			variant="destructive"
			data-variant="destructive"
			data-testid="decision-submit"
		>
			{$submitting ? m.admin_rejecting() : m.admin_org_reject()}
		</Form.Button>
	</Dialog.Footer>
</form>
