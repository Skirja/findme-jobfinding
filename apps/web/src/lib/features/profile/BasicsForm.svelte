<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { unsavedGuard } from '#lib/unsaved.svelte.js';
	import { submitError } from './form';
	import { createUpdateProfile } from './queries';
	import { basicsSchema, orNull, type BasicsForm } from './schemas';
	import type { Profile } from './types';

	let { profile }: { profile: Profile } = $props();

	const update = createUpdateProfile();
	let formError = $state<string | null>(null);

	function initial(p: Profile): BasicsForm {
		return {
			full_name: p.full_name,
			headline: p.headline ?? '',
			bio: p.bio ?? '',
			phone: p.phone ?? '',
			location_city: p.location_city ?? '',
			location_province: p.location_province ?? '',
			github: p.social_links.github ?? '',
			linkedin: p.social_links.linkedin ?? '',
			twitter: p.social_links.twitter ?? '',
			website: p.social_links.website ?? ''
		};
	}

	// The form is seeded once from the profile loaded by the page.
	const form = superForm(
		defaults(
			untrack(() => initial(profile)),
			zod4(basicsSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(basicsSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const d = f.data;
				try {
					await update.mutateAsync({
						full_name: d.full_name,
						headline: orNull(d.headline),
						bio: orNull(d.bio),
						phone: orNull(d.phone),
						location_city: orNull(d.location_city),
						location_province: orNull(d.location_province),
						social_links: {
							github: orNull(d.github),
							linkedin: orNull(d.linkedin),
							twitter: orNull(d.twitter),
							website: orNull(d.website)
						}
					});
					saved = JSON.stringify($formData);
					toast.success(m.profile_saved());
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
	// The input as last saved. Superforms clears its tainted state after every submit, a failed
	// save included, so the guard compares the input with this snapshot instead: unsaved input
	// asks before an in-app navigation or the language switch until it has saved (T3, TC-UX-206).
	let saved = JSON.stringify($formData);
	unsavedGuard(() => JSON.stringify($formData) !== saved);
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<div class="grid gap-4 sm:grid-cols-2">
		<Form.Field {form} name="full_name">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_full_name()}</Form.Label>
					<Input {...props} autocomplete="name" bind:value={$formData.full_name} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="headline">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_headline()}</Form.Label>
					<Input {...props} bind:value={$formData.headline} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Field {form} name="bio">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_bio()}</Form.Label>
				<Textarea {...props} rows={4} bind:value={$formData.bio} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<div class="grid gap-4 sm:grid-cols-3">
		<Form.Field {form} name="phone">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_phone()}</Form.Label>
					<Input
						{...props}
						type="tel"
						autocomplete="tel"
						placeholder="+628123456789"
						bind:value={$formData.phone}
					/>
				{/snippet}
			</Form.Control>
			<Form.Description>{m.profile_field_phone_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="location_city">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_city()}</Form.Label>
					<Input {...props} autocomplete="address-level2" bind:value={$formData.location_city} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="location_province">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_province()}</Form.Label>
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
	<fieldset class="grid gap-4 sm:grid-cols-2">
		<legend class="mb-2 text-sm font-semibold">{m.profile_social_title()}</legend>
		{#each [['github', m.profile_field_github()], ['linkedin', m.profile_field_linkedin()], ['twitter', m.profile_field_twitter()], ['website', m.profile_field_website()]] as const as [name, label] (name)}
			<Form.Field {form} {name}>
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{label}</Form.Label>
						<!-- A handle or a URL for the networks; the website is a URL (seeker-23). -->
						<Input
							{...props}
							type={name === 'website' ? 'url' : 'text'}
							inputmode={name === 'website' ? 'url' : undefined}
							autocomplete={name === 'website' ? 'url' : undefined}
							bind:value={$formData[name]}
						/>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>
		{/each}
	</fieldset>
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.profile_saving() : m.profile_save()}
	</Form.Button>
</form>
