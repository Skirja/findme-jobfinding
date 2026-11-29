<script lang="ts">
	import { defaults, superForm } from 'sveltekit-superforms';
	import { zod as zod4 } from 'sveltekit-superforms/adapters/zod4';
	import { toast } from 'svelte-sonner';
	import { buttonVariants } from '#lib/components/ui/button/index.js';
	import { Checkbox } from '#lib/components/ui/checkbox/index.js';
	import * as Dialog from '#lib/components/ui/dialog/index.js';
	import * as Form from '#lib/components/ui/form/index.js';
	import { Input } from '#lib/components/ui/input/index.js';
	import { Label } from '#lib/components/ui/label/index.js';
	import { Textarea } from '#lib/components/ui/textarea/index.js';
	import FormAlert from '#lib/features/auth/FormAlert.svelte';
	import { formatIDR } from '#lib/features/billing/format.js';
	import { m } from '#lib/paraglide/messages.js';
	import { getLocale } from '#lib/paraglide/runtime.js';
	import { s18SubmitError } from './errors';
	import { createPlanSave } from './queries';
	import {
		FEATURE_MAX,
		FEATURES_MAX,
		PLAN_DAYS_MAX,
		PLAN_NAME_MAX,
		POST_LIMIT_MAX,
		PRICE_MAX,
		planBody,
		planForm,
		planSchema
	} from './schemas';
	import type { AdminPlan } from './types';

	/**
	 * Creates or edits a plan (FR-719). `open` is set by the caller; `plan` is null for a new
	 * one. A price or limit change applies to new checkouts only.
	 */
	let { open = $bindable(), plan }: { open: boolean; plan: AdminPlan | null } = $props();

	const save = createPlanSave();
	let formError = $state<string | null>(null);

	const form = superForm(defaults(planForm(null), zod4(planSchema)), {
		SPA: true,
		resetForm: false,
		validators: zod4(planSchema),
		async onUpdate({ form: f }) {
			formError = null;
			if (!f.valid) return;
			try {
				const body = planBody(f.data);
				const saved = await save.mutateAsync(
					plan ? { kind: 'update', id: plan.id, body } : { kind: 'create', body }
				);
				toast.success(
					plan
						? m.admin_plan_saved({ name: saved.name })
						: m.admin_plan_created({ name: saved.name })
				);
				open = false;
			} catch (err) {
				formError = s18SubmitError(f, err);
			}
		}
	});
	const { form: formData, enhance, submitting } = form;
	const locale = $derived(getLocale());
	// The raw number is easy to mistype by a zero; the preview reads it back (campus-admin-13).
	const pricePreview = $derived(formatIDR(Number($formData.price_idr) || 0, locale));

	/** Fills the form from the plan each time the dialog opens. */
	export function start(p: AdminPlan | null) {
		formError = null;
		const data = planForm(p);
		// newState also replaces the initial data superforms keeps from the last submit.
		form.reset({ newState: data, data });
	}

	const flags = [
		{ key: 'is_featured_allowed', label: m.admin_plan_flag_featured },
		{ key: 'is_sponsored_allowed', label: m.admin_plan_flag_sponsored },
		{ key: 'has_analytics', label: m.admin_plan_flag_analytics },
		{ key: 'has_talent_pool', label: m.admin_plan_flag_talent },
		{ key: 'is_active', label: m.admin_plan_flag_active }
	] as const;
</script>

<Dialog.Root bind:open>
	<Dialog.Content class="max-h-[90vh] overflow-y-auto" data-testid="plan-dialog">
		<Dialog.Header>
			<Dialog.Title>
				{plan ? m.admin_plan_edit_title({ name: plan.name }) : m.admin_plan_new_title()}
			</Dialog.Title>
			<Dialog.Description>{m.admin_plan_form_body()}</Dialog.Description>
		</Dialog.Header>
		<FormAlert message={formError} />
		<form method="POST" use:enhance class="flex flex-col gap-4" novalidate>
			<div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
				<Form.Field {form} name="name">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_plan_name()}</Form.Label>
							<Input
								{...props}
								maxlength={PLAN_NAME_MAX}
								bind:value={$formData.name}
								data-testid="plan-name"
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Field {form} name="slug">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_slug()}</Form.Label>
							<Input {...props} bind:value={$formData.slug} data-testid="plan-slug" />
						{/snippet}
					</Form.Control>
					<Form.Description>{m.admin_slug_hint()}</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Field {form} name="price_idr">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_plan_price()}</Form.Label>
							<Input
								{...props}
								type="number"
								inputmode="numeric"
								min={0}
								max={PRICE_MAX}
								step={1}
								bind:value={$formData.price_idr}
								data-testid="plan-price"
							/>
						{/snippet}
					</Form.Control>
					<Form.Description data-testid="plan-price-preview">
						{m.admin_plan_price_preview({ price: pricePreview })}
					</Form.Description>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Field {form} name="duration_days">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_plan_duration()}</Form.Label>
							<Input
								{...props}
								type="number"
								inputmode="numeric"
								min={1}
								max={PLAN_DAYS_MAX}
								step={1}
								bind:value={$formData.duration_days}
								data-testid="plan-duration"
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
				<Form.Field {form} name="post_limit">
					<Form.Control>
						{#snippet children({ props })}
							<Form.Label>{m.admin_plan_posts()}</Form.Label>
							<Input
								{...props}
								type="number"
								inputmode="numeric"
								min={1}
								max={POST_LIMIT_MAX}
								step={1}
								bind:value={$formData.post_limit}
								data-testid="plan-posts"
							/>
						{/snippet}
					</Form.Control>
					<Form.FieldErrors />
				</Form.Field>
			</div>

			<Form.Field {form} name="features">
				<Form.Control>
					{#snippet children({ props })}
						<Form.Label>{m.admin_plan_features()}</Form.Label>
						<Textarea
							{...props}
							rows={4}
							bind:value={$formData.features}
							data-testid="plan-features"
						/>
					{/snippet}
				</Form.Control>
				<Form.Description>
					{m.admin_plan_features_hint({ max: FEATURES_MAX, chars: FEATURE_MAX })}
				</Form.Description>
				<Form.FieldErrors />
			</Form.Field>

			<fieldset class="flex flex-col gap-3">
				<legend class="mb-2 text-sm font-medium">{m.admin_plan_flags()}</legend>
				{#each flags as f (f.key)}
					<div class="flex items-center gap-3">
						<Checkbox
							id="plan-{f.key}"
							checked={$formData[f.key]}
							onCheckedChange={(v) => ($formData[f.key] = v === true)}
							data-testid="plan-{f.key}"
						/>
						<Label for="plan-{f.key}" class="font-normal">{f.label()}</Label>
					</div>
				{/each}
			</fieldset>

			<Dialog.Footer>
				<Dialog.Close class={buttonVariants({ variant: 'outline' })} disabled={$submitting}>
					{m.admin_cancel()}
				</Dialog.Close>
				<Form.Button disabled={$submitting} data-testid="plan-submit">
					{$submitting ? m.admin_saving() : m.admin_save()}
				</Form.Button>
			</Dialog.Footer>
		</form>
	</Dialog.Content>
</Dialog.Root>
