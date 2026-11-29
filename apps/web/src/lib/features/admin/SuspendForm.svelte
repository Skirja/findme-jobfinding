<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './errors';
	import { createUserAction } from './queries';
	import {
		charCount,
		DEFAULT_DURATION,
		DURATION_MAX,
		DURATION_MIN,
		REASON_MAX,
		suspendBody,
		suspendSchema
	} from './schemas';
	import type { AdminUser } from './types';

	/** Suspends an account for 1..365 days with a reason (FR-704); "Batal" changes nothing. */
	let { userId, ondone }: { userId: string; ondone: (u: AdminUser) => void } = $props();

	const action = createUserAction();
	let formError = $state<string | null>(null);

	const form = superForm(
		defaults({ reason: '', duration_days: DEFAULT_DURATION }, zod4(suspendSchema)),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(suspendSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				try {
					ondone(
						await action.mutateAsync({ kind: 'suspend', id: userId, body: suspendBody(f.data) })
					);
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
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

	<Form.Field {form} name="duration_days">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.admin_field_duration()}</Form.Label>
				<Input
					{...props}
					type="number"
					inputmode="numeric"
					min={DURATION_MIN}
					max={DURATION_MAX}
					step={1}
					bind:value={$formData.duration_days}
					data-testid="action-duration"
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			{m.admin_field_duration_hint({ min: DURATION_MIN, max: DURATION_MAX })}
		</Form.Description>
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
			data-testid="action-submit"
		>
			{$submitting ? m.admin_suspending() : m.admin_user_suspend()}
		</Form.Button>
	</Dialog.Footer>
</form>
