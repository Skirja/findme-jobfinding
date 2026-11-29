<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { notifErrorMessage } from './errors';
	import { createUpdatePreferences } from './queries';
	import { preferencesPatch, preferencesSchema, type PreferencesForm } from './schemas';
	import type { NotificationPreferences } from './types';

	let { preferences }: { preferences: NotificationPreferences } = $props();

	const update = createUpdatePreferences();
	let formError = $state<string | null>(null);

	const types: {
		key: Exclude<keyof PreferencesForm, 'email_notifications'>;
		label: () => string;
		hint: () => string;
	}[] = [
		{
			key: 'application_status',
			label: m.notif_pref_application_status,
			hint: m.notif_pref_application_status_hint
		},
		{ key: 'job_alerts', label: m.notif_pref_job_alerts, hint: m.notif_pref_job_alerts_hint },
		{ key: 'messages', label: m.notif_pref_messages, hint: m.notif_pref_messages_hint },
		{ key: 'system', label: m.notif_pref_system, hint: m.notif_pref_system_hint }
	];

	const form = superForm(
		defaults(
			untrack(() => ({ ...preferences })),
			zod4(preferencesSchema)
		),
		{
			SPA: true,
			resetForm: false,
			dataType: 'json',
			validators: zod4(preferencesSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const patch = preferencesPatch(preferences, f.data);
				if (!patch) {
					toast.info(m.notif_prefs_unchanged());
					return;
				}
				try {
					await update.mutateAsync(patch);
					toast.success(m.notif_prefs_saved());
				} catch (err) {
					f.valid = false;
					formError = notifErrorMessage(err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-6" novalidate>
	<fieldset class="flex flex-col gap-3">
		<legend class="mb-1 text-base font-semibold">{m.notif_prefs_email_title()}</legend>
		<div class="flex items-start gap-3">
			<Checkbox
				id="pref-email_notifications"
				checked={$formData.email_notifications}
				onCheckedChange={(v) => ($formData.email_notifications = v === true)}
				aria-describedby="pref-email_notifications-hint"
			/>
			<div class="flex flex-col gap-1">
				<Label for="pref-email_notifications">{m.notif_prefs_email()}</Label>
				<p id="pref-email_notifications-hint" class="text-sm text-muted-foreground">
					{m.notif_prefs_email_hint()}
				</p>
			</div>
		</div>
	</fieldset>
	<fieldset class="flex flex-col gap-3">
		<legend class="mb-1 text-base font-semibold">{m.notif_prefs_types_title()}</legend>
		<p class="text-sm text-muted-foreground">{m.notif_prefs_types_hint()}</p>
		{#each types as t (t.key)}
			<div class="flex items-start gap-3">
				<Checkbox
					id="pref-{t.key}"
					checked={$formData[t.key]}
					onCheckedChange={(v) => ($formData[t.key] = v === true)}
					aria-describedby="pref-{t.key}-hint"
				/>
				<div class="flex flex-col gap-1">
					<Label for="pref-{t.key}">{t.label()}</Label>
					<p id="pref-{t.key}-hint" class="text-sm text-muted-foreground">{t.hint()}</p>
				</div>
			</div>
		{/each}
		<p class="text-sm text-muted-foreground">{m.notif_prefs_always()}</p>
	</fieldset>
	<Form.Button disabled={$submitting} class="self-start">{m.notif_prefs_save()}</Form.Button>
</form>
