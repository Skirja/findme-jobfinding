<script lang="ts">
	import FlagIcon from '@lucide/svelte/icons/flag';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { toast } from 'svelte-sonner';
	import { isApiError } from '#lib/api/errors.js';
	import { Button } from '#lib/components/ui/button/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import * as RadioGroup from '#lib/components/ui/radio-group/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { applyValidationErrors } from '#lib/forms/validation.js';
	import { m } from '#lib/paraglide/messages.js';
	import { session } from '#lib/session.svelte.js';
	import { canReport, reportErrorMessage, reportFieldMessage } from './errors';
	import { REASONS, reasonLabel, targetLabel } from './labels';
	import { createReport, createViewerOrganizationQuery } from './queries';
	import { charCount, DESCRIPTION_MAX, emptyReport, reportBody, reportSchema } from './schemas';
	import type { ReportTarget } from './types';

	/**
	 * The "Report" action (ADR-0030 §10) for signed-in users other than the target's owner: a
	 * dialog with a reason and optional details, sent to `POST /reports`.
	 */
	let { target }: { target: ReportTarget } = $props();

	const hasOrganization = $derived(
		session.status === 'authenticated' && (session.role === 'employer' || session.role === 'campus')
	);
	// Only an organization or a job can belong to the viewer's organization.
	const ownable = $derived(target.type === 'organization' || target.type === 'job');
	const viewerOrg = createViewerOrganizationQuery(() => hasOrganization && ownable);
	const visible = $derived(
		canReport(
			{
				signedIn: session.status === 'authenticated',
				userId: session.user?.id ?? null,
				organizationId: viewerOrg.data?.id ?? null
			},
			target
		) &&
			// Until an employer's organization is known, the action waits (it may be their own).
			!(hasOrganization && ownable && viewerOrg.isPending)
	);

	const send = createReport();
	let open = $state(false);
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
				close();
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

	function close() {
		open = false;
		formError = null;
		form.reset({ data: emptyReport() });
	}
</script>

{#if visible}
	<Button variant="ghost" size="sm" onclick={() => (open = true)} data-testid="report-open">
		<FlagIcon aria-hidden="true" />
		{m.report_action()}
	</Button>

	<Dialog.Root
		{open}
		onOpenChange={(o) => {
			if (o) open = true;
			else close();
		}}
	>
		<Dialog.Content data-testid="report-dialog">
			<Dialog.Header>
				<Dialog.Title>{m.report_title({ target: targetLabel(target.type) })}</Dialog.Title>
				<Dialog.Description>{m.report_body()}</Dialog.Description>
			</Dialog.Header>
			<FormAlert message={formError} />
			<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
				<Form.Fieldset {form} name="reason">
					<Form.Legend>{m.report_reason()}</Form.Legend>
					<RadioGroup.Root
						bind:value={$formData.reason}
						aria-label={m.report_reason()}
						class="gap-2"
					>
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
					<Button type="button" variant="outline" onclick={close}>{m.report_cancel()}</Button>
					<Form.Button disabled={$submitting} data-testid="report-submit">
						{$submitting ? m.common_sending() : m.report_submit()}
					</Form.Button>
				</div>
			</form>
		</Dialog.Content>
	</Dialog.Root>
{/if}
