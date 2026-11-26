<script lang="ts">
	import { untrack } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import { toast } from 'svelte-sonner';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import AiGenerate from '../ai-generate.svelte';
	import { employmentLabel, levelLabel } from '../labels';
	import { EMPLOYMENT_TYPES, EXPERIENCE_LEVELS, LIMITS, type JobForm } from '../schemas';
	import type { EmploymentType, ExperienceLevel } from '../types';
	import Required from './Required.svelte';

	/**
	 * Step "Dasar" of the job editor (FR-301, FR-310): what a draft needs (title, description) and
	 * what job seekers read first (type, level, location, requirements), with the AI draft
	 * (FR-641, employers only).
	 */
	let {
		form,
		aiAllowed,
		companyName
	}: { form: SuperForm<JobForm>; aiAllowed: boolean; companyName: string } = $props();

	// The step is mounted per step with the editor's one form, which never changes.
	const { form: formData, errors } = untrack(() => form);
	const descriptionLength = $derived($formData.description.trim().length);
	const typeOptions = EMPLOYMENT_TYPES.map((t) => ({ value: t, label: employmentLabel(t) }));
	const levelOptions = EXPERIENCE_LEVELS.map((l) => ({ value: l, label: levelLabel(l) }));

	/**
	 * Only an internship has a duration (employer-08), and step "Kompensasi" asks for it only
	 * then: another type drops the value and its error, so a hidden field never holds the form.
	 */
	function setType(type: EmploymentType) {
		$formData.employment_type = type;
		if (type === 'internship') return;
		$formData.duration_months = null;
		errors.update((e) => ({ ...e, duration_months: undefined }));
	}
</script>

<Form.Field {form} name="title">
	<Form.Control>
		{#snippet children({ props })}
			<Form.Label>{m.jobs_field_title()}<Required /></Form.Label>
			<Input
				{...props}
				aria-required="true"
				maxlength={LIMITS.titleMax}
				bind:value={$formData.title}
			/>
		{/snippet}
	</Form.Control>
	<Form.Description>{m.jobs_field_title_hint({ min: LIMITS.titleMin })}</Form.Description>
	<Form.FieldErrors />
</Form.Field>

<div class="grid gap-4 sm:grid-cols-2">
	<Form.Field {form} name="employment_type">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_employment_type()}</Form.Label>
				<NativeSelect
					{...props}
					options={typeOptions}
					bind:value={() => $formData.employment_type, (v) => setType(v as EmploymentType)}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="experience_level">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_experience_level()}</Form.Label>
				<NativeSelect
					{...props}
					options={levelOptions}
					bind:value={
						() => $formData.experience_level,
						(v) => ($formData.experience_level = v as ExperienceLevel)
					}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="location_city">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_city()}</Form.Label>
				<Input {...props} maxlength={LIMITS.locationMax} bind:value={$formData.location_city} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="location_province">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_province()}</Form.Label>
				<Input {...props} maxlength={LIMITS.locationMax} bind:value={$formData.location_province} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
</div>
<Form.Field {form} name="is_remote" class="flex min-h-11 flex-row items-center gap-3">
	<Form.Control>
		{#snippet children({ props })}
			<Checkbox {...props} bind:checked={$formData.is_remote} />
			<Form.Label class="font-normal">{m.jobs_field_remote()}</Form.Label>
		{/snippet}
	</Form.Control>
</Form.Field>

{#if aiAllowed}
	<div class="flex justify-end">
		<AiGenerate
			title={$formData.title}
			skills={[...$formData.required_skills, ...$formData.nice_to_have_skills]}
			employmentType={$formData.employment_type}
			experienceLevel={$formData.experience_level}
			{companyName}
			hasContent={$formData.description.trim() !== '' || $formData.requirements.trim() !== ''}
			onApply={(draft, title) => {
				// The job takes the title the draft was written for (the dialog warns).
				$formData.title = title;
				$formData.description = draft.description;
				$formData.requirements = draft.requirements;
				toast.success(m.jobs_ai_applied());
			}}
		/>
	</div>
{/if}
<Form.Field {form} name="description">
	<Form.Control>
		{#snippet children({ props })}
			<Form.Label>{m.jobs_field_description()}<Required /></Form.Label>
			<Textarea
				{...props}
				aria-required="true"
				rows={10}
				maxlength={LIMITS.descriptionMax}
				bind:value={$formData.description}
			/>
		{/snippet}
	</Form.Control>
	<Form.Description>
		{m.jobs_field_description_hint({ min: LIMITS.descriptionMin, count: descriptionLength })}
	</Form.Description>
	<Form.FieldErrors />
</Form.Field>
<Form.Field {form} name="requirements">
	<Form.Control>
		{#snippet children({ props })}
			<Form.Label>{m.jobs_field_requirements()}</Form.Label>
			<Textarea
				{...props}
				rows={6}
				maxlength={LIMITS.requirementsMax}
				bind:value={$formData.requirements}
			/>
		{/snippet}
	</Form.Control>
	<Form.Description>{m.jobs_field_requirements_hint()}</Form.Description>
	<Form.FieldErrors />
</Form.Field>
