<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './form';
	import { inviteRolesFor, memberRoleLabel, roleDescription } from './labels';
	import { createInvite } from './queries';
	import { inviteSchema } from './schemas';
	import type { OrganizationType } from './types';

	/**
	 * Invite a member by email with a role of the organization type (FR-226). What each role may
	 * do is explained next to the choice and describes the select (employer-16).
	 */
	let { type, onDone }: { type: OrganizationType; onDone: () => void } = $props();

	const invite = createInvite();
	let formError = $state<string | null>(null);
	const roles = $derived(inviteRolesFor(type));

	// Starts on the first role of the type; the type never changes while the dialog is open.
	const firstRole = untrack(() => inviteRolesFor(type)[0]);
	const form = superForm(defaults({ email: '', role: firstRole }, zod4(inviteSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(inviteSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				await invite.mutateAsync({ email: f.data.email.trim(), role: f.data.role });
				toast.success(m.org_invite_sent());
				onDone();
			} catch (err) {
				formError = submitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<Form.Field {form} name="email">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.org_field_email()}</Form.Label>
				<Input {...props} type="email" autocomplete="off" bind:value={$formData.email} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="role">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.org_field_role()}</Form.Label>
				<NativeSelect {...props} bind:value={$formData.role}>
					{#each roles as r (r)}
						<option value={r}>{memberRoleLabel(r)}</option>
					{/each}
				</NativeSelect>
			{/snippet}
		</Form.Control>
		<Form.Description>
			<ul class="flex flex-col gap-1">
				{#each roles as r (r)}
					<li>
						<span class="font-semibold text-on-surface">{memberRoleLabel(r)}:</span>
						{roleDescription(r)}
					</li>
				{/each}
			</ul>
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.org_sending() : m.org_invite_send()}
	</Form.Button>
</form>
