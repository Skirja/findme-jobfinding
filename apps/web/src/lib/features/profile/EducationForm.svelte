<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { NativeSelect } from '#lib/components/patterns/index.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './form';
	import { createSaveEducation } from './queries';
	import { degrees, educationSchema, orNull, type EducationForm } from './schemas';
	import type { EntryFormControls } from './entry-form';
	import type { Education } from './types';

	let { entry, controls }: { entry?: Education; controls: EntryFormControls } = $props();

	const save = createSaveEducation();
	let formError = $state<string | null>(null);

	function initial(e?: Education): EducationForm {
		return {
			institution: e?.institution ?? '',
			degree: e?.degree ?? 'S1',
			field_of_study: e?.field_of_study ?? '',
			gpa: e?.gpa ?? '',
			start_date: e?.start_date ?? '',
			end_date: e?.end_date ?? '',
			is_current: e?.is_current ?? false,
			description: e?.description ?? ''
		};
	}

	const form = superForm(
		defaults(
			untrack(() => initial(entry)),
			zod4(educationSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(educationSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const d = f.data;
				try {
					await save.mutateAsync({
						id: entry?.id,
						body: {
							institution: d.institution,
							degree: d.degree,
							field_of_study: orNull(d.field_of_study),
							gpa: orNull(d.gpa),
							start_date: d.start_date,
							end_date: d.is_current ? null : orNull(d.end_date),
							is_current: d.is_current,
							description: orNull(d.description)
						}
					});
					toast.success(m.profile_saved());
					controls.done();
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
	// The input as opened: closing the dialog with other input asks first (T3, seeker-23).
	const opened = JSON.stringify($formData);
	untrack(() => controls.track(() => JSON.stringify($formData) !== opened));
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<Form.Field {form} name="institution">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_institution()}</Form.Label>
				<Input {...props} bind:value={$formData.institution} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<div class="grid gap-4 sm:grid-cols-3">
		<Form.Field {form} name="degree">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_degree()}</Form.Label>
					<NativeSelect {...props} bind:value={$formData.degree}>
						{#each degrees as d (d)}
							<option value={d}>{d}</option>
						{/each}
					</NativeSelect>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="field_of_study" class="sm:col-span-2">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_field_of_study()}</Form.Label>
					<Input {...props} bind:value={$formData.field_of_study} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<div class="grid gap-4 sm:grid-cols-3">
		<Form.Field {form} name="start_date">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_start_date()}</Form.Label>
					<Input {...props} type="date" bind:value={$formData.start_date} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="end_date">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_end_date()}</Form.Label>
					<Input
						{...props}
						type="date"
						disabled={$formData.is_current}
						bind:value={$formData.end_date}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="gpa">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_gpa()}</Form.Label>
					<Input {...props} inputmode="decimal" placeholder="3.75" bind:value={$formData.gpa} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Field {form} name="is_current" class="flex flex-row items-center gap-2">
		<Form.Control>
			{#snippet children({ props })}
				<Checkbox
					{...props}
					bind:checked={$formData.is_current}
					onCheckedChange={(v) => {
						if (v) $formData.end_date = '';
					}}
				/>
				<Form.Label class="font-normal">{m.profile_field_is_current_study()}</Form.Label>
			{/snippet}
		</Form.Control>
	</Form.Field>
	<Form.Field {form} name="description">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_description()}</Form.Label>
				<Textarea {...props} rows={3} bind:value={$formData.description} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
		<Button type="button" variant="outline" onclick={controls.cancel}>{m.profile_cancel()}</Button>
		<Form.Button disabled={$submitting}>
			{$submitting ? m.profile_saving() : m.profile_save()}
		</Form.Button>
	</div>
</form>
