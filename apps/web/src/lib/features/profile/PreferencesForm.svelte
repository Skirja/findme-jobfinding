<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { submitError } from './form';
	import { employmentLabel, experienceLevelLabel } from './labels';
	import { createUpdateProfile } from './queries';
	import {
		employmentTypes,
		experienceLevels,
		preferencesSchema,
		splitList,
		type PreferencesForm
	} from './schemas';
	import type { Preferences } from './types';

	let { preferences }: { preferences: Preferences } = $props();

	const update = createUpdateProfile();
	let formError = $state<string | null>(null);

	function initial(p: Preferences): PreferencesForm {
		return {
			employment_type: [...(p.employment_type ?? [])],
			experience_level: [...(p.experience_level ?? [])],
			salary_min: p.salary_min == null ? '' : String(p.salary_min),
			salary_max: p.salary_max == null ? '' : String(p.salary_max),
			remote: p.remote == null ? 'any' : p.remote ? 'yes' : 'no',
			industries: (p.industries ?? []).join(', '),
			talent_pool: p.talent_pool ?? false
		};
	}

	const form = superForm(
		defaults(
			untrack(() => initial(preferences)),
			zod4(preferencesSchema)
		),
		{
			SPA: true,
			resetForm: false,
			dataType: 'json',
			validators: zod4(preferencesSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const d = f.data;
				try {
					await update.mutateAsync({
						preferences: {
							employment_type: d.employment_type,
							experience_level: d.experience_level,
							salary_min: d.salary_min === '' ? null : Number(d.salary_min),
							salary_max: d.salary_max === '' ? null : Number(d.salary_max),
							remote: d.remote === 'any' ? null : d.remote === 'yes',
							industries: splitList(d.industries),
							talent_pool: d.talent_pool
						}
					});
					toast.success(m.profile_saved());
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;

	function toggle<T extends string>(list: T[], value: T, on: boolean): T[] {
		return on ? [...new Set([...list, value])] : list.filter((v) => v !== value);
	}
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-5" novalidate>
	<fieldset class="flex flex-col gap-2">
		<legend class="mb-1 text-sm font-medium">{m.profile_field_employment_types()}</legend>
		<div class="flex flex-wrap gap-4">
			{#each employmentTypes as t (t)}
				<div class="flex items-center gap-2">
					<Checkbox
						id="pref-et-{t}"
						checked={$formData.employment_type.includes(t)}
						onCheckedChange={(v) =>
							($formData.employment_type = toggle($formData.employment_type, t, v === true))}
					/>
					<Label for="pref-et-{t}" class="font-normal">{employmentLabel(t)}</Label>
				</div>
			{/each}
		</div>
	</fieldset>
	<fieldset class="flex flex-col gap-2">
		<legend class="mb-1 text-sm font-medium">{m.profile_field_experience_levels()}</legend>
		<div class="flex flex-wrap gap-4">
			{#each experienceLevels as l (l)}
				<div class="flex items-center gap-2">
					<Checkbox
						id="pref-el-{l}"
						checked={$formData.experience_level.includes(l)}
						onCheckedChange={(v) =>
							($formData.experience_level = toggle($formData.experience_level, l, v === true))}
					/>
					<Label for="pref-el-{l}" class="font-normal">{experienceLevelLabel(l)}</Label>
				</div>
			{/each}
		</div>
	</fieldset>
	<div class="grid gap-4 sm:grid-cols-3">
		<Form.Field {form} name="salary_min">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_salary_min()}</Form.Label>
					<Input {...props} inputmode="numeric" bind:value={$formData.salary_min} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="salary_max">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_salary_max()}</Form.Label>
					<Input {...props} inputmode="numeric" bind:value={$formData.salary_max} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="remote">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_remote()}</Form.Label>
					<NativeSelect {...props} bind:value={$formData.remote}>
						<option value="any">{m.profile_remote_any()}</option>
						<option value="yes">{m.profile_remote_yes()}</option>
						<option value="no">{m.profile_remote_no()}</option>
					</NativeSelect>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Field {form} name="industries">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_industries()}</Form.Label>
				<Input {...props} bind:value={$formData.industries} />
			{/snippet}
		</Form.Control>
		<Form.Description>{m.profile_field_industries_hint()}</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	<div class="flex items-start gap-3 rounded-lg border px-3 py-3">
		<Checkbox
			id="pref-talent-pool"
			checked={$formData.talent_pool}
			onCheckedChange={(v) => ($formData.talent_pool = v === true)}
			data-testid="pref-talent-pool"
		/>
		<div class="flex flex-col gap-1">
			<Label for="pref-talent-pool">{m.talent_pref_label()}</Label>
			<p class="text-sm text-muted-foreground">{m.talent_pref_hint()}</p>
		</div>
	</div>
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.profile_saving() : m.profile_save()}
	</Form.Button>
</form>
