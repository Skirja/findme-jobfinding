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
	import { employmentLabel } from './labels';
	import { createSaveExperience } from './queries';
	import {
		experienceSchema,
		experienceTypes,
		orNull,
		splitLines,
		type ExperienceForm
	} from './schemas';
	import type { EntryFormControls } from './entry-form';
	import type { Experience } from './types';

	let { entry, controls }: { entry?: Experience; controls: EntryFormControls } = $props();

	const save = createSaveExperience();
	let formError = $state<string | null>(null);

	function initial(e?: Experience): ExperienceForm {
		return {
			company_name: e?.company_name ?? '',
			position: e?.position ?? '',
			employment_type: e?.employment_type ?? 'internship',
			start_date: e?.start_date ?? '',
			end_date: e?.end_date ?? '',
			is_current: e?.is_current ?? false,
			description: e?.description ?? '',
			achievements: (e?.achievements ?? []).join('\n')
		};
	}

	const form = superForm(
		defaults(
			untrack(() => initial(entry)),
			zod4(experienceSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(experienceSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const d = f.data;
				try {
					await save.mutateAsync({
						id: entry?.id,
						body: {
							company_name: d.company_name,
							position: d.position,
							employment_type: d.employment_type,
							start_date: d.start_date,
							end_date: d.is_current ? null : orNull(d.end_date),
							is_current: d.is_current,
							description: orNull(d.description),
							achievements: splitLines(d.achievements)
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
	<div class="grid gap-4 sm:grid-cols-2">
		<Form.Field {form} name="position">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_position()}</Form.Label>
					<Input {...props} bind:value={$formData.position} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="company_name">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_company()}</Form.Label>
					<Input {...props} autocomplete="organization" bind:value={$formData.company_name} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<div class="grid gap-4 sm:grid-cols-3">
		<Form.Field {form} name="employment_type">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_employment_type()}</Form.Label>
					<NativeSelect {...props} bind:value={$formData.employment_type}>
						{#each experienceTypes as t (t)}
							<option value={t}>{employmentLabel(t)}</option>
						{/each}
					</NativeSelect>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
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
				<Form.Label class="font-normal">{m.profile_field_is_current_work()}</Form.Label>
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
	<Form.Field {form} name="achievements">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_achievements()}</Form.Label>
				<Textarea {...props} rows={3} bind:value={$formData.achievements} />
			{/snippet}
		</Form.Control>
		<Form.Description>{m.profile_field_achievements_hint()}</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
		<Button type="button" variant="outline" onclick={controls.cancel}>{m.profile_cancel()}</Button>
		<Form.Button disabled={$submitting}>
			{$submitting ? m.profile_saving() : m.profile_save()}
		</Form.Button>
	</div>
</form>
