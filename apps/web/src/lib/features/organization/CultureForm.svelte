<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './form';
	import { createUpdateCulture } from './queries';
	import { cultureBody, cultureSchema, type CultureForm } from './schemas';
	import type { Organization } from './types';

	/** Company culture and benefits (FR-224); one entry per line. */
	let { organization }: { organization: Organization } = $props();

	const save = createUpdateCulture();
	let formError = $state<string | null>(null);

	function initial(o: Organization): CultureForm {
		return {
			values: (o.culture?.values ?? []).join('\n'),
			description: o.culture?.description ?? '',
			benefits: o.benefits.join('\n')
		};
	}

	const form = superForm(
		defaults(
			untrack(() => initial(organization)),
			zod4(cultureSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(cultureSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				try {
					await save.mutateAsync(cultureBody(f.data));
					toast.success(m.org_saved());
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex w-full max-w-2xl flex-col gap-4" novalidate>
	<div class="grid gap-4 sm:grid-cols-2">
		<Form.Field {form} name="values">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_values()}</Form.Label>
					<Textarea {...props} rows={5} bind:value={$formData.values} />
				{/snippet}
			</Form.Control>
			<Form.Description>{m.org_lines_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="benefits">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_benefits()}</Form.Label>
					<Textarea {...props} rows={5} bind:value={$formData.benefits} />
				{/snippet}
			</Form.Control>
			<Form.Description>{m.org_lines_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Field {form} name="description">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.org_field_culture_description()}</Form.Label>
				<Textarea {...props} rows={4} bind:value={$formData.description} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.org_saving() : m.org_save()}
	</Form.Button>
</form>
