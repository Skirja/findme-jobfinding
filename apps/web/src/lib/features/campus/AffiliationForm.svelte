<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { submitError } from '#lib/forms/submit.js';
	import { m } from '#lib/paraglide/messages.js';
	import CampusPicker from './CampusPicker.svelte';
	import { affiliationFormMessages, evidenceProblemMessage } from './errors';
	import { createSubmitAffiliation } from './queries';
	import {
		affiliationBody,
		affiliationInitial,
		affiliationSchema,
		EMAIL_MAX,
		STUDENT_NUMBER_MAX
	} from './schemas';
	import { checkEvidence, EVIDENCE_ACCEPT, EVIDENCE_MAX_MB, uploadEvidence } from './upload';

	/**
	 * Requests a student affiliation (FR-803): the campus, the student number (NIM), an optional
	 * academic email and the student ID card or other evidence, uploaded first.
	 */
	let {
		openCampuses = [],
		onDone
	}: {
		/** Campuses with a pending or verified request: a new one is refused before the upload. */
		openCampuses?: string[];
		onDone?: () => void;
	} = $props();

	const submit = createSubmitAffiliation();
	let formError = $state<string | null>(null);
	let campusName = $state('');
	let file = $state<File | null>(null);
	let fileError = $state<string | null>(null);
	let progress = $state<number | null>(null);
	let fileInput = $state<HTMLInputElement | null>(null);

	function pickFile(e: Event) {
		const f = (e.currentTarget as HTMLInputElement).files?.[0] ?? null;
		file = f;
		const problem = f ? checkEvidence(f) : null;
		fileError = problem ? evidenceProblemMessage(problem) : null;
	}

	const form = superForm(defaults({ ...affiliationInitial }, zod4(affiliationSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(affiliationSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!file) fileError = m.campus_evidence_required();
			if (!f.valid || !file || fileError) {
				f.valid = false;
				return;
			}
			if (openCampuses.includes(f.data.campus_organization_id)) {
				f.valid = false;
				formError = m.campus_err_duplicate();
				return;
			}
			try {
				progress = 0;
				const key = await uploadEvidence(file, (p) => (progress = p));
				await submit.mutateAsync(affiliationBody(f.data, key));
				toast.success(m.campus_submitted_toast());
				// Superforms applies `f` to the form after onUpdate, so clear it here.
				f.data = { ...affiliationInitial };
				clearFile();
				onDone?.();
			} catch (err) {
				formError = submitError(f, err, affiliationFormMessages);
			} finally {
				progress = null;
			}
		}
	});
	const { form: formData, enhance, submitting, errors } = form;

	function clearFile() {
		campusName = '';
		file = null;
		fileError = null;
		if (fileInput) fileInput.value = '';
	}
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<Form.Field {form} name="campus_organization_id">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.campus_field_campus()}</Form.Label>
				<CampusPicker
					id={props.id}
					value={$formData.campus_organization_id
						? { id: $formData.campus_organization_id, name: campusName }
						: null}
					invalid={!!$errors.campus_organization_id}
					onSelect={(c) => {
						$formData.campus_organization_id = c?.id ?? '';
						campusName = c?.name ?? '';
					}}
				/>
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<div class="grid gap-4 sm:grid-cols-2">
		<Form.Field {form} name="student_number">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.campus_field_number()}</Form.Label>
					<Input
						class="max-sm:min-h-11"
						{...props}
						maxlength={STUDENT_NUMBER_MAX}
						autocomplete="off"
						bind:value={$formData.student_number}
					/>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="academic_email">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.campus_field_email()}</Form.Label>
					<Input
						class="max-sm:min-h-11"
						{...props}
						type="email"
						maxlength={EMAIL_MAX}
						autocomplete="email"
						bind:value={$formData.academic_email}
					/>
				{/snippet}
			</Form.Control>
			<Form.Description>{m.campus_field_email_hint()}</Form.Description>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<div class="flex flex-col gap-2">
		<Label for="affiliation-evidence">{m.campus_field_evidence()}</Label>
		<!-- The browser's own file button speaks the browser's language: an outline button with the
		     app's text opens the picker instead, like the other uploads (seeker-12). -->
		<div class="flex flex-wrap items-center gap-3">
			<label
				class={buttonVariants({
					variant: 'outline',
					class:
						'w-fit cursor-pointer has-[:focus-visible]:outline-2 has-[:focus-visible]:outline-offset-2 has-[:focus-visible]:outline-ring has-[:focus-visible]:outline-solid max-sm:min-h-11'
				})}
			>
				<input
					id="affiliation-evidence"
					bind:this={fileInput}
					type="file"
					accept={EVIDENCE_ACCEPT}
					class="sr-only"
					aria-invalid={fileError ? 'true' : undefined}
					aria-describedby="affiliation-evidence-hint"
					onchange={pickFile}
				/>
				{m.campus_evidence_pick()}
			</label>
			{#if file}
				<span class="min-w-0 text-sm break-all">{file.name}</span>
			{/if}
		</div>
		<p id="affiliation-evidence-hint" class="text-sm text-muted-foreground">
			{m.campus_field_evidence_hint({ mb: EVIDENCE_MAX_MB })}
		</p>
		{#if fileError}
			<p class="text-sm text-destructive" role="alert">{fileError}</p>
		{/if}
	</div>
	{#if progress !== null}
		<p class="text-sm text-muted-foreground" aria-live="polite">
			{m.campus_uploading({ percent: Math.round(progress * 100) })}
		</p>
	{/if}
	<div class="flex justify-end">
		<!-- The label says the request is on its way while the evidence uploads (seeker-23). -->
		<Button type="submit" class="max-sm:min-h-11" disabled={$submitting}>
			{$submitting ? m.common_sending() : m.campus_submit()}
		</Button>
	</div>
</form>
