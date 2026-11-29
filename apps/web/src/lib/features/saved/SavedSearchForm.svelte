<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { submitError } from '#lib/forms/submit.js';
	import { isApiError } from '#lib/api/errors.js';
	import { m } from '#lib/paraglide/messages.js';
	import { searchErrorMessage, searchFormMessages } from './errors';
	import { FREQUENCIES } from './filters';
	import { frequencyLabel } from './labels';
	import { NAME_MAX, savedSearchSchema, type SavedSearchForm } from './schemas';

	/**
	 * The name and alert frequency of a saved search (FR-354, FR-356). `onSave` sends the
	 * values; a failure is shown on the form and the typed values are kept.
	 */
	let {
		initial,
		submitLabel,
		onSave
	}: {
		initial: SavedSearchForm;
		submitLabel: string;
		onSave: (v: SavedSearchForm) => Promise<void>;
	} = $props();

	let formError = $state<string | null>(null);

	const form = superForm(
		defaults(
			untrack(() => ({ ...initial })),
			zod4(savedSearchSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(savedSearchSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				try {
					await onSave(f.data);
				} catch (err) {
					// Errors on the filters (not fields of this form) are one form-level message.
					if (isApiError(err) && err.errors.some((e) => e.field !== 'name')) {
						f.valid = false;
						formError = searchErrorMessage(err);
					} else {
						formError = submitError(f, err, searchFormMessages);
					}
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form
	method="POST"
	use:enhance
	class="flex flex-col gap-4"
	novalidate
	data-testid="saved-search-form"
>
	<Form.Field {form} name="name">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.saved_field_name()}</Form.Label>
				<Input
					{...props}
					maxlength={NAME_MAX}
					placeholder={m.saved_field_name_placeholder()}
					bind:value={$formData.name}
					data-testid="saved-search-name"
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="alert_frequency">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.saved_field_frequency()}</Form.Label>
				<NativeSelect
					{...props}
					bind:value={$formData.alert_frequency}
					data-testid="saved-search-frequency"
				>
					{#each FREQUENCIES as f (f)}
						<option value={f}>{frequencyLabel(f)}</option>
					{/each}
				</NativeSelect>
			{/snippet}
		</Form.Control>
		<Form.Description>{m.saved_field_frequency_hint()}</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Button disabled={$submitting} class="self-end" data-testid="saved-search-submit">
		{$submitting ? m.saved_saving() : submitLabel}
	</Form.Button>
</form>
