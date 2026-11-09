<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { toast } from 'svelte-sonner';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './form';
	import { createUpdateAcademic } from './queries';
	import { academicBody, academicSchema, type AcademicForm } from './schemas';
	import type { Organization } from './types';

	/** Campus academic metadata (FR-224); lists one entry per line. */
	let { organization }: { organization: Organization } = $props();

	const save = createUpdateAcademic();
	let formError = $state<string | null>(null);

	function initial(o: Organization): AcademicForm {
		const a = o.academic_metadata;
		return {
			accreditation: a?.accreditation ?? '',
			faculties: (a?.faculties ?? []).join('\n'),
			study_programs: (a?.study_programs ?? []).join('\n'),
			student_count: a?.student_count == null ? '' : String(a.student_count)
		};
	}

	const form = superForm(
		defaults(
			untrack(() => initial(organization)),
			zod4(academicSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(academicSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				try {
					await save.mutateAsync(academicBody(f.data));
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
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<div class="grid gap-4 sm:grid-cols-2">
		<Form.Field {form} name="accreditation">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_accreditation()}</Form.Label>
					<Input {...props} bind:value={$formData.accreditation} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="student_count">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_student_count()}</Form.Label>
					<Input
						{...props}
						type="number"
						min="0"
						inputmode="numeric"
						bind:value={$formData.student_count}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="faculties">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_faculties()}</Form.Label>
					<Textarea {...props} rows={5} bind:value={$formData.faculties} />
				{/snippet}
			</Form.Control>
			<Form.Description>{m.org_lines_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="study_programs">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_study_programs()}</Form.Label>
					<Textarea {...props} rows={5} bind:value={$formData.study_programs} />
				{/snippet}
			</Form.Control>
			<Form.Description>{m.org_lines_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.org_saving() : m.org_save()}
	</Form.Button>
</form>
