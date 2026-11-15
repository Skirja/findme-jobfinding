<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { toast } from 'svelte-sonner';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { selectClass } from '#lib/features/profile/form.js';
	import { targetLabel } from '#lib/features/report/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { resolveSideActionError, s18SubmitError } from './errors';
	import { reportActionLabel } from './labels';
	import { reportActions } from './params';
	import { createResolveReport } from './queries';
	import {
		charCount,
		DEFAULT_DURATION,
		DURATION_MAX,
		DURATION_MIN,
		NOTE_MAX,
		resolveReportBody,
		resolveReportSchema,
		type ResolveReportForm
	} from './schemas';
	import type { AdminReport } from './types';

	/**
	 * Reviews, dismisses or resolves a report (FR-715, ADR-0030 §3). The action list holds only
	 * what applies to the report's target type and status; suspend asks for a duration, and
	 * suspend and ban need a note (it is the reason the account holder sees).
	 */
	let { report = $bindable() }: { report: AdminReport | null } = $props();

	const resolveReport = createResolveReport();
	let formError = $state<string | null>(null);
	let last = $state<AdminReport | null>(null);
	const shown = $derived(report ?? last);
	const actions = $derived(shown ? reportActions(shown) : []);

	// `warn` applies to every open report, so the dialog always starts on a valid action.
	const initial = (): ResolveReportForm => ({
		action: 'warn',
		note: '',
		duration_days: DEFAULT_DURATION
	});

	const form = superForm(defaults(initial(), zod4(resolveReportSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(resolveReportSchema),
		async onUpdate({ form: f }) {
			formError = null;
			const target = report;
			if (!f.valid || !target) return;
			try {
				await resolveReport.mutateAsync({ id: target.id, body: resolveReportBody(f.data) });
				toast.success(m.admin_report_done({ action: reportActionLabel(f.data.action) }));
				close();
			} catch (err) {
				formError = resolveSideActionError(f.data.action, err) ?? s18SubmitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const noteLength = $derived(charCount($formData.note.trim()));
	const needsNote = $derived(
		$formData.action === 'suspend_user' || $formData.action === 'ban_user'
	);

	function close() {
		last = report ?? last;
		report = null;
		formError = null;
	}

	/**
	 * Opens the dialog on a fresh form. Resetting at close time is not enough: superforms writes
	 * the submitted data back after onUpdate, so newState replaces its initial data too.
	 */
	export function start(r: AdminReport) {
		formError = null;
		const data = initial();
		form.reset({ newState: data, data });
		report = r;
	}
</script>

<Dialog.Root
	open={report !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content data-testid="report-resolve-dialog">
		<Dialog.Header>
			<Dialog.Title>{m.admin_report_resolve_title()}</Dialog.Title>
			<Dialog.Description>
				{shown ? m.admin_report_resolve_body({ target: targetLabel(shown.target_type) }) : ''}
			</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Field {form} name="action">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_report_action()}</Form.Label>
						<select
							{...props}
							class={selectClass}
							bind:value={$formData.action}
							data-testid="resolve-action"
						>
							{#each actions as a (a)}
								<option value={a}>{reportActionLabel(a)}</option>
							{/each}
						</select>
					{/snippet}
				</Form.Control>
				<Form.FieldErrors />
			</Form.Field>

			{#if $formData.action === 'suspend_user'}
				<Form.Field {form} name="duration_days">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_field_duration()}</Form.Label>
							<Input
								{...props}
								type="number"
								inputmode="numeric"
								min={DURATION_MIN}
								max={DURATION_MAX}
								step={1}
								bind:value={$formData.duration_days}
								data-testid="resolve-duration"
							/>
						{/snippet}
					</Form.Control>
					<Form.Description>
						{m.admin_field_duration_hint({ min: DURATION_MIN, max: DURATION_MAX })}
					</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
			{/if}

			<Form.Field {form} name="note">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>
							{needsNote ? m.admin_report_note_required() : m.admin_report_note()}
						</Form.Label>
						<Textarea
							{...props}
							rows={3}
							placeholder={m.admin_report_note_placeholder()}
							bind:value={$formData.note}
							data-testid="resolve-note"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({ count: noteLength, max: NOTE_MAX })}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<Form.Button disabled={$submitting} class="self-end" data-testid="resolve-submit">
				{$submitting ? m.admin_saving() : reportActionLabel($formData.action)}
			</Form.Button>
		</form>
	</Dialog.Content>
</Dialog.Root>
