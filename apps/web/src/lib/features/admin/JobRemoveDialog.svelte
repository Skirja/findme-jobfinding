<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { Button } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import {
		focusAndReveal,
		resolveTarget,
		type FocusTarget
	} from '#lib/components/patterns/focus.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { submitError } from './errors';
	import { canFlag } from './params';
	import { createJobDecision } from './queries';
	import {
		charCount,
		REASON_MAX,
		removeJobBody,
		removeJobSchema,
		type RemoveJobForm
	} from './schemas';
	import type { AdminJob } from './types';

	/**
	 * Flags or removes a job with a reason (FR-713). `flag` keeps it listed and marks it for
	 * follow-up; `remove` hides it from every public listing. The employer is told by default.
	 * A job already flagged offers only remove (ADR-0029 §5). "Batal" closes it without a change
	 * and the action is destructive (campus-admin-24). A removed job loses its remove button, so
	 * the owner names where focus goes then.
	 */
	let {
		job = $bindable(),
		onDecided,
		focusAfter
	}: {
		job: AdminJob | null;
		/** The job as the server answered the flag or remove. */
		onDecided?: (j: AdminJob) => void;
		/** Where focus goes once a decision closed the dialog; by default back to its trigger. */
		focusAfter?: () => FocusTarget;
	} = $props();

	const decide = createJobDecision();
	let formError = $state<string | null>(null);
	let last = $state<AdminJob | null>(null);
	const shown = $derived(job ?? last);
	/** Set when a decision succeeded, until the dialog has handed focus on. */
	let decided = false;

	const allOptions = [
		{ v: 'remove', label: m.admin_job_action_remove, hint: m.admin_job_action_remove_hint },
		{ v: 'flag', label: m.admin_job_action_flag, hint: m.admin_job_action_flag_hint }
	] as const;
	const options = $derived(
		shown && !canFlag(shown) ? allOptions.filter((o) => o.v !== 'flag') : allOptions
	);

	const initial = (): RemoveJobForm => ({ action: 'remove', reason: '', notify_employer: true });

	const form = superForm(defaults(initial(), zod4(removeJobSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(removeJobSchema),
		// No SvelteKit applyAction: after a success it resets focus to the page body, over the
		// focus the closing dialog hands on (WCAG 2.4.3).
		applyAction: false,
		async onUpdate({ form: f }) {
			formError = null;
			const target = job;
			if (!f.valid || !target) return;
			try {
				const done = await decide.mutateAsync({
					kind: 'remove',
					id: target.id,
					body: removeJobBody(f.data)
				});
				toast.success(f.data.action === 'flag' ? m.admin_job_flagged() : m.admin_job_removed());
				onDecided?.(done);
				decided = true;
				f.data = initial();
				close();
			} catch (err) {
				formError = submitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const reasonLength = $derived(charCount($formData.reason.trim()));

	function close() {
		last = job ?? last;
		job = null;
		formError = null;
		form.reset({ data: initial() });
	}
</script>

<Dialog.Root
	open={job !== null}
	onOpenChange={(open) => {
		if (!open) close();
	}}
>
	<Dialog.Content
		data-testid="job-remove-dialog"
		onCloseAutoFocus={(e) => {
			const done = decided;
			decided = false;
			const target = done ? resolveTarget(focusAfter?.()) : null;
			if (!target) return;
			e.preventDefault();
			focusAndReveal(target);
		}}
	>
		<Dialog.Header>
			<Dialog.Title>{m.admin_job_remove_title({ title: shown?.title ?? '' })}</Dialog.Title>
			<Dialog.Description>{m.admin_job_remove_body()}</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<Form.Fieldset {form} name="action">
				<Form.Legend>{m.admin_job_action()}</Form.Legend>
				<!-- No name: the SPA form submits $formData, so no hidden input is rendered. -->
				<RadioGroup.Root
					bind:value={$formData.action}
					aria-label={m.admin_job_action()}
					class="gap-2"
				>
					{#each options as o (o.v)}
						<div class="flex items-start gap-3 rounded-lg border px-3 py-2">
							<Form.Control>
								{#snippet children({ props })}
									<RadioGroup.Item
										value={o.v}
										{...props}
										aria-label={o.label()}
										aria-describedby={[`remove-action-${o.v}-hint`, props['aria-describedby']]
											.filter(Boolean)
											.join(' ')}
										class="mt-0.5"
										data-testid="remove-action-{o.v}"
									/>
									<Form.Label class="flex flex-col items-start gap-0.5 font-normal">
										<span class="font-medium">{o.label()}</span>
										<span id="remove-action-{o.v}-hint" class="text-sm text-muted-foreground"
											>{o.hint()}</span
										>
									</Form.Label>
								{/snippet}
							</Form.Control>
						</div>
					{/each}
				</RadioGroup.Root>
				<Form.FieldErrors />
			</Form.Fieldset>

			<Form.Field {form} name="reason">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_field_reason()}</Form.Label>
						<Textarea
							{...props}
							aria-label={m.admin_field_reason()}
							rows={4}
							placeholder={m.admin_job_reason_placeholder()}
							bind:value={$formData.reason}
							data-testid="remove-reason"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_field_count({ count: reasonLength, max: REASON_MAX })}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<div class="flex items-start gap-3">
				<Checkbox
					id="remove-notify"
					checked={$formData.notify_employer}
					onCheckedChange={(v) => ($formData.notify_employer = v === true)}
					aria-describedby="remove-notify-hint"
					data-testid="remove-notify"
				/>
				<div class="flex flex-col gap-1">
					<Label for="remove-notify">{m.admin_job_notify()}</Label>
					<p id="remove-notify-hint" class="text-sm text-muted-foreground">
						{m.admin_job_notify_hint()}
					</p>
				</div>
			</div>

			<Dialog.Footer>
				<Button variant="outline" disabled={$submitting} onclick={close}>
					{m.admin_cancel()}
				</Button>
				<Form.Button
					disabled={$submitting}
					variant="destructive"
					data-variant="destructive"
					data-testid="remove-submit"
				>
					{$submitting
						? $formData.action === 'flag'
							? m.admin_flagging()
							: m.common_deleting()
						: $formData.action === 'flag'
							? m.admin_job_action_flag()
							: m.admin_job_action_remove()}
				</Form.Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
