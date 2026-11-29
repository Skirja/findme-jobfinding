<script lang="ts">
	import type { Attachment } from 'svelte/attachments';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { isApiError } from '#lib/api/errors.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { applyValidationErrors } from '#lib/forms/validation.js';
	import { m } from '#lib/paraglide/messages.js';
	import { reportErrorMessage, reportFieldMessage } from './errors';
	import { REASONS, reasonLabel } from './labels';
	import { createReport } from './queries';
	import { charCount, DESCRIPTION_MAX, emptyReport, reportBody, reportSchema } from './schemas';
	import type { ReportTarget } from './types';

	/**
	 * The body of the report dialog (ADR-0030 §10): a reason and optional details, sent to
	 * `POST /reports`. `ReportButton` loads it when the dialog opens and mounts it afresh on
	 * every opening, so a reopened dialog starts empty.
	 */
	let { target, onClose }: { target: ReportTarget; onClose: () => void } = $props();

	const send = createReport();
	let formError = $state<string | null>(null);

	// No reason is preselected (public-16): the reporter chooses one.
	const form = superForm(defaults(emptyReport(), zod4(reportSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(reportSchema),
		async onUpdate({ form: f }) {
			formError = null;
			const reason = f.data.reason;
			if (!f.valid || reason === '') return;
			try {
				await send.mutateAsync(reportBody(target, { ...f.data, reason }));
				toast.success(m.report_sent());
				onClose();
			} catch (err) {
				f.valid = false;
				const fieldErrors = isApiError(err)
					? err.errors.filter((e) => e.field === 'reason' || e.field === 'description')
					: [];
				if (fieldErrors.length > 0) {
					applyValidationErrors(
						f,
						fieldErrors.map((e) => ({
							...e,
							message: reportFieldMessage(e.field, e.code, e.message)
						}))
					);
				} else {
					formError = reportErrorMessage(err);
				}
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const length = $derived(charCount($formData.description.trim()));

	/**
	 * The dialog moves focus to its first control when it opens, and back to the "Report"
	 * action when it closes. This body is usually loaded before that; when it arrives after the
	 * dialog opened (it was still loading), the dialog has put focus on its close button, so
	 * focus moves on to the first control here. Focus outside the dialog is left alone: the
	 * dialog then still has to take it, and remembers where it was.
	 */
	const focusFirstControl: Attachment<HTMLFormElement> = (node) => {
		const active = document.activeElement;
		const dialog = node.closest('[role="dialog"]');
		if (!dialog || !dialog.contains(active) || node.contains(active)) return;
		node.querySelector<HTMLElement>('button:not([disabled]), textarea')?.focus();
	};

	/**
	 * With no reason chosen (public-16), the radio group's roving focus is worked out before the
	 * group is in the document and leaves every reason out of the tab order. Until the reporter
	 * picks one, the first reason is the group's tab stop, so Tab reaches the group. Once one is
	 * picked, the checked reason is the only tab stop: the stop set here is taken back, since the
	 * group does not rewrite a tabindex whose value it thinks has not changed.
	 */
	const reasonTabStop: Attachment<HTMLElement> = (node) => {
		const chosen = $formData.reason !== '';
		queueMicrotask(() => {
			const radios = [...node.querySelectorAll<HTMLElement>('[role="radio"]')];
			if (chosen) {
				for (const radio of radios) {
					if (
						radio.getAttribute('aria-checked') !== 'true' &&
						radio.getAttribute('tabindex') === '0'
					) {
						radio.setAttribute('tabindex', '-1');
					}
				}
				return;
			}
			if (radios.some((radio) => radio.getAttribute('tabindex') === '0')) return;
			radios[0]?.setAttribute('tabindex', '0');
		});
	};
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate {@attach focusFirstControl}>
	<Form.Fieldset {form} name="reason">
		<Form.Legend>{m.report_reason()}</Form.Legend>
		<div {@attach reasonTabStop}>
			<RadioGroup.Root bind:value={$formData.reason} aria-label={m.report_reason()} class="gap-2">
				{#each REASONS as r (r)}
					<div class="flex items-center gap-3 rounded-lg border px-3 py-2">
						<Form.Control>
							{#snippet children({ props })}
								<RadioGroup.Item value={r} {...props} data-testid="report-reason-{r}" />
								<Form.Label class="font-normal">{reasonLabel(r)}</Form.Label>
							{/snippet}
						</Form.Control>
					</div>
				{/each}
			</RadioGroup.Root>
		</div>
		<Form.FieldErrors />
	</Form.Fieldset>

	<Form.Field {form} name="description">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.report_description()}</Form.Label>
				<Textarea
					{...props}
					rows={4}
					placeholder={m.report_description_placeholder()}
					bind:value={$formData.description}
					data-testid="report-description"
				/>
			{/snippet}
		</Form.Control>
		<Form.Description>
			{m.admin_field_count({ count: length, max: DESCRIPTION_MAX })}
		</Form.Description>
		<Form.FieldErrors />
	</Form.Field>

	<div class="flex flex-col-reverse gap-2 sm:flex-row sm:justify-end">
		<Button type="button" variant="outline" onclick={onClose}>{m.report_cancel()}</Button>
		<Form.Button disabled={$submitting} data-testid="report-submit">
			{$submitting ? m.common_sending() : m.report_submit()}
		</Form.Button>
	</div>
</form>
