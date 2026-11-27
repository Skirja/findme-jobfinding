<script lang="ts">
	import { tick } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import CopyIcon from '@lucide/svelte/icons/copy';
	import { toast } from 'svelte-sonner';
	import { isApiError } from '#lib/api/errors.js';
	import { focusAndReveal } from '#lib/components/patterns/focus.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { applyValidationErrors } from '#lib/forms/validation.js';
	import { m } from '#lib/paraglide/messages.js';
	import {
		reviewBlock,
		reviewBlockMessage,
		reviewErrorMessage,
		reviewFieldMessage
	} from './errors';
	import { ratingCategoryLabel } from './labels';
	import { createSubmitReview } from './queries';
	import {
		BODY_MAX,
		charCount,
		emptyReview,
		RATING_KEYS,
		reviewBody,
		reviewSchema,
		TITLE_MAX
	} from './schemas';
	import StarInput from './StarInput.svelte';
	import type { ReviewBlock } from './types';

	/**
	 * The review form of a seeker (FR-1101, FR-1103). Who may review is stated before the
	 * first submit (public-13). A refusal of the server (not eligible, already reviewed)
	 * replaces the form with its message (ADR-0032 §7) and keeps the written text on screen,
	 * read-only and ready to copy; after `201` the form says the review appears once an admin
	 * approves it (ADR-0032 §6). Both replace the form and its focused button, so focus moves
	 * to the section heading.
	 */
	let { organizationId }: { organizationId: string } = $props();

	const submit = createSubmitReview(() => organizationId);
	let formError = $state<string | null>(null);
	let block = $state<ReviewBlock | null>(null);
	let sent = $state(false);

	async function focusHeading() {
		await tick();
		focusAndReveal('#review-form-title');
	}

	const form = superForm(defaults(emptyReview(), zod4(reviewSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(reviewSchema),
		// Validate while typing, not on blur: an error shown on blur of the body would push the
		// submit button down between pointer down and up, and the first click would be lost.
		// Errors still clear as soon as a field is fixed.
		validationMethod: 'oninput',
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				await submit.mutateAsync(reviewBody(f.data));
				sent = true;
				await focusHeading();
			} catch (err) {
				f.valid = false;
				const refused = reviewBlock(err);
				if (refused) {
					block = refused;
					await focusHeading();
					return;
				}
				const fields = isApiError(err)
					? err.errors.filter((e) => Object.hasOwn(f.data, e.field))
					: [];
				if (fields.length > 0) {
					applyValidationErrors(
						f,
						fields.map((e) => ({ ...e, message: reviewFieldMessage(e.field, e.code, e.message) }))
					);
				} else {
					formError = reviewErrorMessage(err);
				}
			}
		}
	});
	const { form: formData, errors, enhance, submitting } = form;
	const titleLength = $derived(charCount($formData.title));
	const bodyLength = $derived(charCount($formData.body.trim()));

	/** The written review as plain text, title first, for the clipboard. */
	const keptText = $derived(
		[$formData.title.trim(), $formData.body.trim()].filter((t) => t !== '').join('\n\n')
	);

	async function copyKept() {
		try {
			await navigator.clipboard.writeText(keptText);
			toast.success(m.review_kept_copied());
		} catch {
			toast.error(m.review_kept_copy_failed());
		}
	}
</script>

<section
	class="flex flex-col gap-4 rounded-xl border p-4 sm:p-6"
	aria-labelledby="review-form-title"
>
	<h2 id="review-form-title" tabindex="-1" class="text-lg font-semibold outline-none">
		{m.review_form_title()}
	</h2>
	{#if sent}
		<div data-testid="review-sent">
			<FormAlert tone="success" message={m.review_sent()} />
		</div>
	{:else if block}
		<div class="flex flex-col gap-4" data-testid="review-blocked" data-reason={block}>
			<FormAlert tone="info" message={reviewBlockMessage(block)} />
			<div class="flex flex-col gap-2 rounded-shape-md bg-surface-container-low p-4">
				<h3 class="text-title-sm text-on-surface">{m.review_kept_title()}</h3>
				<p class="text-body-sm text-on-surface-variant" id="review-kept-hint">
					{m.review_kept_hint()}
				</p>
				{#if $formData.title.trim()}
					<p class="text-body-md font-semibold break-words" data-testid="review-kept-title">
						{$formData.title.trim()}
					</p>
				{/if}
				<Textarea
					readonly
					rows={6}
					value={$formData.body}
					aria-label={m.review_field_body()}
					aria-describedby="review-kept-hint"
					data-testid="review-kept-body"
				/>
				<Button variant="outline" class="self-start" onclick={copyKept}>
					<CopyIcon aria-hidden="true" />
					{m.review_kept_copy()}
				</Button>
			</div>
		</div>
	{:else}
		<div class="flex flex-col gap-1 text-sm text-muted-foreground">
			<p data-testid="review-eligibility">{m.review_form_eligibility()}</p>
			<p>{m.review_form_hint()}</p>
		</div>
		<FormAlert message={formError} />
		<form
			method="POST"
			use:enhance
			class="flex flex-col gap-4"
			novalidate
			data-testid="review-form"
		>
			<div class="grid gap-4 sm:grid-cols-2">
				{#each RATING_KEYS as key (key)}
					<Form.Fieldset {form} name={key} class="space-y-1">
						<Form.Legend>{ratingCategoryLabel(key)}</Form.Legend>
						<StarInput
							name={key}
							bind:value={$formData[key]}
							describedby={$errors[key] ? `${key}-error` : undefined}
						/>
						<Form.FieldErrors id="{key}-error" />
					</Form.Fieldset>
				{/each}
			</div>

			<Form.Field {form} name="title">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.review_field_title()}</Form.Label>
						<Input
							{...props}
							bind:value={$formData.title}
							placeholder={m.review_field_title_placeholder()}
							data-testid="review-title-input"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({ count: titleLength, max: TITLE_MAX })}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Field {form} name="body">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.review_field_body()}</Form.Label>
						<Textarea
							{...props}
							rows={6}
							bind:value={$formData.body}
							placeholder={m.review_field_body_placeholder()}
							data-testid="review-body-input"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({ count: bodyLength, max: BODY_MAX })}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Button disabled={$submitting} class="self-end" data-testid="review-submit">
				{$submitting ? m.common_sending() : m.review_submit()}
			</Form.Button>
		</form>
	{/if}
</section>
