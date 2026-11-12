<script lang="ts">
	import SparklesIcon from '@lucide/svelte/icons/sparkles';
	import { get } from 'svelte/store';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { Button, buttonVariants } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { submitError } from '#lib/forms/submit.js';
	import { m } from '#lib/paraglide/messages.js';
	import {
		AI_KEYWORDS_MAX,
		aiGenerateInitial,
		aiGenerateMessages,
		aiGenerateSchema,
		createGenerateJobDescription,
		generateBody,
		type JobDescriptionDraft
	} from './ai-generate';
	import { listErrors } from './errors';
	import JobDescription from './JobDescription.svelte';
	import { LIMITS } from './schemas';
	import type { EmploymentType, ExperienceLevel, PickedSkill } from './types';

	/**
	 * "Generate with AI" in the job editor (FR-641, FR-642): a dialog that asks for the title
	 * and keywords, shows the generated draft, and hands it to the editor with `onApply`, where
	 * it stays editable. Only employers see it (ADR-0027 §1).
	 */
	let {
		title,
		skills,
		employmentType,
		experienceLevel,
		companyName,
		hasContent,
		onApply
	}: {
		/** The editor's current title and skills seed the form each time the dialog opens. */
		title: string;
		skills: readonly PickedSkill[];
		employmentType: EmploymentType;
		experienceLevel: ExperienceLevel;
		companyName: string;
		/** True when the editor already has a description or requirements to replace. */
		hasContent: boolean;
		/** Receives the draft and the title it was generated for (the editor takes both). */
		onApply: (draft: JobDescriptionDraft, title: string) => void;
	} = $props();

	const generate = createGenerateJobDescription();
	let open = $state(false);
	let draft = $state<JobDescriptionDraft | null>(null);
	let draftTitle = $state('');
	let formError = $state<string | null>(null);
	// The running generation; closing the dialog cancels it, so a late answer never lands in a
	// reopened dialog.
	let running: AbortController | null = null;
	// The editor title changes when the draft is used for another title.
	const titleChanges = $derived(
		draft !== null && title.trim() !== '' && title.trim().split(/\s+/).join(' ') !== draftTitle
	);

	const form = superForm(defaults(aiGenerateInitial('', []), zod4(aiGenerateSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(aiGenerateSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) {
				// Superforms applies a refused submit a moment later; keep what was typed meanwhile.
				f.data = { ...get(form.form) };
				return;
			}
			const body = generateBody(f.data, {
				employment_type: employmentType,
				experience_level: experienceLevel,
				company_name: companyName
			});
			running?.abort();
			const call = new AbortController();
			running = call;
			try {
				const answer = await generate.mutateAsync({ body, signal: call.signal });
				if (call.signal.aborted) return;
				draftTitle = body.title;
				draft = answer;
			} catch (err) {
				if (call.signal.aborted) return;
				formError = submitError(f, err, aiGenerateMessages);
			} finally {
				if (running === call) running = null;
			}
		}
	});
	const { form: formData, enhance, submitting, errors } = form;

	// Leaving the page cancels a running generation too.
	$effect(() => () => running?.abort());

	function openChange(next: boolean) {
		open = next;
		running?.abort();
		running = null;
		if (next) {
			draft = null;
			formError = null;
			form.reset({ data: aiGenerateInitial(title, skills) });
		}
	}

	function apply() {
		if (!draft) return;
		onApply(draft, draftTitle);
		open = false;
	}
</script>

<Dialog.Root {open} onOpenChange={openChange}>
	<Dialog.Trigger
		class={buttonVariants({ variant: 'outline', size: 'sm' })}
		data-testid="ai-generate-open"
	>
		<SparklesIcon class="size-4" aria-hidden="true" />
		{m.jobs_ai_open()}
	</Dialog.Trigger>
	<Dialog.Content class="max-h-[90dvh] overflow-y-auto sm:max-w-2xl" data-testid="ai-generate">
		<Dialog.Header>
			<Dialog.Title>{m.jobs_ai_title()}</Dialog.Title>
			<Dialog.Description>{m.jobs_ai_body()}</Dialog.Description>
		</Dialog.Header>

		<p class="sr-only" aria-live="polite">{draft ? m.jobs_ai_ready() : ''}</p>
		{#if draft}
			<section class="flex flex-col gap-3" aria-labelledby="ai-draft-title">
				<h3 id="ai-draft-title" class="font-semibold">{m.jobs_ai_preview()}</h3>
				<div class="flex flex-col gap-3 rounded-lg border bg-muted/30 p-4" data-testid="ai-draft">
					<JobDescription text={draft.description} />
					<h4 class="font-medium">{m.jobs_field_requirements()}</h4>
					<JobDescription text={draft.requirements} />
				</div>
				<p class="text-sm text-muted-foreground">{m.jobs_ai_disclaimer()}</p>
				{#if hasContent}
					<p class="text-sm text-amber-700 dark:text-amber-400" data-testid="ai-replace-warning">
						{m.jobs_ai_replace_warning()}
					</p>
				{/if}
				{#if titleChanges}
					<p class="text-sm text-amber-700 dark:text-amber-400" data-testid="ai-title-warning">
						{m.jobs_ai_title_warning({ title: draftTitle })}
					</p>
				{/if}
			</section>
			<Dialog.Footer class="gap-2">
				<Button variant="outline" onclick={() => (draft = null)}>{m.jobs_ai_back()}</Button>
				<Button onclick={apply} data-testid="ai-generate-use">{m.jobs_ai_use()}</Button>
			</Dialog.Footer>
		{:else}
			<FormAlert message={formError ?? listErrors($errors._errors)[0] ?? null} />
			<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
				<Form.Field {form} name="title">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.jobs_ai_field_title()}</Form.Label>
							<Input {...props} maxlength={LIMITS.titleMax} bind:value={$formData.title} />
						{/snippet}
					</Form.Control>
					<Form.Description>{m.jobs_field_title_hint({ min: LIMITS.titleMin })}</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Field {form} name="keywords">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.jobs_ai_field_keywords()}</Form.Label>
							<Input {...props} bind:value={$formData.keywords} />
						{/snippet}
					</Form.Control>
					<Form.Description>
						{m.jobs_ai_field_keywords_hint({ max: AI_KEYWORDS_MAX })}
					</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
				<p class="text-sm text-muted-foreground">{m.jobs_ai_context()}</p>
				<Dialog.Footer class="gap-2">
					<Dialog.Close class={buttonVariants({ variant: 'outline' })}>
						{m.jobs_ai_cancel()}
					</Dialog.Close>
					<Form.Button disabled={$submitting} data-testid="ai-generate-submit">
						{$submitting ? m.jobs_ai_generating() : m.jobs_ai_generate()}
					</Form.Button>
				</Dialog.Footer>
			</form>
		{/if}
	</Dialog.Content>
</Dialog.Root>
