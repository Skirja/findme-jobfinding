<script lang="ts">
	import { untrack } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { m } from '#lib/paraglide/messages.js';
	import { listErrors } from '../errors';
	import { createCategoriesQuery } from '../queries';
	import type { JobForm } from '../schemas';
	import SkillPicker from '../SkillPicker.svelte';
	import { keepEnter } from './attachments';

	/**
	 * Step "Detail" of the job editor (FR-301): category, minimum experience and the required and
	 * nice-to-have skills. Enter in a skill search never submits the form (employer-06).
	 */
	let { form }: { form: SuperForm<JobForm> } = $props();

	// The step is mounted per step with the editor's one form, which never changes.
	const { form: formData, errors } = untrack(() => form);
	const categories = createCategoriesQuery();
	const requiredErrors = $derived(listErrors($errors.required_skills));
	const niceErrors = $derived(listErrors($errors.nice_to_have_skills));
</script>

<div class="grid gap-4 sm:grid-cols-2">
	<Form.Field {form} name="category_id">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_category()}</Form.Label>
				<NativeSelect
					{...props}
					bind:value={$formData.category_id}
					disabled={categories.isPending}
					placeholder={m.jobs_field_category_none()}
				>
					{#each categories.data ?? [] as c (c.id)}
						<optgroup label={c.name}>
							<option value={c.id}>{c.name}</option>
							{#each c.children as child (child.id)}
								<option value={child.id}>{child.name}</option>
							{/each}
						</optgroup>
					{/each}
				</NativeSelect>
			{/snippet}
		</Form.Control>
		{#if categories.isError}
			<p class="text-body-sm text-destructive">{m.jobs_categories_error()}</p>
		{/if}
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="experience_years_min">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_experience_years()}</Form.Label>
				<Input
					{...props}
					type="number"
					min="0"
					max="50"
					inputmode="numeric"
					bind:value={$formData.experience_years_min}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
</div>

<div class="flex flex-col gap-2" {@attach keepEnter}>
	<SkillPicker
		id="required-skills"
		label={m.jobs_field_required_skills()}
		bind:value={$formData.required_skills}
		exclude={$formData.nice_to_have_skills}
		invalid={requiredErrors.length > 0}
	/>
	{#if requiredErrors.length > 0}
		<p class="text-body-sm text-destructive">{requiredErrors.join(' ')}</p>
	{/if}
</div>
<div class="flex flex-col gap-2" {@attach keepEnter}>
	<SkillPicker
		id="nice-skills"
		label={m.jobs_field_nice_skills()}
		bind:value={$formData.nice_to_have_skills}
		exclude={$formData.required_skills}
		invalid={niceErrors.length > 0}
	/>
	{#if niceErrors.length > 0}
		<p class="text-body-sm text-destructive">{niceErrors.join(' ')}</p>
	{/if}
</div>
