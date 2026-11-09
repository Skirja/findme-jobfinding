<script lang="ts">
	import { untrack } from 'svelte';
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod4 } from 'sveltekit-superforms/adapters';
	import { toast } from 'svelte-sonner';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { m } from '#lib/paraglide/messages.js';
	import { selectClass, submitError } from './form';
	import { portfolioLabel } from './labels';
	import { createSavePortfolio } from './queries';
	import { orNull, portfolioSchema, portfolioTypes, type PortfolioForm } from './schemas';
	import type { Portfolio } from './types';

	let { entry, onDone }: { entry?: Portfolio; onDone: () => void } = $props();

	const save = createSavePortfolio();
	let formError = $state<string | null>(null);

	function initial(e?: Portfolio): PortfolioForm {
		return {
			title: e?.title ?? '',
			url: e?.url ?? '',
			type: e?.type ?? 'website',
			description: e?.description ?? ''
		};
	}

	const form = superForm(
		defaults(
			untrack(() => initial(entry)),
			zod4(portfolioSchema)
		),
		{
			SPA: true,
			resetForm: false,
			validators: zod4(portfolioSchema),
			async onUpdate({ form: f }) {
				formError = null;
				if (!f.valid) return;
				const d = f.data;
				try {
					await save.mutateAsync({
						id: entry?.id,
						body: { title: d.title, url: d.url, type: d.type, description: orNull(d.description) }
					});
					toast.success(m.profile_saved());
					onDone();
				} catch (err) {
					formError = submitError(f, err);
				}
			}
		}
	);
	const { form: formData, enhance, submitting } = form;
</script>

<FormAlert message={formError} />
<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
	<div class="grid gap-4 sm:grid-cols-3">
		<Form.Field {form} name="title" class="sm:col-span-2">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_title()}</Form.Label>
					<Input {...props} bind:value={$formData.title} />
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
		<Form.Field {form} name="type">
			<Form.Control>
				{#snippet children({ props })}
					<Form.Label>{m.profile_field_type()}</Form.Label>
					<select {...props} class={selectClass} bind:value={$formData.type}>
						{#each portfolioTypes as t (t)}
							<option value={t}>{portfolioLabel(t)}</option>
						{/each}
					</select>
				{/snippet}
			</Form.Control>
			<Form.FieldErrors />
		</Form.Field>
	</div>
	<Form.Field {form} name="url">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_url()}</Form.Label>
				<Input {...props} type="url" placeholder="https://" bind:value={$formData.url} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Field {form} name="description">
		<Form.Control>
			{#snippet children({ props })}
				<Form.Label>{m.profile_field_description()}</Form.Label>
				<Textarea {...props} rows={3} bind:value={$formData.description} />
			{/snippet}
		</Form.Control>
		<Form.FieldErrors />
	</Form.Field>
	<Form.Button disabled={$submitting} class="self-start">
		{$submitting ? m.profile_saving() : m.profile_save()}
	</Form.Button>
</form>
