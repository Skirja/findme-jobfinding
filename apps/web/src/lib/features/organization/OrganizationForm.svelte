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
	import { createCreateOrganization, createUpdateOrganization } from './queries';
	import { organizationBody, organizationSchema, type OrganizationForm } from './schemas';
	import type { Organization, OrganizationType } from './types';

	/**
	 * Basic organization fields (FR-221). Without `organization` it creates one of `type`;
	 * with it, it edits that one. Company-only fields are hidden for a campus.
	 */
	let {
		type,
		organization,
		onCreated
	}: { type: OrganizationType; organization?: Organization; onCreated?: () => void } = $props();

	const create = createCreateOrganization();
	const update = createUpdateOrganization();
	let formError = $state<string | null>(null);
	const isCompany = $derived(type === 'company');

	function initial(o: Organization | undefined): OrganizationForm {
		return {
			name: o?.name ?? '',
			description: o?.description ?? '',
			industry: o?.industry ?? '',
			website: o?.website ?? '',
			location_city: o?.location_city ?? '',
			location_province: o?.location_province ?? '',
			employee_count: o?.employee_count == null ? '' : String(o.employee_count)
		};
	}

	// The form is seeded once from the organization loaded by the page.
	const form = superForm(
		defaults(
			untrack(() => initial(organization)),
			zod4(organizationSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(organizationSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const body = organizationBody(type, f.data);
				try {
					if (organization) {
						await update.mutateAsync(body);
						toast.success(m.org_saved());
					} else {
						await create.mutateAsync({ ...body, type });
						toast.success(m.org_created());
						onCreated?.();
					}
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
	<Form.Field {form} name="name">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.org_field_name()}</Form.Label>
				<Input {...props} autocomplete="organization" bind:value={$formData.name} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="description">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.org_field_description()}</Form.Label>
				<Textarea {...props} rows={5} bind:value={$formData.description} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<div class="grid gap-4 sm:grid-cols-2">
		{#if isCompany}
			<Form.Field {form} name="industry">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.org_field_industry()}</Form.Label>
						<Input {...props} bind:value={$formData.industry} />
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
			<Form.Field {form} name="employee_count">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.org_field_employee_count()}</Form.Label>
						<Input
							{...props}
							type="number"
							min="1"
							inputmode="numeric"
							bind:value={$formData.employee_count}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		{/if}
		<Form.Field {form} name="website">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_website()}</Form.Label>
					<Input
						{...props}
						type="url"
						autocomplete="url"
						placeholder="https://"
						bind:value={$formData.website}
					/>
				{/snippet}
			</Form.Control>
			<Form.Description>{m.org_field_website_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="location_city">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_city()}</Form.Label>
					<Input {...props} autocomplete="address-level2" bind:value={$formData.location_city} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="location_province">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.org_field_province()}</Form.Label>
					<Input
						{...props}
						autocomplete="address-level1"
						bind:value={$formData.location_province}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Button disabled={$submitting} class="self-start">
		{#if $submitting}
			{m.org_saving()}
		{:else}
			{organization ? m.org_save() : m.org_create_submit()}
		{/if}
	</Form.Button>
</form>
