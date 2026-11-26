<script lang="ts">
	import { untrack } from 'svelte';
	import type { SuperForm } from 'sveltekit-superforms';
	import { resolve } from '$app/paths';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import CampusPicker from '#lib/features/campus/CampusPicker.svelte';
	import { localized } from '#lib/nav.js';
	import { m } from '#lib/paraglide/messages.js';
	import { visibilityLabel } from '../labels';
	import { createEntitlementsQuery } from '../queries';
	import { VISIBILITIES, type Audience, type JobForm } from '../schemas';
	import type { Visibility } from '../types';
	import { keepEnter } from './attachments';

	/**
	 * Step "Target" of the job editor: who sees the job (FR-802; chosen once, on a new job of a
	 * company; a fixed campus audience is shown above the steps by the editor) and the premium
	 * flags the plan allows (FR-307, FR-308). Enter in the campus search never submits the form
	 * (employer-06).
	 */
	let {
		form,
		audienceEditable,
		campus
	}: { form: SuperForm<JobForm>; audienceEditable: boolean; campus?: Audience } = $props();

	// The step is mounted per step with the editor's one form, which never changes.
	const { form: formData, errors } = untrack(() => form);
	const entitlements = createEntitlementsQuery();
	const featuredAllowed = $derived(entitlements.data?.featured ?? false);
	const sponsoredAllowed = $derived(entitlements.data?.sponsored ?? false);
	const visibilityOptions = VISIBILITIES.map((v) => ({ value: v, label: visibilityLabel(v) }));
	const picked = $derived(
		$formData.audience_organization_id
			? { id: $formData.audience_organization_id, name: $formData.audience_name }
			: null
	);

	function setVisibility(v: string) {
		$formData.visibility = v as Visibility;
		if (v === 'public') {
			$formData.audience_organization_id = '';
			$formData.audience_name = '';
		}
	}
</script>

{#if audienceEditable}
	<Form.Field {form} name="visibility">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.jobs_field_visibility()}</Form.Label>
				<NativeSelect
					{...props}
					options={visibilityOptions}
					bind:value={() => $formData.visibility, setVisibility}
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>{m.jobs_field_visibility_hint()}</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	{#if $formData.visibility === 'campus_only'}
		<Form.Field {form} name="audience_organization_id">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.jobs_field_audience()}</Form.Label>
					<div {@attach keepEnter}>
						<CampusPicker
							id={props.id}
							value={picked}
							invalid={!!$errors.audience_organization_id}
							onSelect={(c) => {
								$formData.audience_organization_id = c?.id ?? '';
								$formData.audience_name = c?.name ?? '';
							}}
						/>
					</div>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	{/if}
{:else if $formData.visibility !== 'campus_only'}
	<p class="text-body-md text-on-surface-variant" data-testid="job-audience">
		{visibilityLabel('public')}
	</p>
{/if}

<fieldset class="flex flex-col gap-2">
	<legend class="mb-1 text-title-sm text-on-surface">{m.jobs_section_premium()}</legend>
	<Form.Field {form} name="is_featured" class="flex min-h-11 flex-row items-center gap-3">
		<Form.Control>
			{#snippet children({ props })}
				<Checkbox
					{...props}
					bind:checked={$formData.is_featured}
					disabled={!featuredAllowed && !$formData.is_featured}
				/>
				<Form.Label class="font-normal">{m.jobs_field_featured()}</Form.Label>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="is_sponsored" class="flex min-h-11 flex-row items-center gap-3">
		<Form.Control>
			{#snippet children({ props })}
				<Checkbox
					{...props}
					bind:checked={$formData.is_sponsored}
					disabled={!sponsoredAllowed && !$formData.is_sponsored}
				/>
				<Form.Label class="font-normal">{m.jobs_field_sponsored()}</Form.Label>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	{#if !campus && entitlements.isSuccess && (!featuredAllowed || !sponsoredAllowed)}
		<p class="text-body-md text-on-surface-variant">
			{m.jobs_premium_locked()}
			<a
				class="font-medium text-primary underline underline-offset-4"
				href={resolve(localized('/employer/billing'))}>{m.jobs_premium_upgrade()}</a
			>
		</p>
	{:else if entitlements.isError}
		<p class="text-body-md text-on-surface-variant">{m.jobs_premium_unknown()}</p>
	{/if}
</fieldset>
