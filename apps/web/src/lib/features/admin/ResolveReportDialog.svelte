<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import NativeSelect from '#lib/components/patterns/NativeSelect.svelte';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import {
		focusAndReveal,
		resolveTarget,
		type FocusTarget
	} from '#lib/components/patterns/focus.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { targetLabel } from '#lib/features/report/labels.js';
	import { m } from '#lib/paraglide/messages.js';
	import { resolveSideActionError, s18SubmitError } from './errors';
	import { reportActionLabel } from './labels';
	import { reportActions } from './params';
	import { createResolveReport } from './queries';
	import {
		charCount,
		DURATION_MAX,
		DURATION_MIN,
		isDestructiveReportAction,
		NOTE_MAX,
		resolveReportBody,
		resolveReportInitial,
		resolveReportSchema
	} from './schemas';
	import type { AdminReport } from './types';

	/**
	 * Reviews, dismisses or resolves a report (FR-715, ADR-0030 §3). The action list holds only
	 * what applies to the report's target type and status; suspend asks for a duration, and
	 * suspend and ban need a note (it is the reason the account holder sees). No action is
	 * preselected, an action that removes or punishes is shown as destructive, and "Batal"
	 * always closes it without a change (campus-admin-05, campus-admin-24). A resolve can take the
	 * report out of the listed queue, so the owner names where focus goes then.
	 */
	let {
		report = $bindable(),
		onResolved,
		focusAfter
	}: {
		report: AdminReport | null;
		/** The report as the server answered the resolve. */
		onResolved?: (r: AdminReport) => void;
		/** Where focus goes once a resolve closed the dialog; by default back to its trigger. */
		focusAfter?: () => FocusTarget;
	} = $props();

	const resolveReport = createResolveReport();
	let formError = $state<string | null>(null);
	let last = $state<AdminReport | null>(null);
	const shown = $derived(report ?? last);
	const actions = $derived(shown ? reportActions(shown) : []);
	/** Set when a resolve succeeded, until the dialog has handed focus on. */
	let resolved = false;

	const form = superForm(defaults(resolveReportInitial(), zod4(resolveReportSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(resolveReportSchema),
		// No SvelteKit applyAction: after a success it resets focus to the page body, over the
		// focus the closing dialog hands on (WCAG 2.4.3).
		applyAction: false,
		async onUpdate({ form: f }) {
			formError = null;
			const target = report;
			const action = f.data.action;
			if (!f.valid || !target || action === '') return;
			try {
				const done = await resolveReport.mutateAsync({
					id: target.id,
					body: resolveReportBody({ ...f.data, action })
				});
				toast.success(m.admin_report_done({ action: reportActionLabel(action) }));
				onResolved?.(done);
				resolved = true;
				close();
			} catch (err) {
				formError = resolveSideActionError(action, err) ?? s18SubmitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const noteLength = $derived(charCount($formData.note.trim()));
	const needsNote = $derived(
		$formData.action === 'suspend_user' || $formData.action === 'ban_user'
	);
	const destructive = $derived(isDestructiveReportAction($formData.action));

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
		const data = resolveReportInitial();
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
	<Dialog.Content
		data-testid="report-resolve-dialog"
		onCloseAutoFocus={(e) => {
			const done = resolved;
			resolved = false;
			// The trigger ("Tangani") is gone once the report is resolved.
			const target = done ? resolveTarget(focusAfter?.()) : null;
			if (!target) return;
			e.preventDefault();
			focusAndReveal(target);
		}}
	>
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
						<!-- No option is selected until the admin picks one (campus-admin-05). -->
						<NativeSelect
							{...props}
							bind:value={$formData.action}
							placeholder={m.admin_report_action_placeholder()}
							options={actions.map((a) => ({ value: a, label: reportActionLabel(a) }))}
							data-testid="resolve-action"
						/>
					{/snippet}
				</Form.Control>
				{#if $formData.action === ''}
					<Form.Description>{m.admin_report_action_hint()}</Form.Description>
				{/if}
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

			<Dialog.Footer>
				<Button variant="outline" disabled={$submitting} onclick={close}>
					{m.admin_cancel()}
				</Button>
				<Form.Button
					disabled={$submitting}
					variant={destructive ? 'destructive' : 'default'}
					data-variant={destructive ? 'destructive' : 'default'}
					data-testid="resolve-submit"
				>
					{$submitting
						? m.common_processing()
						: $formData.action === ''
							? m.admin_report_resolve()
							: reportActionLabel($formData.action)}
				</Form.Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
