<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { submitError } from '#lib/forms/submit.js';
	import { m } from '#lib/paraglide/messages.js';
	import { rejectFormMessages } from './errors';
	import { REASON_MAX, rejectSchema } from './schemas';

	/** The reason of a rejected affiliation, shown to the student (FR-803). */
	let {
		onReject,
		onCancel
	}: { onReject: (reason: string) => Promise<void>; onCancel: () => void } = $props();

	let formError = $state<string | null>(null);

	const form = superForm(defaults({ reason: '' }, zod4(rejectSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(rejectSchema),
		// No SvelteKit applyAction: after a success it resets focus to the page body, over the
		// focus the closing dialog hands on (WCAG 2.4.3).
		applyAction: false,
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				await onReject(f.data.reason.trim());
			} catch (err) {
				formError = submitError(f, err, rejectFormMessages);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<Form.Field {form} name="reason">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.campus_reason()}</Form.Label>
				<Textarea {...props} rows={4} maxlength={REASON_MAX} bind:value={$formData.reason} />
			{/snippet}
		</Form.Control>
		<Form.Description>{m.campus_reason_hint()}</Form.Description>
		<Form.FieldErrors />
	</Form.Field>
	<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
		<Button type="button" variant="outline" onclick={onCancel}>{m.campus_cancel()}</Button>
		<Button type="submit" variant="destructive" disabled={$submitting}>
			{$submitting ? m.campus_rejecting() : m.campus_reject()}
		</Button>
	</div>
</form>
