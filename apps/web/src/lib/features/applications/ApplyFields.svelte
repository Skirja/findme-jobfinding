<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { Badge } from '#lib/components/ui/badge/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import type { Resume } from '#lib/features/profile/types.js';
	import { m } from '#lib/paraglide/messages.js';
	import { isAlreadyApplied } from './errors';
	import { createApply } from './queries';
	import { applyBody, applySchema, charCount, COVER_LETTER_MAX, type ApplyForm } from './schemas';
	import { submitError } from './submit';
	import type { ApplicationCreated } from './types';

	/**
	 * The apply form (FR-331): one of the seeker's resumes (the primary one first) and an optional
	 * cover letter. `idempotencyKey` is fixed while the dialog is open, so a double submit or a
	 * retry replays the first application instead of failing. The input starts from `draft` and is
	 * written back to it on every change, so the panel keeps it when the dialog closes
	 * (seeker-17); a drafted resume that no longer exists falls back to the primary one.
	 */
	let {
		jobId,
		resumes,
		idempotencyKey,
		draft = $bindable(),
		onApplied,
		onAlreadyApplied
	}: {
		jobId: string;
		resumes: Resume[];
		idempotencyKey: string;
		draft: ApplyForm;
		onApplied: (app: ApplicationCreated) => void;
		onAlreadyApplied: () => void;
	} = $props();

	const apply = createApply();
	let formError = $state<string | null>(null);

	const initial = untrack(() => ({
		resume_id: resumes.some((r) => r.id === draft.resume_id)
			? draft.resume_id
			: ((resumes.find((r) => r.is_primary) ?? resumes[0])?.id ?? ''),
		cover_letter: draft.cover_letter
	}));
	const form = superForm(defaults(initial, zod4(applySchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(applySchema),
		onChange() {
			draft = { resume_id: $formData.resume_id, cover_letter: $formData.cover_letter };
		},
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				onApplied(await apply.mutateAsync({ jobId, key: idempotencyKey, body: applyBody(f.data) }));
			} catch (err) {
				if (isAlreadyApplied(err)) {
					onAlreadyApplied();
					return;
				}
				formError = submitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const letterLength = $derived(charCount($formData.cover_letter));
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate data-testid="apply-form">
	<Form.Fieldset {form} name="resume_id">
		<Form.Legend>{m.apps_field_resume()}</Form.Legend>
		<RadioGroup.Root bind:value={$formData.resume_id} name="resume_id" class="gap-3">
			{#each resumes as r (r.id)}
				<div class="flex items-center gap-3 rounded-lg border px-3 py-2">
					<Form.Control>
						{#snippet children({ props })}
							<RadioGroup.Item value={r.id} {...props} data-testid="apply-resume-option" />
							<Form.Label class="flex min-w-0 flex-1 items-center gap-2 font-normal">
								<span class="truncate">{r.file_name}</span>
								{#if r.is_primary}
									<Badge variant="secondary">{m.apps_resume_primary()}</Badge>
								{/if}
							</Form.Label>
						{/snippet}
					</Form.Control>
				</div>
			{/each}
		</RadioGroup.Root>
		<Form.FieldErrors />
	</Form.Fieldset>

	<Form.Field {form} name="cover_letter">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.apps_field_cover_letter()}</Form.Label>
				<Textarea
					{...props}
					rows={6}
					placeholder={m.apps_field_cover_letter_placeholder()}
					bind:value={$formData.cover_letter}
					data-testid="apply-cover-letter"
				/>
			{/snippet}
		</Form.Control>
		<Form.Description data-testid="apply-cover-letter-count">
			{m.apps_field_cover_letter_count({ count: letterLength, max: COVER_LETTER_MAX })}
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<Form.Button disabled={$submitting} class="self-end" data-testid="apply-submit">
		{$submitting ? m.apps_applying() : m.apps_apply_submit()}
	</Form.Button>
</form>
