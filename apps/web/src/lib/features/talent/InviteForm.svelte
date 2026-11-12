<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import type { MyJob } from '#lib/features/jobs-manage/types.js';
	import { selectClass } from '#lib/features/profile/form.js';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './errors';
	import { createInvite, type InviteResult } from './queries';
	import { charCount, inviteMessage, inviteSchema, MESSAGE_MAX } from './schemas';

	/**
	 * The invite form (FR-362): one of the company's active jobs and an optional message. A
	 * repeat for the same candidate and job returns the invitation already sent.
	 */
	let {
		userId,
		jobs,
		onInvited
	}: {
		userId: string;
		jobs: MyJob[];
		onInvited: (r: InviteResult, userId: string) => void;
	} = $props();

	const invite = createInvite();
	let formError = $state<string | null>(null);

	const form = superForm(defaults({ job_id: '', message: '' }, zod4(inviteSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(inviteSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			// The candidate this request is for, kept for a response that arrives after the dialog moved on.
			const to = userId;
			try {
				const result = await invite.mutateAsync({
					userId: to,
					jobId: f.data.job_id,
					message: inviteMessage(f.data)
				});
				// A sent invitation clears the form, so the next candidate never gets this message.
				f.data = { job_id: '', message: '' };
				onInvited(result, to);
			} catch (err) {
				formError = submitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const messageLength = $derived(charCount($formData.message.trim()));
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate data-testid="invite-form">
	<Form.Field {form} name="job_id">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.talent_field_job()}</Form.Label>
				<select
					{...props}
					class={selectClass}
					bind:value={$formData.job_id}
					data-testid="invite-job"
				>
					<option value="">{m.talent_field_job_placeholder()}</option>
					{#each jobs as j (j.id)}
						<option value={j.id}>{j.title}</option>
					{/each}
				</select>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Field {form} name="message">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.talent_field_message()}</Form.Label>
				<Textarea
					{...props}
					rows={5}
					placeholder={m.talent_field_message_placeholder()}
					bind:value={$formData.message}
					data-testid="invite-message"
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			{m.talent_field_message_count({ count: messageLength, max: MESSAGE_MAX })}
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Button disabled={$submitting} class="self-end" data-testid="invite-submit">
		{$submitting ? m.talent_inviting() : m.talent_invite_submit()}
	</Form.Button>
</form>
